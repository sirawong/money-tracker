package dto

import (
	"github.com/shopspring/decimal"

	"github.com/siraphopw/money-tracker/internal/domain"
)

type CreateInstallmentRequest struct {
	AccountID    string          `json:"account_id"    binding:"required,uuid"`
	CategoryID   string          `json:"category_id"   binding:"required,uuid"`
	Name         string          `json:"name"          binding:"required"`
	TotalAmount  decimal.Decimal `json:"total_amount"  binding:"required"`
	TotalPeriods int             `json:"total_periods" binding:"required,min=1"`
	InterestRate decimal.Decimal `json:"interest_rate"`
	StartDate    string          `json:"start_date"    binding:"required"`
}

type InstallmentResponse struct {
	ID             string `json:"id"`
	BookID         string `json:"book_id"`
	AccountID      string `json:"account_id"`
	CategoryID     string `json:"category_id"`
	Name           string `json:"name"`
	TotalAmount    string `json:"total_amount"`
	TotalPeriods   int    `json:"total_periods"`
	CurrentPeriod  int    `json:"current_period"`
	MonthlyPayment string `json:"monthly_payment"`
	InterestRate   string `json:"interest_rate"`
	StartDate      string `json:"start_date"`
	NextDueDate    string `json:"next_due_date"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
}

func ToInstallmentResponse(p domain.InstallmentPlan) InstallmentResponse {
	return InstallmentResponse{
		ID:             p.ID.String(),
		BookID:         p.BookID.String(),
		AccountID:      p.AccountID.String(),
		CategoryID:     p.CategoryID.String(),
		Name:           p.Name,
		TotalAmount:    p.TotalAmount.String(),
		TotalPeriods:   p.TotalPeriods,
		CurrentPeriod:  p.CurrentPeriod,
		MonthlyPayment: p.MonthlyPayment().String(),
		InterestRate:   p.InterestRate.String(),
		StartDate:      p.StartDate.Format("2006-01-02"),
		NextDueDate:    p.NextDueDate().Format("2006-01-02"),
		Status:         string(p.Status),
		CreatedAt:      p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
