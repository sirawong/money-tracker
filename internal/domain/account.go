package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type AccountType string

const (
	AccountTypeCash       AccountType = "cash"
	AccountTypeBank       AccountType = "bank"
	AccountTypeCreditCard AccountType = "credit_card"
	AccountTypeLiability  AccountType = "liability"
)

type Account struct {
	ID                 uuid.UUID
	BookID             uuid.UUID
	Name               string
	Type               AccountType
	Balance            decimal.Decimal
	Currency           string
	CreditLimit        *decimal.Decimal // credit_card only
	BillingDate        *int32           // credit_card only
	DueDate            *int32           // credit_card only
	IncludeBillingDate bool
	CreatedAt          time.Time
}

type CreateAccountParams struct {
	BookID             uuid.UUID
	Name               string
	Type               AccountType
	Balance            decimal.Decimal
	Currency           string
	CreditLimit        *decimal.Decimal
	BillingDate        *int32
	DueDate            *int32
	IncludeBillingDate bool
}

type UpdateAccountParams struct {
	ID                 uuid.UUID
	Name               string
	Type               AccountType
	Currency           string
	CreditLimit        *decimal.Decimal
	BillingDate        *int32
	DueDate            *int32
	IncludeBillingDate bool
}

//go:generate mockgen -source=$GOFILE -destination=mock/account_repo.go -package=mock
type AccountRepository interface {
	Create(ctx context.Context, params CreateAccountParams) (Account, error)
	GetByID(ctx context.Context, id uuid.UUID) (Account, error)
	ListByBook(ctx context.Context, bookID uuid.UUID) ([]Account, error)
	Update(ctx context.Context, params UpdateAccountParams) (Account, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
