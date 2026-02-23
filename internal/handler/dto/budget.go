package dto

import (
	"github.com/shopspring/decimal"

	"github.com/siraphopw/money-tracker/internal/domain"
)

type CreateBudgetRequest struct {
	Name        string          `json:"name"         binding:"required"`
	Amount      decimal.Decimal `json:"amount"       binding:"required"`
	Period      string          `json:"period"       binding:"required,oneof=monthly yearly"`
	StartDate   string          `json:"start_date"   binding:"required"`
	CategoryIDs []string        `json:"category_ids"`
}

type UpdateBudgetRequest struct {
	Name      string          `json:"name"       binding:"required"`
	Amount    decimal.Decimal `json:"amount"     binding:"required"`
	Period    string          `json:"period"     binding:"required,oneof=monthly yearly"`
	StartDate string          `json:"start_date" binding:"required"`
}

type AddCategoryRequest struct {
	CategoryID string `json:"category_id" binding:"required,uuid"`
}

type BudgetResponse struct {
	ID          string   `json:"id"`
	BookID      string   `json:"book_id"`
	Name        string   `json:"name"`
	Amount      string   `json:"amount"`
	Period      string   `json:"period"`
	StartDate   string   `json:"start_date"`
	CategoryIDs []string `json:"category_ids"`
	Consumed    string   `json:"consumed"`
	Remaining   string   `json:"remaining"`
	OverBudget  bool     `json:"over_budget"`
	CreatedAt   string   `json:"created_at"`
}

func ToBudgetResponse(bc domain.BudgetConsumption) BudgetResponse {
	b := bc.Budget
	catIDs := make([]string, len(b.CategoryIDs))
	for i, id := range b.CategoryIDs {
		catIDs[i] = id.String()
	}
	return BudgetResponse{
		ID:          b.ID.String(),
		BookID:      b.BookID.String(),
		Name:        b.Name,
		Amount:      b.Amount.String(),
		Period:      string(b.Period),
		StartDate:   b.StartDate.Format("2006-01-02"),
		CategoryIDs: catIDs,
		Consumed:    bc.Consumed.String(),
		Remaining:   bc.Remaining.String(),
		OverBudget:  bc.OverBudget,
		CreatedAt:   b.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
