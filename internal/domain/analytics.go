package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// CashFlowPeriod is one period in a cash flow timeline.
type CashFlowPeriod struct {
	Period  time.Time
	Income  decimal.Decimal
	Expense decimal.Decimal
	NetFlow decimal.Decimal
}

// SpendingItem is a single category's expense total within a date range.
type SpendingItem struct {
	CategoryID   uuid.UUID
	CategoryName string
	ParentID     *uuid.UUID
	Total        decimal.Decimal
	Percentage   decimal.Decimal
}

// NetWorth is a snapshot of assets minus liabilities.
type NetWorth struct {
	Assets      decimal.Decimal
	Liabilities decimal.Decimal
	Total       decimal.Decimal
}

// CreditCardSummary is per credit card account utilization snapshot.
type CreditCardSummary struct {
	AccountID      uuid.UUID
	Name           string
	Balance        decimal.Decimal
	CreditLimit    decimal.Decimal
	Available      decimal.Decimal
	UtilizationPct decimal.Decimal
	BillingDate    *int32
	DueDate        *int32
}

// SavingGoalVelocity extends SavingGoal with a projected completion date.
type SavingGoalVelocity struct {
	SavingGoal
	EstimatedCompletion *time.Time
}

// ClaimExposure is the net outstanding receivables from claim/refund transactions.
type ClaimExposure struct {
	Receivables decimal.Decimal
	Recovered   decimal.Decimal
	Outstanding decimal.Decimal
}

//go:generate mockgen -source=$GOFILE -destination=mock/analytics_repo.go -package=mock
type AnalyticsRepository interface {
	GetCashFlowMonthly(ctx context.Context, bookID uuid.UUID, from, to time.Time) ([]CashFlowPeriod, error)
	GetCashFlowYearly(ctx context.Context, bookID uuid.UUID, from, to time.Time) ([]CashFlowPeriod, error)
	GetSpendingBreakdown(ctx context.Context, bookID uuid.UUID, from, to time.Time) ([]SpendingItem, error)
	GetNetWorth(ctx context.Context, bookID uuid.UUID) (NetWorth, error)
	GetCreditCardSummary(ctx context.Context, bookID uuid.UUID) ([]CreditCardSummary, error)
	GetClaimExposure(ctx context.Context, bookID uuid.UUID) (ClaimExposure, error)
}
