package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type InstallmentStatus string

const (
	InstallmentStatusActive    InstallmentStatus = "active"
	InstallmentStatusCompleted InstallmentStatus = "completed"
	InstallmentStatusCancelled InstallmentStatus = "cancelled"
)

type InstallmentPlan struct {
	ID            uuid.UUID
	BookID        uuid.UUID
	AccountID     uuid.UUID
	CategoryID    uuid.UUID
	Name          string
	TotalAmount   decimal.Decimal
	TotalPeriods  int
	CurrentPeriod int
	InterestRate  decimal.Decimal // e.g., 0.05 = 5%
	StartDate     time.Time
	Status        InstallmentStatus
	CreatedAt     time.Time
}

// MonthlyPayment returns the amount due per period.
func (p InstallmentPlan) MonthlyPayment() decimal.Decimal {
	total := p.TotalAmount.Mul(decimal.NewFromInt(1).Add(p.InterestRate))
	return total.Div(decimal.NewFromInt(int64(p.TotalPeriods)))
}

// NextDueDate returns the date for the next unpaid period.
func (p InstallmentPlan) NextDueDate() time.Time {
	return p.StartDate.AddDate(0, p.CurrentPeriod, 0)
}

type CreateInstallmentParams struct {
	BookID       uuid.UUID
	AccountID    uuid.UUID
	CategoryID   uuid.UUID
	Name         string
	TotalAmount  decimal.Decimal
	TotalPeriods int
	InterestRate decimal.Decimal
	StartDate    time.Time
}

//go:generate mockgen -source=$GOFILE -destination=mock/installment_repo.go -package=mock
type InstallmentRepository interface {
	Create(ctx context.Context, params CreateInstallmentParams) (InstallmentPlan, error)
	GetByID(ctx context.Context, id uuid.UUID) (InstallmentPlan, error)
	ListByBook(ctx context.Context, bookID uuid.UUID) ([]InstallmentPlan, error)
	// Pay atomically debits the account, records an expense transaction, and advances the period.
	Pay(ctx context.Context, plan InstallmentPlan) (InstallmentPlan, error)
	Cancel(ctx context.Context, id uuid.UUID) (InstallmentPlan, error)
}
