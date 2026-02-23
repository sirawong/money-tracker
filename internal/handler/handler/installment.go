package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/handler/dto"
	"github.com/siraphopw/money-tracker/internal/handler/middleware"
	"github.com/siraphopw/money-tracker/internal/handler/response"
	"github.com/siraphopw/money-tracker/internal/service/installment"
	"github.com/siraphopw/money-tracker/pkg/token"
)

type InstallmentHandler struct {
	svc installment.Service
}

func ProvideInstallmentHandler(svc installment.Service) *InstallmentHandler {
	return &InstallmentHandler{svc: svc}
}

func (h *InstallmentHandler) Create(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	var req dto.CreateInstallmentRequest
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
		response.HandleCreatedResponse(ctx, nil, err)
		return
	}
	response.HandleCreatedResponse(ctx, dto.ToInstallmentResponse(plan), nil)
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
		response.HandleResponse(ctx, nil, err)
		return
	}
	resp := make([]dto.InstallmentResponse, len(plans))
	for i, p := range plans {
		resp[i] = dto.ToInstallmentResponse(p)
	}
	response.HandleResponse(ctx, resp, nil)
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
		response.HandleResponse(ctx, nil, err)
		return
	}
	response.HandleResponse(ctx, dto.ToInstallmentResponse(plan), nil)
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
		response.HandleResponse(ctx, nil, err)
		return
	}
	response.HandleResponse(ctx, dto.ToInstallmentResponse(plan), nil)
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
		response.HandleResponse(ctx, nil, err)
		return
	}
	response.HandleResponse(ctx, dto.ToInstallmentResponse(plan), nil)
}
