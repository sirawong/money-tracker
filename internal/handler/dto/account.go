package dto

import (
	"github.com/shopspring/decimal"

	"github.com/siraphopw/money-tracker/internal/domain"
)

type CreateAccountRequest struct {
	Name               string             `json:"name"                binding:"required"`
	Type               domain.AccountType `json:"type"                binding:"required,oneof=cash bank credit_card liability"`
	Balance            decimal.Decimal    `json:"balance"`
	Currency           string             `json:"currency"            binding:"omitempty,len=3"`
	CreditLimit        *decimal.Decimal   `json:"credit_limit"`
	BillingDate        *int32             `json:"billing_date"        binding:"omitempty,min=1,max=31"`
	DueDate            *int32             `json:"due_date"            binding:"omitempty,min=1,max=31"`
	IncludeBillingDate bool               `json:"include_billing_date"`
}

type UpdateAccountRequest struct {
	Name               string             `json:"name"                binding:"required"`
	Type               domain.AccountType `json:"type"                binding:"required,oneof=cash bank credit_card liability"`
	Currency           string             `json:"currency"            binding:"omitempty,len=3"`
	CreditLimit        *decimal.Decimal   `json:"credit_limit"`
	BillingDate        *int32             `json:"billing_date"        binding:"omitempty,min=1,max=31"`
	DueDate            *int32             `json:"due_date"            binding:"omitempty,min=1,max=31"`
	IncludeBillingDate bool               `json:"include_billing_date"`
}

type AccountResponse struct {
	ID                 string  `json:"id"`
	BookID             string  `json:"book_id"`
	Name               string  `json:"name"`
	Type               string  `json:"type"`
	Balance            string  `json:"balance"`
	Currency           string  `json:"currency"`
	CreditLimit        *string `json:"credit_limit,omitempty"`
	BillingDate        *int32  `json:"billing_date,omitempty"`
	DueDate            *int32  `json:"due_date,omitempty"`
	IncludeBillingDate bool    `json:"include_billing_date"`
	CreatedAt          string  `json:"created_at"`
}

func ToAccountResponse(a domain.Account) AccountResponse {
	resp := AccountResponse{
		ID:                 a.ID.String(),
		BookID:             a.BookID.String(),
		Name:               a.Name,
		Type:               string(a.Type),
		Balance:            a.Balance.String(),
		Currency:           a.Currency,
		BillingDate:        a.BillingDate,
		DueDate:            a.DueDate,
		IncludeBillingDate: a.IncludeBillingDate,
		CreatedAt:          a.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if a.CreditLimit != nil {
		s := a.CreditLimit.String()
		resp.CreditLimit = &s
	}
	return resp
}
