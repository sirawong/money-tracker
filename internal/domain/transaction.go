package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type TransactionType string

const (
	TransactionTypeIncome   TransactionType = "income"
	TransactionTypeExpense  TransactionType = "expense"
	TransactionTypeTransfer TransactionType = "transfer"
	TransactionTypeClaim    TransactionType = "claim"
	TransactionTypeRefund   TransactionType = "refund"
)

type Transaction struct {
	ID                  uuid.UUID
	BookID              uuid.UUID
	FromAccountID       *uuid.UUID
	ToAccountID         *uuid.UUID
	CategoryID          *uuid.UUID
	Amount              decimal.Decimal
	Type                TransactionType
	Note                *string
	Tags                []string
	TransactionDate     time.Time
	ParentTransactionID *uuid.UUID
	CreatedAt           time.Time
}

type CreateTransactionParams struct {
	BookID              uuid.UUID
	FromAccountID       *uuid.UUID
	ToAccountID         *uuid.UUID
	CategoryID          *uuid.UUID
	Amount              decimal.Decimal
	Type                TransactionType
	Note                *string
	Tags                []string
	TransactionDate     time.Time
	ParentTransactionID *uuid.UUID
}

type TransactionRepository interface {
	Create(ctx context.Context, params CreateTransactionParams) (Transaction, error)
	GetByID(ctx context.Context, id uuid.UUID) (Transaction, error)
	ListByBook(ctx context.Context, bookID uuid.UUID) ([]Transaction, error)
}
