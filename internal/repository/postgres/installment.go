package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/internal/repository/db"
)

type installmentRepo struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func ProvideInstallmentRepo(pool *pgxpool.Pool, q *db.Queries) domain.InstallmentRepository {
	return &installmentRepo{pool: pool, q: q}
}

func (r *installmentRepo) Create(ctx context.Context, params domain.CreateInstallmentParams) (domain.InstallmentPlan, error) {
	row, err := r.q.CreateInstallmentPlan(ctx, db.CreateInstallmentPlanParams{
		BookID:       pgtype.UUID{Bytes: params.BookID, Valid: true},
		AccountID:    pgtype.UUID{Bytes: params.AccountID, Valid: true},
		CategoryID:   pgtype.UUID{Bytes: params.CategoryID, Valid: true},
		Name:         params.Name,
		TotalAmount:  params.TotalAmount,
		TotalPeriods: int32(params.TotalPeriods),
		InterestRate: params.InterestRate,
		StartDate:    pgtype.Date{Time: params.StartDate, Valid: true},
	})
	if err != nil {
		return domain.InstallmentPlan{}, err
	}
	return toInstallment(row), nil
}

func (r *installmentRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.InstallmentPlan, error) {
	row, err := r.q.GetInstallmentPlan(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return domain.InstallmentPlan{}, errs.ErrInstallmentNotFound
	}
	return toInstallment(row), nil
}

func (r *installmentRepo) ListByBook(ctx context.Context, bookID uuid.UUID) ([]domain.InstallmentPlan, error) {
	rows, err := r.q.ListInstallmentPlansByBook(ctx, pgtype.UUID{Bytes: bookID, Valid: true})
	if err != nil {
		return nil, err
	}
	plans := make([]domain.InstallmentPlan, len(rows))
	for i, row := range rows {
		plans[i] = toInstallment(row)
	}
	return plans, nil
}

// Pay atomically debits the account, records an expense transaction, and advances the period.
func (r *installmentRepo) Pay(ctx context.Context, plan domain.InstallmentPlan) (domain.InstallmentPlan, error) {
	payment := plan.MonthlyPayment()
	dueDate := plan.NextDueDate()

	pgxTx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.InstallmentPlan{}, err
	}
	defer pgxTx.Rollback(ctx) //nolint:errcheck

	q := db.New(pgxTx)

	acc, err := q.GetAccountForUpdate(ctx, pgtype.UUID{Bytes: plan.AccountID, Valid: true})
	if err != nil {
		return domain.InstallmentPlan{}, errs.ErrAccountNotFound
	}
	if acc.Balance.LessThan(payment) {
		return domain.InstallmentPlan{}, errs.ErrInsufficientBalance
	}

	if _, err := q.AddAccountBalance(ctx, db.AddAccountBalanceParams{
		ID:      pgtype.UUID{Bytes: plan.AccountID, Valid: true},
		Balance: payment.Neg(),
	}); err != nil {
		return domain.InstallmentPlan{}, err
	}

	if _, err := q.CreateTransaction(ctx, db.CreateTransactionParams{
		BookID:          pgtype.UUID{Bytes: plan.BookID, Valid: true},
		FromAccountID:   pgtype.UUID{Bytes: plan.AccountID, Valid: true},
		CategoryID:      pgtype.UUID{Bytes: plan.CategoryID, Valid: true},
		Amount:          payment,
		Type:            string(domain.TransactionTypeExpense),
		TransactionDate: pgtype.Date{Time: dueDate, Valid: true},
	}); err != nil {
		return domain.InstallmentPlan{}, err
	}

	updated, err := q.PayInstallmentPeriod(ctx, pgtype.UUID{Bytes: plan.ID, Valid: true})
	if err != nil {
		return domain.InstallmentPlan{}, errs.ErrInstallmentNotActive
	}

	if err := pgxTx.Commit(ctx); err != nil {
		return domain.InstallmentPlan{}, err
	}
	return toInstallment(updated), nil
}

func (r *installmentRepo) Cancel(ctx context.Context, id uuid.UUID) (domain.InstallmentPlan, error) {
	row, err := r.q.CancelInstallmentPlan(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return domain.InstallmentPlan{}, errs.ErrInstallmentNotActive
	}
	return toInstallment(row), nil
}

func toInstallment(p db.InstallmentPlan) domain.InstallmentPlan {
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
