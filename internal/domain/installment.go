package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var ErrInstallmentNotFound = errors.New("installment plan not found")
var ErrInstallmentForbidden = errors.New("access to installment plan forbidden")
var ErrInstallmentNotActive = errors.New("installment plan is not active")
var ErrInstallmentAlreadyPaid = errors.New("all periods have been paid")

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

type InstallmentRepository interface {
	Create(ctx context.Context, params CreateInstallmentParams) (InstallmentPlan, error)
	GetByID(ctx context.Context, id uuid.UUID) (InstallmentPlan, error)
	ListByBook(ctx context.Context, bookID uuid.UUID) ([]InstallmentPlan, error)
	PayPeriod(ctx context.Context, id uuid.UUID) (InstallmentPlan, error)
	Cancel(ctx context.Context, id uuid.UUID) (InstallmentPlan, error)
}
