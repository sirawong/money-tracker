package dto

import (
	"github.com/shopspring/decimal"

	"github.com/siraphopw/money-tracker/internal/domain"
)

type CreateTransactionRequest struct {
	FromAccountID       *string         `json:"from_account_id"`
	ToAccountID         *string         `json:"to_account_id"`
	CategoryID          *string         `json:"category_id"`
	Amount              decimal.Decimal `json:"amount"                binding:"required"`
	Type                string          `json:"type"                  binding:"required,oneof=income expense transfer claim refund"`
	Note                *string         `json:"note"`
	Tags                []string        `json:"tags"`
	TransactionDate     *string         `json:"transaction_date"`
	ParentTransactionID *string         `json:"parent_transaction_id"`
}

type TransactionResponse struct {
	ID                  string   `json:"id"`
	BookID              string   `json:"book_id"`
	FromAccountID       *string  `json:"from_account_id,omitempty"`
	ToAccountID         *string  `json:"to_account_id,omitempty"`
	CategoryID          *string  `json:"category_id,omitempty"`
	Amount              string   `json:"amount"`
	Type                string   `json:"type"`
	Note                *string  `json:"note,omitempty"`
	Tags                []string `json:"tags"`
	TransactionDate     string   `json:"transaction_date"`
	ParentTransactionID *string  `json:"parent_transaction_id,omitempty"`
	CreatedAt           string   `json:"created_at"`
}

func ToTransactionResponse(t domain.Transaction) TransactionResponse {
	resp := TransactionResponse{
		ID:              t.ID.String(),
		BookID:          t.BookID.String(),
		Amount:          t.Amount.String(),
		Type:            string(t.Type),
		Note:            t.Note,
		Tags:            t.Tags,
		TransactionDate: t.TransactionDate.Format("2006-01-02"),
		CreatedAt:       t.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if t.FromAccountID != nil {
		s := t.FromAccountID.String()
		resp.FromAccountID = &s
	}
	if t.ToAccountID != nil {
		s := t.ToAccountID.String()
		resp.ToAccountID = &s
	}
	if t.CategoryID != nil {
		s := t.CategoryID.String()
		resp.CategoryID = &s
	}
	if t.ParentTransactionID != nil {
		s := t.ParentTransactionID.String()
		resp.ParentTransactionID = &s
	}
	if resp.Tags == nil {
		resp.Tags = []string{}
	}
	return resp
}
