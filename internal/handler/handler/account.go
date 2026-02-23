package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/handler/middleware"
	"github.com/siraphopw/money-tracker/internal/service/account"
	"github.com/siraphopw/money-tracker/pkg/token"
)

type AccountHandler struct {
	svc *account.Service
}

func ProvideAccountHandler(svc *account.Service) *AccountHandler {
	return &AccountHandler{svc: svc}
}

type createAccountRequest struct {
	Name               string             `json:"name"         binding:"required"`
	Type               domain.AccountType `json:"type"       binding:"required,oneof=cash bank credit_card liability"`
	Balance            decimal.Decimal    `json:"balance"`
	Currency           string             `json:"currency"     binding:"omitempty,len=3"`
	CreditLimit        *decimal.Decimal   `json:"credit_limit"`
	BillingDate        *int32             `json:"billing_date" binding:"omitempty,min=1,max=31"`
	DueDate            *int32             `json:"due_date"     binding:"omitempty,min=1,max=31"`
	IncludeBillingDate bool               `json:"include_billing_date"`
}

type updateAccountRequest struct {
	Name               string             `json:"name"         binding:"required"`
	Type               domain.AccountType `json:"type"       binding:"required,oneof=cash bank credit_card liability"`
	Currency           string             `json:"currency"     binding:"omitempty,len=3"`
	CreditLimit        *decimal.Decimal   `json:"credit_limit"`
	BillingDate        *int32             `json:"billing_date" binding:"omitempty,min=1,max=31"`
	DueDate            *int32             `json:"due_date"     binding:"omitempty,min=1,max=31"`
	IncludeBillingDate bool               `json:"include_billing_date"`
}

type accountResponse struct {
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

func toAccountResponse(a domain.Account) accountResponse {
	resp := accountResponse{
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

func (h *AccountHandler) Create(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	var req createAccountRequest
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
	ctx.JSON(http.StatusCreated, toAccountResponse(a))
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
	resp := make([]accountResponse, len(accounts))
	for i, a := range accounts {
		resp[i] = toAccountResponse(a)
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
	ctx.JSON(http.StatusOK, toAccountResponse(a))
}

func (h *AccountHandler) Update(ctx *gin.Context) {
	accountID, err := uuid.Parse(ctx.Param("account_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid account_id"})
		return
	}
	var req updateAccountRequest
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
	ctx.JSON(http.StatusOK, toAccountResponse(a))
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
