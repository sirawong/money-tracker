package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var ErrTransactionNotFound = errors.New("transaction not found")
var ErrTransactionForbidden = errors.New("access to transaction forbidden")
var ErrInsufficientBalance = errors.New("insufficient balance")
var ErrSameAccount = errors.New("from and to account must be different")
var ErrInvalidClaimRef = errors.New("parent transaction must be a claim")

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
