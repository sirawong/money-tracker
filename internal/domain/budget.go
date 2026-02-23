package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var ErrBudgetNotFound = errors.New("budget not found")
var ErrBudgetForbidden = errors.New("access to budget forbidden")

type BudgetPeriod string

const (
	BudgetPeriodMonthly BudgetPeriod = "monthly"
	BudgetPeriodYearly  BudgetPeriod = "yearly"
)

type Budget struct {
	ID          uuid.UUID
	BookID      uuid.UUID
	Name        string
	Amount      decimal.Decimal
	Period      BudgetPeriod
	StartDate   time.Time
	CategoryIDs []uuid.UUID
	CreatedAt   time.Time
}

// CurrentPeriodRange returns the start and end of the current billing period.
func (b Budget) CurrentPeriodRange() (start, end time.Time) {
	now := time.Now().UTC()
	switch b.Period {
	case BudgetPeriodYearly:
		start = time.Date(now.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
		end = time.Date(now.Year(), 12, 31, 0, 0, 0, 0, time.UTC)
	default: // monthly
		start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		end = start.AddDate(0, 1, -1)
	}
	return
}

type BudgetConsumption struct {
	Budget     Budget
	Consumed   decimal.Decimal
	Remaining  decimal.Decimal
	OverBudget bool
}

type CreateBudgetParams struct {
	BookID      uuid.UUID
	Name        string
	Amount      decimal.Decimal
	Period      BudgetPeriod
	StartDate   time.Time
	CategoryIDs []uuid.UUID
}

type UpdateBudgetParams struct {
	ID        uuid.UUID
	Name      string
	Amount    decimal.Decimal
	Period    BudgetPeriod
	StartDate time.Time
}

type BudgetRepository interface {
	Create(ctx context.Context, params CreateBudgetParams) (Budget, error)
	GetByID(ctx context.Context, id uuid.UUID) (Budget, error)
	ListByBook(ctx context.Context, bookID uuid.UUID) ([]Budget, error)
	Update(ctx context.Context, params UpdateBudgetParams) (Budget, error)
	Delete(ctx context.Context, id uuid.UUID) error
	AddCategory(ctx context.Context, budgetID, categoryID uuid.UUID) error
	RemoveCategory(ctx context.Context, budgetID, categoryID uuid.UUID) error
	GetConsumption(ctx context.Context, bookID, budgetID uuid.UUID, start, end time.Time) (decimal.Decimal, error)
}
