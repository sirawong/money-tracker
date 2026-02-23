package transaction

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
	db "github.com/siraphopw/money-tracker/internal/repository/db"
)

type Service interface {
	List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.Transaction, error)
	Get(ctx context.Context, userID, txID uuid.UUID) (domain.Transaction, error)
	CreateIncome(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error)
	CreateExpense(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error)
	CreateTransfer(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error)
	CreateClaim(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error)
	CreateRefund(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error)
}

type service struct {
	pool     *pgxpool.Pool
	txRepo   domain.TransactionRepository
	bookRepo domain.BookRepository
}

func ProvideService(pool *pgxpool.Pool, txRepo domain.TransactionRepository, bookRepo domain.BookRepository) Service {
	return &service{pool: pool, txRepo: txRepo, bookRepo: bookRepo}
}

func (s *service) List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.Transaction, error) {
	if err := s.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return nil, err
	}
	return s.txRepo.ListByBook(ctx, bookID)
}

func (s *service) Get(ctx context.Context, userID, txID uuid.UUID) (domain.Transaction, error) {
	tx, err := s.txRepo.GetByID(ctx, txID)
	if err != nil {
		return domain.Transaction{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, tx.BookID); err != nil {
		return domain.Transaction{}, errs.ErrTransactionForbidden
	}
	return tx, nil
}

// CreateIncome records income into an account and updates its balance atomically.
func (s *service) CreateIncome(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error) {
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.Transaction{}, err
	}
	params.Type = domain.TransactionTypeIncome
	return s.runInTx(ctx, func(q *db.Queries) (domain.Transaction, error) {
		if params.ToAccountID != nil {
			if err := creditAccount(ctx, q, *params.ToAccountID, params.Amount); err != nil {
				return domain.Transaction{}, err
			}
		}
		return createTx(ctx, q, params)
	})
}

// CreateExpense records an expense from an account and updates its balance atomically.
func (s *service) CreateExpense(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error) {
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.Transaction{}, err
	}
	params.Type = domain.TransactionTypeExpense
	return s.runInTx(ctx, func(q *db.Queries) (domain.Transaction, error) {
		if params.FromAccountID != nil {
			if err := debitAccount(ctx, q, *params.FromAccountID, params.Amount); err != nil {
				return domain.Transaction{}, err
			}
		}
		return createTx(ctx, q, params)
	})
}

// CreateTransfer moves funds atomically between two accounts.
func (s *service) CreateTransfer(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error) {
	if params.FromAccountID == nil || params.ToAccountID == nil {
		return domain.Transaction{}, errors.New("transfer requires both from_account_id and to_account_id")
	}
	if *params.FromAccountID == *params.ToAccountID {
		return domain.Transaction{}, errs.ErrSameAccount
	}
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.Transaction{}, err
	}
	params.Type = domain.TransactionTypeTransfer
	return s.runInTx(ctx, func(q *db.Queries) (domain.Transaction, error) {
		if err := debitAccount(ctx, q, *params.FromAccountID, params.Amount); err != nil {
			return domain.Transaction{}, err
		}
		if err := creditAccount(ctx, q, *params.ToAccountID, params.Amount); err != nil {
			return domain.Transaction{}, err
		}
		return createTx(ctx, q, params)
	})
}

// CreateClaim records a claim (money owed to you) — debits from account.
func (s *service) CreateClaim(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error) {
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.Transaction{}, err
	}
	params.Type = domain.TransactionTypeClaim
	return s.runInTx(ctx, func(q *db.Queries) (domain.Transaction, error) {
		if params.FromAccountID != nil {
			if err := debitAccount(ctx, q, *params.FromAccountID, params.Amount); err != nil {
				return domain.Transaction{}, err
			}
		}
		return createTx(ctx, q, params)
	})
}

// CreateRefund records a refund against a claim — credits to account.
func (s *service) CreateRefund(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error) {
	if params.ParentTransactionID == nil {
		return domain.Transaction{}, errs.ErrInvalidClaimRef
	}
	parent, err := s.txRepo.GetByID(ctx, *params.ParentTransactionID)
	if err != nil || parent.Type != domain.TransactionTypeClaim {
		return domain.Transaction{}, errs.ErrInvalidClaimRef
	}
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.Transaction{}, err
	}
	params.Type = domain.TransactionTypeRefund
	return s.runInTx(ctx, func(q *db.Queries) (domain.Transaction, error) {
		if params.ToAccountID != nil {
			if err := creditAccount(ctx, q, *params.ToAccountID, params.Amount); err != nil {
				return domain.Transaction{}, err
			}
		}
		return createTx(ctx, q, params)
	})
}

