package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/handler/middleware"
	"github.com/siraphopw/money-tracker/internal/service/installment"
	"github.com/siraphopw/money-tracker/pkg/token"
)

type InstallmentHandler struct {
	svc *installment.Service
}

func ProvideInstallmentHandler(svc *installment.Service) *InstallmentHandler {
	return &InstallmentHandler{svc: svc}
}

type createInstallmentRequest struct {
	AccountID    string          `json:"account_id"    binding:"required,uuid"`
	CategoryID   string          `json:"category_id"   binding:"required,uuid"`
	Name         string          `json:"name"          binding:"required"`
	TotalAmount  decimal.Decimal `json:"total_amount"  binding:"required"`
	TotalPeriods int             `json:"total_periods" binding:"required,min=1"`
	InterestRate decimal.Decimal `json:"interest_rate"`
	StartDate    string          `json:"start_date"    binding:"required"`
}

type installmentResponse struct {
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

func toInstallmentResponse(p domain.InstallmentPlan) installmentResponse {
	return installmentResponse{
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

func (h *InstallmentHandler) Create(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	var req createInstallmentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	accountID, _ := uuid.Parse(req.AccountID)
	categoryID, _ := uuid.Parse(req.CategoryID)
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date format, use YYYY-MM-DD"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	plan, err := h.svc.Create(ctx, userID, domain.CreateInstallmentParams{
		BookID:       bookID,
		AccountID:    accountID,
		CategoryID:   categoryID,
		Name:         req.Name,
		TotalAmount:  req.TotalAmount,
		TotalPeriods: req.TotalPeriods,
		InterestRate: req.InterestRate,
		StartDate:    startDate,
	})
	if err != nil {
		respondInstallmentError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, toInstallmentResponse(plan))
}

func (h *InstallmentHandler) List(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	plans, err := h.svc.List(ctx, userID, bookID)
	if err != nil {
		respondInstallmentError(ctx, err)
		return
	}
	resp := make([]installmentResponse, len(plans))
	for i, p := range plans {
		resp[i] = toInstallmentResponse(p)
	}
	ctx.JSON(http.StatusOK, resp)
}

func (h *InstallmentHandler) Get(ctx *gin.Context) {
	planID, err := uuid.Parse(ctx.Param("installment_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid installment_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	plan, err := h.svc.Get(ctx, userID, planID)
	if err != nil {
		respondInstallmentError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, toInstallmentResponse(plan))
}

func (h *InstallmentHandler) Pay(ctx *gin.Context) {
	planID, err := uuid.Parse(ctx.Param("installment_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid installment_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	plan, err := h.svc.Pay(ctx, userID, planID)
	if err != nil {
		respondInstallmentError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, toInstallmentResponse(plan))
}

func (h *InstallmentHandler) Cancel(ctx *gin.Context) {
	planID, err := uuid.Parse(ctx.Param("installment_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid installment_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	plan, err := h.svc.Cancel(ctx, userID, planID)
	if err != nil {
		respondInstallmentError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, toInstallmentResponse(plan))
}

func respondInstallmentError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrInstallmentNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrInstallmentForbidden):
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrInstallmentNotActive):
		ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrInstallmentAlreadyPaid):
		ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrBookNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrBookForbidden):
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrAccountNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrInsufficientBalance):
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
