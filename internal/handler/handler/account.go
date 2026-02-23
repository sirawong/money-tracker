package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/handler/dto"
	"github.com/siraphopw/money-tracker/internal/handler/middleware"
	"github.com/siraphopw/money-tracker/internal/handler/response"
	"github.com/siraphopw/money-tracker/internal/service/account"
	"github.com/siraphopw/money-tracker/pkg/token"
)

type AccountHandler struct {
	svc account.Service
}

func ProvideAccountHandler(svc account.Service) *AccountHandler {
	return &AccountHandler{svc: svc}
}

func (h *AccountHandler) Create(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	var req dto.CreateAccountRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	currency := req.Currency
	if currency == "" {
		currency = "THB"
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	a, err := h.svc.Create(ctx, userID, domain.CreateAccountParams{
		BookID:             bookID,
		Name:               req.Name,
		Type:               req.Type,
		Balance:            req.Balance,
		Currency:           currency,
		CreditLimit:        req.CreditLimit,
		BillingDate:        req.BillingDate,
		DueDate:            req.DueDate,
		IncludeBillingDate: req.IncludeBillingDate,
	})
	if err != nil {
		response.HandleCreatedResponse(ctx, nil, err)
		return
	}
	response.HandleCreatedResponse(ctx, dto.ToAccountResponse(a), nil)
}

func (h *AccountHandler) List(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	accounts, err := h.svc.List(ctx, userID, bookID)
	if err != nil {
		response.HandleResponse(ctx, nil, err)
		return
	}
	resp := make([]dto.AccountResponse, len(accounts))
	for i, a := range accounts {
		resp[i] = dto.ToAccountResponse(a)
	}
	response.HandleResponse(ctx, resp, nil)
}

func (h *AccountHandler) Get(ctx *gin.Context) {
	accountID, err := uuid.Parse(ctx.Param("account_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid account_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	a, err := h.svc.Get(ctx, userID, accountID)
	if err != nil {
		response.HandleResponse(ctx, nil, err)
		return
	}
	response.HandleResponse(ctx, dto.ToAccountResponse(a), nil)
}

func (h *AccountHandler) Update(ctx *gin.Context) {
	accountID, err := uuid.Parse(ctx.Param("account_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid account_id"})
		return
	}
	var req dto.UpdateAccountRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	currency := req.Currency
	if currency == "" {
		currency = "THB"
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	a, err := h.svc.Update(ctx, userID, domain.UpdateAccountParams{
		ID:                 accountID,
		Name:               req.Name,
		Type:               req.Type,
		Currency:           currency,
		CreditLimit:        req.CreditLimit,
		BillingDate:        req.BillingDate,
		DueDate:            req.DueDate,
		IncludeBillingDate: req.IncludeBillingDate,
	})
	if err != nil {
		response.HandleResponse(ctx, nil, err)
		return
	}
	response.HandleResponse(ctx, dto.ToAccountResponse(a), nil)
}

func (h *AccountHandler) Delete(ctx *gin.Context) {
	accountID, err := uuid.Parse(ctx.Param("account_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid account_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	if err := h.svc.Delete(ctx, userID, accountID); err != nil {
		response.HandleResponse(ctx, nil, err)
		return
	}
	response.HandleResponse(ctx, nil, nil)
}