// runInTx executes fn inside a DB transaction, rolling back on error.
func (s *service) runInTx(ctx context.Context, fn func(*db.Queries) (domain.Transaction, error)) (domain.Transaction, error) {
	pgxTx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.Transaction{}, err
	}
	defer pgxTx.Rollback(ctx) //nolint:errcheck

	result, err := fn(db.New(pgxTx))
	if err != nil {
		return domain.Transaction{}, err
	}
	return result, pgxTx.Commit(ctx)
}

func debitAccount(ctx context.Context, q *db.Queries, accountID uuid.UUID, amount decimal.Decimal) error {
	acc, err := q.GetAccountForUpdate(ctx, pgtype.UUID{Bytes: accountID, Valid: true})
	if err != nil {
		return errs.ErrAccountNotFound
	}
	if acc.Balance.LessThan(amount) {
		return errs.ErrInsufficientBalance
	}
	_, err = q.AddAccountBalance(ctx, db.AddAccountBalanceParams{
		ID:      pgtype.UUID{Bytes: accountID, Valid: true},
		Balance: amount.Neg(),
	})
	return err
}

func creditAccount(ctx context.Context, q *db.Queries, accountID uuid.UUID, amount decimal.Decimal) error {
	_, err := q.AddAccountBalance(ctx, db.AddAccountBalanceParams{
		ID:      pgtype.UUID{Bytes: accountID, Valid: true},
		Balance: amount,
	})
	return err
}

func createTx(ctx context.Context, q *db.Queries, params domain.CreateTransactionParams) (domain.Transaction, error) {
	txDate := pgtype.Date{Time: time.Now(), Valid: true}
	if !params.TransactionDate.IsZero() {
		txDate.Time = params.TransactionDate
	}
	row, err := q.CreateTransaction(ctx, db.CreateTransactionParams{
		BookID:              pgtype.UUID{Bytes: params.BookID, Valid: true},
		FromAccountID:       uuidPtrToPg(params.FromAccountID),
		ToAccountID:         uuidPtrToPg(params.ToAccountID),
		CategoryID:          uuidPtrToPg(params.CategoryID),
		Amount:              params.Amount,
		Type:                string(params.Type),
		Note:                params.Note,
		Tags:                params.Tags,
		TransactionDate:     txDate,
		ParentTransactionID: uuidPtrToPg(params.ParentTransactionID),
	})
	if err != nil {
		return domain.Transaction{}, err
	}
	return toDomainTx(row), nil
}

func (s *service) verifyBookOwnership(ctx context.Context, userID, bookID uuid.UUID) error {
	book, err := s.bookRepo.GetByID(ctx, bookID)
	if err != nil {
		return errs.ErrBookNotFound
	}
	if book.UserID != userID {
		return errs.ErrBookForbidden
	}
	return nil
}

func toDomainTx(t db.Transaction) domain.Transaction {
	return domain.Transaction{
		ID:                  uuid.UUID(t.ID.Bytes),
		BookID:              uuid.UUID(t.BookID.Bytes),
		FromAccountID:       pgToUUIDPtr(t.FromAccountID),
		ToAccountID:         pgToUUIDPtr(t.ToAccountID),
		CategoryID:          pgToUUIDPtr(t.CategoryID),
		Amount:              t.Amount,
		Type:                domain.TransactionType(t.Type),
		Note:                t.Note,
		Tags:                t.Tags,
		TransactionDate:     t.TransactionDate.Time,
		ParentTransactionID: pgToUUIDPtr(t.ParentTransactionID),
		CreatedAt:           t.CreatedAt.Time,
	}
}

func uuidPtrToPg(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func pgToUUIDPtr(u pgtype.UUID) *uuid.UUID {
	if !u.Valid {
		return nil
	}
	id := uuid.UUID(u.Bytes)
	return &id
}
