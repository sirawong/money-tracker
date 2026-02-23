package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var ErrSavingGoalNotFound = errors.New("saving goal not found")
var ErrSavingGoalForbidden = errors.New("access to saving goal forbidden")
var ErrWithdrawExceedsBalance = errors.New("withdraw amount exceeds current savings")

type SavingGoal struct {
	ID            uuid.UUID
	BookID        uuid.UUID
	Name          string
	TargetAmount  decimal.Decimal
	CurrentAmount decimal.Decimal
	Deadline      *time.Time
	CreatedAt     time.Time
}

// Progress returns completion percentage (0-100).
func (g SavingGoal) Progress() decimal.Decimal {
	if g.TargetAmount.IsZero() {
		return decimal.Zero
	}
	return g.CurrentAmount.Div(g.TargetAmount).Mul(decimal.NewFromInt(100))
}

// IsCompleted returns true when current_amount >= target_amount.
func (g SavingGoal) IsCompleted() bool {
	return g.CurrentAmount.GreaterThanOrEqual(g.TargetAmount)
}

// DaysRemaining returns days until deadline, nil if no deadline or already past.
func (g SavingGoal) DaysRemaining() *int {
	if g.Deadline == nil {
		return nil
	}
	days := int(time.Until(*g.Deadline).Hours() / 24)
	if days < 0 {
		days = 0
	}
	return &days
}

type CreateSavingGoalParams struct {
	BookID        uuid.UUID
	Name          string
	TargetAmount  decimal.Decimal
	CurrentAmount decimal.Decimal
	Deadline      *time.Time
}

type UpdateSavingGoalParams struct {
	ID           uuid.UUID
	Name         string
	TargetAmount decimal.Decimal
	Deadline     *time.Time
}

type SavingGoalRepository interface {
	Create(ctx context.Context, params CreateSavingGoalParams) (SavingGoal, error)
	GetByID(ctx context.Context, id uuid.UUID) (SavingGoal, error)
	ListByBook(ctx context.Context, bookID uuid.UUID) ([]SavingGoal, error)
	Update(ctx context.Context, params UpdateSavingGoalParams) (SavingGoal, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Adjust(ctx context.Context, id uuid.UUID, delta decimal.Decimal) (SavingGoal, error)
}
