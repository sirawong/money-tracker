package installment

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
	db "github.com/siraphopw/money-tracker/internal/repository/db"
)

type Service interface {
	Create(ctx context.Context, userID uuid.UUID, params domain.CreateInstallmentParams) (domain.InstallmentPlan, error)
	List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.InstallmentPlan, error)
	Get(ctx context.Context, userID, planID uuid.UUID) (domain.InstallmentPlan, error)
	Pay(ctx context.Context, userID, planID uuid.UUID) (domain.InstallmentPlan, error)
	Cancel(ctx context.Context, userID, planID uuid.UUID) (domain.InstallmentPlan, error)
}

type service struct {
	pool        *pgxpool.Pool
	installRepo domain.InstallmentRepository
	bookRepo    domain.BookRepository
	txRepo      domain.TransactionRepository
}

func ProvideService(
	pool *pgxpool.Pool,
	installRepo domain.InstallmentRepository,
	bookRepo domain.BookRepository,
	txRepo domain.TransactionRepository,
) Service {
	return &service{pool: pool, installRepo: installRepo, bookRepo: bookRepo, txRepo: txRepo}
}

func (s *service) Create(ctx context.Context, userID uuid.UUID, params domain.CreateInstallmentParams) (domain.InstallmentPlan, error) {
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.InstallmentPlan{}, err
	}
	return s.installRepo.Create(ctx, params)
}

func (s *service) List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.InstallmentPlan, error) {
	if err := s.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return nil, err
	}
	return s.installRepo.ListByBook(ctx, bookID)
}

func (s *service) Get(ctx context.Context, userID, planID uuid.UUID) (domain.InstallmentPlan, error) {
	plan, err := s.installRepo.GetByID(ctx, planID)
	if err != nil {
		return domain.InstallmentPlan{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, plan.BookID); err != nil {
		return domain.InstallmentPlan{}, errs.ErrInstallmentForbidden
	}
	return plan, nil
}

// Pay debits the account for the current period and advances current_period atomically.
func (s *service) Pay(ctx context.Context, userID, planID uuid.UUID) (domain.InstallmentPlan, error) {
	plan, err := s.installRepo.GetByID(ctx, planID)
	if err != nil {
		return domain.InstallmentPlan{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, plan.BookID); err != nil {
		return domain.InstallmentPlan{}, errs.ErrInstallmentForbidden
	}
	if plan.Status != domain.InstallmentStatusActive {
		return domain.InstallmentPlan{}, errs.ErrInstallmentNotActive
	}
	if plan.CurrentPeriod >= plan.TotalPeriods {
		return domain.InstallmentPlan{}, errs.ErrInstallmentAlreadyPaid
	}

	payment := plan.MonthlyPayment()
	dueDate := plan.NextDueDate()

	pgxTx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.InstallmentPlan{}, err
	}
	defer pgxTx.Rollback(ctx) //nolint:errcheck

	q := db.New(pgxTx)

	// Lock account and check balance
	acc, err := q.GetAccountForUpdate(ctx, pgtype.UUID{Bytes: plan.AccountID, Valid: true})
	if err != nil {
		return domain.InstallmentPlan{}, errs.ErrAccountNotFound
	}
	if acc.Balance.LessThan(payment) {
		return domain.InstallmentPlan{}, errs.ErrInsufficientBalance
	}

	// Debit account
	if _, err := q.AddAccountBalance(ctx, db.AddAccountBalanceParams{
		ID:      pgtype.UUID{Bytes: plan.AccountID, Valid: true},
		Balance: payment.Neg(),
	}); err != nil {
		return domain.InstallmentPlan{}, err
	}

	// Create expense transaction record
	catID := pgtype.UUID{Bytes: plan.CategoryID, Valid: true}
	fromID := pgtype.UUID{Bytes: plan.AccountID, Valid: true}
	if _, err := q.CreateTransaction(ctx, db.CreateTransactionParams{
		BookID:          pgtype.UUID{Bytes: plan.BookID, Valid: true},
		FromAccountID:   fromID,
		CategoryID:      catID,
		Amount:          payment,
		Type:            string(domain.TransactionTypeExpense),
		TransactionDate: pgtype.Date{Time: dueDate, Valid: true},
	}); err != nil {
		return domain.InstallmentPlan{}, err
	}

	// Advance period
	updated, err := q.PayInstallmentPeriod(ctx, pgtype.UUID{Bytes: planID, Valid: true})
	if err != nil {
		return domain.InstallmentPlan{}, errs.ErrInstallmentNotActive
	}

	if err := pgxTx.Commit(ctx); err != nil {
		return domain.InstallmentPlan{}, err
	}

	return toInstallmentFromDB(updated), nil
}

func (s *service) Cancel(ctx context.Context, userID, planID uuid.UUID) (domain.InstallmentPlan, error) {
	plan, err := s.installRepo.GetByID(ctx, planID)
	if err != nil {
		return domain.InstallmentPlan{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, plan.BookID); err != nil {
		return domain.InstallmentPlan{}, errs.ErrInstallmentForbidden
	}
	return s.installRepo.Cancel(ctx, planID)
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

func toInstallmentFromDB(p db.InstallmentPlan) domain.InstallmentPlan {
	return domain.InstallmentPlan{
		ID:            uuid.UUID(p.ID.Bytes),
		BookID:        uuid.UUID(p.BookID.Bytes),
		AccountID:     uuid.UUID(p.AccountID.Bytes),
		CategoryID:    uuid.UUID(p.CategoryID.Bytes),
		Name:          p.Name,
		TotalAmount:   p.TotalAmount,
		TotalPeriods:  int(p.TotalPeriods),
		CurrentPeriod: int(p.CurrentPeriod),
		InterestRate:  p.InterestRate,
		StartDate:     p.StartDate.Time,
		Status:        domain.InstallmentStatus(p.Status),
		CreatedAt:     p.CreatedAt.Time,
	}
}
