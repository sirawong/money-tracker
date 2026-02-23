package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/internal/repository/db"
)

type savingGoalRepo struct {
	q *db.Queries
}

func ProvideSavingGoalRepo(q *db.Queries) domain.SavingGoalRepository {
	return &savingGoalRepo{q: q}
}

func (r *savingGoalRepo) Create(ctx context.Context, params domain.CreateSavingGoalParams) (domain.SavingGoal, error) {
	row, err := r.q.CreateSavingGoal(ctx, db.CreateSavingGoalParams{
		BookID:        pgtype.UUID{Bytes: params.BookID, Valid: true},
		Name:          params.Name,
		TargetAmount:  params.TargetAmount,
		CurrentAmount: params.CurrentAmount,
		Deadline:      timePtrToDate(params.Deadline),
	})
	if err != nil {
		return domain.SavingGoal{}, err
	}
	return toSavingGoal(row), nil
}

func (r *savingGoalRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.SavingGoal, error) {
	row, err := r.q.GetSavingGoal(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return domain.SavingGoal{}, errs.ErrSavingGoalNotFound
	}
	return toSavingGoal(row), nil
}

func (r *savingGoalRepo) ListByBook(ctx context.Context, bookID uuid.UUID) ([]domain.SavingGoal, error) {
	rows, err := r.q.ListSavingGoalsByBook(ctx, pgtype.UUID{Bytes: bookID, Valid: true})
	if err != nil {
		return nil, err
	}
	goals := make([]domain.SavingGoal, len(rows))
	for i, row := range rows {
		goals[i] = toSavingGoal(row)
	}
	return goals, nil
}

func (r *savingGoalRepo) Update(ctx context.Context, params domain.UpdateSavingGoalParams) (domain.SavingGoal, error) {
	row, err := r.q.UpdateSavingGoal(ctx, db.UpdateSavingGoalParams{
		ID:           pgtype.UUID{Bytes: params.ID, Valid: true},
		Name:         params.Name,
		TargetAmount: params.TargetAmount,
		Deadline:     timePtrToDate(params.Deadline),
	})
	if err != nil {
		return domain.SavingGoal{}, err
	}
	return toSavingGoal(row), nil
}

func (r *savingGoalRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteSavingGoal(ctx, pgtype.UUID{Bytes: id, Valid: true})
}

func (r *savingGoalRepo) Adjust(ctx context.Context, id uuid.UUID, delta decimal.Decimal) (domain.SavingGoal, error) {
	row, err := r.q.AdjustSavingGoalAmount(ctx, db.AdjustSavingGoalAmountParams{
		ID:            pgtype.UUID{Bytes: id, Valid: true},
		CurrentAmount: delta,
	})
	if err != nil {
		return domain.SavingGoal{}, err
	}
	return toSavingGoal(row), nil
}

func toSavingGoal(g db.SavingGoal) domain.SavingGoal {
	return domain.SavingGoal{
		ID:            uuid.UUID(g.ID.Bytes),
		BookID:        uuid.UUID(g.BookID.Bytes),
		Name:          g.Name,
		TargetAmount:  g.TargetAmount,
		CurrentAmount: g.CurrentAmount,
		Deadline:      datePtrFromPg(g.Deadline),
		CreatedAt:     g.CreatedAt.Time,
	}
}

func timePtrToDate(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}

func datePtrFromPg(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	return &d.Time
}
