package dto

import (
	"github.com/shopspring/decimal"

	"github.com/siraphopw/money-tracker/internal/domain"
)

type CreateSavingGoalRequest struct {
	Name          string          `json:"name"           binding:"required"`
	TargetAmount  decimal.Decimal `json:"target_amount"  binding:"required"`
	CurrentAmount decimal.Decimal `json:"current_amount"`
	Deadline      *string         `json:"deadline"`
}

type UpdateSavingGoalRequest struct {
	Name         string          `json:"name"          binding:"required"`
	TargetAmount decimal.Decimal `json:"target_amount" binding:"required"`
	Deadline     *string         `json:"deadline"`
}

type AdjustAmountRequest struct {
	Amount decimal.Decimal `json:"amount" binding:"required"`
}

type SavingGoalResponse struct {
	ID            string  `json:"id"`
	BookID        string  `json:"book_id"`
	Name          string  `json:"name"`
	TargetAmount  string  `json:"target_amount"`
	CurrentAmount string  `json:"current_amount"`
	Progress      string  `json:"progress"`
	IsCompleted   bool    `json:"is_completed"`
	Deadline      *string `json:"deadline,omitempty"`
	DaysRemaining *int    `json:"days_remaining,omitempty"`
	CreatedAt     string  `json:"created_at"`
}

func ToSavingGoalResponse(g domain.SavingGoal) SavingGoalResponse {
	resp := SavingGoalResponse{
		ID:            g.ID.String(),
		BookID:        g.BookID.String(),
		Name:          g.Name,
		TargetAmount:  g.TargetAmount.String(),
		CurrentAmount: g.CurrentAmount.String(),
		Progress:      g.Progress().StringFixed(2),
		IsCompleted:   g.IsCompleted(),
		DaysRemaining: g.DaysRemaining(),
		CreatedAt:     g.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if g.Deadline != nil {
		s := g.Deadline.Format("2006-01-02")
		resp.Deadline = &s
	}
	return resp
}
