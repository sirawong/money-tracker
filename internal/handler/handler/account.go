package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/handler/dto"
	"github.com/siraphopw/money-tracker/internal/handler/middleware"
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
		respondAccountError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, dto.ToAccountResponse(a))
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
		respondAccountError(ctx, err)
		return
	}
	resp := make([]dto.AccountResponse, len(accounts))
	for i, a := range accounts {
		resp[i] = dto.ToAccountResponse(a)
	}
	ctx.JSON(http.StatusOK, resp)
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
		respondAccountError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.ToAccountResponse(a))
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
		respondAccountError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.ToAccountResponse(a))
}

func (h *AccountHandler) Delete(ctx *gin.Context) {
	accountID, err := uuid.Parse(ctx.Param("account_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid account_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	if err := h.svc.Delete(ctx, userID, accountID); err != nil {
		respondAccountError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func respondAccountError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrAccountNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrAccountForbidden):
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrBookNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrBookForbidden):
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
