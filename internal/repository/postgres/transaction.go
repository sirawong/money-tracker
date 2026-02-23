package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/internal/repository/db"
)

type transactionRepo struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func ProvideTransactionRepo(pool *pgxpool.Pool, q *db.Queries) domain.TransactionRepository {
	return &transactionRepo{pool: pool, q: q}
}

func (r *transactionRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Transaction, error) {
	row, err := r.q.GetTransaction(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return domain.Transaction{}, errs.ErrTransactionNotFound
	}
	return toTransaction(row), nil
}

func (r *transactionRepo) ListByBook(ctx context.Context, bookID uuid.UUID) ([]domain.Transaction, error) {
	rows, err := r.q.ListTransactionsByBook(ctx, pgtype.UUID{Bytes: bookID, Valid: true})
	if err != nil {
		return nil, err
	}
	txs := make([]domain.Transaction, len(rows))
	for i, row := range rows {
		txs[i] = toTransaction(row)
	}
	return txs, nil
}

// CreateAtomic creates a transaction record, atomically debiting FromAccountID (if set)
// and crediting ToAccountID (if set) within a single DB transaction.
func (r *transactionRepo) CreateAtomic(ctx context.Context, params domain.CreateTransactionParams) (domain.Transaction, error) {
	pgxTx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Transaction{}, err
	}
	defer pgxTx.Rollback(ctx) //nolint:errcheck

	q := db.New(pgxTx)

	if params.FromAccountID != nil {
		if err := debitBalance(ctx, q, *params.FromAccountID, params.Amount); err != nil {
			return domain.Transaction{}, err
		}
	}
	if params.ToAccountID != nil {
		if err := creditBalance(ctx, q, *params.ToAccountID, params.Amount); err != nil {
			return domain.Transaction{}, err
		}
	}

	txDate := pgtype.Date{Time: time.Now(), Valid: true}
	if !params.TransactionDate.IsZero() {
		txDate.Time = params.TransactionDate
	}

	row, err := q.CreateTransaction(ctx, db.CreateTransactionParams{
		BookID:              pgtype.UUID{Bytes: params.BookID, Valid: true},
		FromAccountID:       uuidPtrToUUID(params.FromAccountID),
		ToAccountID:         uuidPtrToUUID(params.ToAccountID),
		CategoryID:          uuidPtrToUUID(params.CategoryID),
		Amount:              params.Amount,
		Type:                string(params.Type),
		Note:                params.Note,
		Tags:                params.Tags,
		TransactionDate:     txDate,
		ParentTransactionID: uuidPtrToUUID(params.ParentTransactionID),
	})
	if err != nil {
		return domain.Transaction{}, err
	}

	if err := pgxTx.Commit(ctx); err != nil {
		return domain.Transaction{}, err
	}
	return toTransaction(row), nil
}

func debitBalance(ctx context.Context, q *db.Queries, accountID uuid.UUID, amount decimal.Decimal) error {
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

func creditBalance(ctx context.Context, q *db.Queries, accountID uuid.UUID, amount decimal.Decimal) error {
	_, err := q.AddAccountBalance(ctx, db.AddAccountBalanceParams{
		ID:      pgtype.UUID{Bytes: accountID, Valid: true},
		Balance: amount,
	})
	return err
}

func toTransaction(t db.Transaction) domain.Transaction {
	return domain.Transaction{
		ID:                  uuid.UUID(t.ID.Bytes),
		BookID:              uuid.UUID(t.BookID.Bytes),
		FromAccountID:       uuidToPtr(t.FromAccountID),
		ToAccountID:         uuidToPtr(t.ToAccountID),
		CategoryID:          uuidToPtr(t.CategoryID),
		Amount:              t.Amount,
		Type:                domain.TransactionType(t.Type),
		Note:                t.Note,
		Tags:                t.Tags,
		TransactionDate:     t.TransactionDate.Time,
		ParentTransactionID: uuidToPtr(t.ParentTransactionID),
		CreatedAt:           t.CreatedAt.Time,
	}
}

func uuidPtrToUUID(u *uuid.UUID) pgtype.UUID {
	if u == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *u, Valid: true}
}

func uuidToPtr(u pgtype.UUID) *uuid.UUID {
	if !u.Valid {
		return nil
	}
	id := uuid.UUID(u.Bytes)
	return &id
}
