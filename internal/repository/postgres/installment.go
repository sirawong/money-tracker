package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/internal/repository/db"
)

type installmentRepo struct {
	q *db.Queries
}

func ProvideInstallmentRepo(q *db.Queries) domain.InstallmentRepository {
	return &installmentRepo{q: q}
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

func (r *installmentRepo) PayPeriod(ctx context.Context, id uuid.UUID) (domain.InstallmentPlan, error) {
	row, err := r.q.PayInstallmentPeriod(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return domain.InstallmentPlan{}, errs.ErrInstallmentNotActive
	}
	return toInstallment(row), nil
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
