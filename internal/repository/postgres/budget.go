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

type budgetRepo struct {
	q *db.Queries
}

func ProvideBudgetRepo(q *db.Queries) domain.BudgetRepository {
	return &budgetRepo{q: q}
}

func (r *budgetRepo) Create(ctx context.Context, params domain.CreateBudgetParams) (domain.Budget, error) {
	row, err := r.q.CreateBudget(ctx, db.CreateBudgetParams{
		BookID:    pgtype.UUID{Bytes: params.BookID, Valid: true},
		Name:      params.Name,
		Amount:    params.Amount,
		Period:    string(params.Period),
		StartDate: pgtype.Date{Time: params.StartDate, Valid: true},
	})
	if err != nil {
		return domain.Budget{}, err
	}
	budget := toBudget(row)

	for _, catID := range params.CategoryIDs {
		if err := r.q.AddBudgetCategory(ctx, db.AddBudgetCategoryParams{
			BudgetID:   pgtype.UUID{Bytes: budget.ID, Valid: true},
			CategoryID: pgtype.UUID{Bytes: catID, Valid: true},
		}); err != nil {
			return domain.Budget{}, err
		}
	}
	budget.CategoryIDs = params.CategoryIDs
	return budget, nil
}

func (r *budgetRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Budget, error) {
	row, err := r.q.GetBudget(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return domain.Budget{}, errs.ErrBudgetNotFound
	}
	budget := toBudget(row)
	budget.CategoryIDs, err = r.fetchCategoryIDs(ctx, id)
	if err != nil {
		return domain.Budget{}, err
	}
	return budget, nil
}

func (r *budgetRepo) ListByBook(ctx context.Context, bookID uuid.UUID) ([]domain.Budget, error) {
	rows, err := r.q.ListBudgetsByBook(ctx, pgtype.UUID{Bytes: bookID, Valid: true})
	if err != nil {
		return nil, err
	}
	budgets := make([]domain.Budget, len(rows))
	for i, row := range rows {
		b := toBudget(row)
		b.CategoryIDs, err = r.fetchCategoryIDs(ctx, b.ID)
		if err != nil {
			return nil, err
		}
		budgets[i] = b
	}
	return budgets, nil
}

func (r *budgetRepo) Update(ctx context.Context, params domain.UpdateBudgetParams) (domain.Budget, error) {
	row, err := r.q.UpdateBudget(ctx, db.UpdateBudgetParams{
		ID:        pgtype.UUID{Bytes: params.ID, Valid: true},
		Name:      params.Name,
		Amount:    params.Amount,
		Period:    string(params.Period),
		StartDate: pgtype.Date{Time: params.StartDate, Valid: true},
	})
	if err != nil {
		return domain.Budget{}, err
	}
	budget := toBudget(row)
	budget.CategoryIDs, err = r.fetchCategoryIDs(ctx, budget.ID)
	if err != nil {
		return domain.Budget{}, err
	}
	return budget, nil
}

func (r *budgetRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteBudget(ctx, pgtype.UUID{Bytes: id, Valid: true})
}

func (r *budgetRepo) AddCategory(ctx context.Context, budgetID, categoryID uuid.UUID) error {
	return r.q.AddBudgetCategory(ctx, db.AddBudgetCategoryParams{
		BudgetID:   pgtype.UUID{Bytes: budgetID, Valid: true},
		CategoryID: pgtype.UUID{Bytes: categoryID, Valid: true},
	})
}

func (r *budgetRepo) RemoveCategory(ctx context.Context, budgetID, categoryID uuid.UUID) error {
	return r.q.RemoveBudgetCategory(ctx, db.RemoveBudgetCategoryParams{
		BudgetID:   pgtype.UUID{Bytes: budgetID, Valid: true},
		CategoryID: pgtype.UUID{Bytes: categoryID, Valid: true},
	})
}

func (r *budgetRepo) GetConsumption(ctx context.Context, bookID, budgetID uuid.UUID, start, end time.Time) (decimal.Decimal, error) {
	return r.q.GetBudgetConsumption(ctx, db.GetBudgetConsumptionParams{
		BookID:            pgtype.UUID{Bytes: bookID, Valid: true},
		TransactionDate:   pgtype.Date{Time: start, Valid: true},
		TransactionDate_2: pgtype.Date{Time: end, Valid: true},
		BudgetID:          pgtype.UUID{Bytes: budgetID, Valid: true},
	})
}

func (r *budgetRepo) fetchCategoryIDs(ctx context.Context, budgetID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.q.ListBudgetCategoryIDs(ctx, pgtype.UUID{Bytes: budgetID, Valid: true})
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = uuid.UUID(row.Bytes)
	}
	return ids, nil
}

func toBudget(b db.Budget) domain.Budget {
	return domain.Budget{
		ID:        uuid.UUID(b.ID.Bytes),
		BookID:    uuid.UUID(b.BookID.Bytes),
		Name:      b.Name,
		Amount:    b.Amount,
		Period:    domain.BudgetPeriod(b.Period),
		StartDate: b.StartDate.Time,
		CreatedAt: b.CreatedAt.Time,
	}
}
