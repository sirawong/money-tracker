package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/handler/middleware"
	"github.com/siraphopw/money-tracker/internal/handler/response"
	analytics "github.com/siraphopw/money-tracker/internal/service/analytics"
	"github.com/siraphopw/money-tracker/pkg/token"
)

type AnalyticsHandler struct {
	svc analytics.Service
}

func ProvideAnalyticsHandler(svc analytics.Service) *AnalyticsHandler {
	return &AnalyticsHandler{svc: svc}
}

func (h *AnalyticsHandler) CashFlow(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	period := ctx.DefaultQuery("period", "monthly")
	from, to, err := parseDateRange(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	data, err := h.svc.GetCashFlow(ctx, userID, bookID, period, from, to)
	if err != nil {
		response.HandleResponse(ctx, nil, err)
		return
	}
	resp := make([]gin.H, len(data))
	for i, p := range data {
		resp[i] = gin.H{
			"period":   p.Period.Format("2006-01-02"),
			"income":   p.Income.String(),
			"expense":  p.Expense.String(),
			"net_flow": p.NetFlow.String(),
		}
	}
	response.HandleResponse(ctx, resp, nil)
}

func (h *AnalyticsHandler) SpendingBreakdown(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	from, to, err := parseDateRange(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	items, err := h.svc.GetSpendingBreakdown(ctx, userID, bookID, from, to)
	if err != nil {
		response.HandleResponse(ctx, nil, err)
		return
	}
	resp := make([]gin.H, len(items))
	for i, item := range items {
		entry := gin.H{
			"category_id":   item.CategoryID.String(),
			"category_name": item.CategoryName,
			"total":         item.Total.String(),
			"percentage":    item.Percentage.StringFixed(2),
		}
		if item.ParentID != nil {
			entry["parent_id"] = item.ParentID.String()
		}
		resp[i] = entry
	}
	response.HandleResponse(ctx, resp, nil)
}

func (h *AnalyticsHandler) NetWorth(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	nw, err := h.svc.GetNetWorth(ctx, userID, bookID)
	if err != nil {
		response.HandleResponse(ctx, nil, err)
		return
	}
	response.HandleResponse(ctx, gin.H{
		"assets":      nw.Assets.String(),
		"liabilities": nw.Liabilities.String(),
		"total":       nw.Total.String(),
	}, nil)
}

func (h *AnalyticsHandler) CreditCards(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	cards, err := h.svc.GetCreditCardSummary(ctx, userID, bookID)
	if err != nil {
		response.HandleResponse(ctx, nil, err)
		return
	}
	resp := make([]gin.H, len(cards))
	for i, c := range cards {
		entry := gin.H{
			"account_id":      c.AccountID.String(),
			"name":            c.Name,
			"balance":         c.Balance.String(),
			"credit_limit":    c.CreditLimit.String(),
			"available":       c.Available.String(),
			"utilization_pct": c.UtilizationPct.StringFixed(2),
		}
		if c.BillingDate != nil {
			entry["billing_date"] = *c.BillingDate
		}
		if c.DueDate != nil {
			entry["due_date"] = *c.DueDate
		}
		resp[i] = entry
	}
	response.HandleResponse(ctx, resp, nil)
}

func (h *AnalyticsHandler) SavingGoalVelocity(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	goals, err := h.svc.GetSavingGoalVelocity(ctx, userID, bookID)
	if err != nil {
		response.HandleResponse(ctx, nil, err)
		return
	}
	resp := make([]gin.H, len(goals))
	for i, g := range goals {
		entry := gin.H{
			"id":             g.ID.String(),
			"name":           g.Name,
			"target_amount":  g.TargetAmount.String(),
			"current_amount": g.CurrentAmount.String(),
			"progress":       g.Progress().StringFixed(2),
			"is_completed":   g.IsCompleted(),
		}
		if g.EstimatedCompletion != nil {
			entry["estimated_completion"] = g.EstimatedCompletion.Format("2006-01-02")
		}
		resp[i] = entry
	}
	response.HandleResponse(ctx, resp, nil)
}

func (h *AnalyticsHandler) ClaimExposure(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	exposure, err := h.svc.GetClaimExposure(ctx, userID, bookID)
	if err != nil {
		response.HandleResponse(ctx, nil, err)
		return
	}
	response.HandleResponse(ctx, gin.H{
		"receivables": exposure.Receivables.String(),
		"recovered":   exposure.Recovered.String(),
		"outstanding": exposure.Outstanding.String(),
	}, nil)
}

func parseDateRange(ctx *gin.Context) (time.Time, time.Time, error) {
	fromStr := ctx.Query("from")
	toStr := ctx.Query("to")
	if fromStr == "" || toStr == "" {
		now := time.Now()
		from := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(now.Year(), 12, 31, 0, 0, 0, 0, time.UTC)
		return from, to, nil
	}
	from, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid from date, use YYYY-MM-DD")
	}
	to, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid to date, use YYYY-MM-DD")
	}
	return from, to, nil
}
