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
	"github.com/siraphopw/money-tracker/internal/service/transaction"
	"github.com/siraphopw/money-tracker/pkg/token"
)

type TransactionHandler struct {
	svc *transaction.Service
}

func ProvideTransactionHandler(svc *transaction.Service) *TransactionHandler {
	return &TransactionHandler{svc: svc}
}

type createTransactionRequest struct {
	FromAccountID       *string         `json:"from_account_id"`
	ToAccountID         *string         `json:"to_account_id"`
	CategoryID          *string         `json:"category_id"`
	Amount              decimal.Decimal `json:"amount"           binding:"required"`
	Type                string          `json:"type"             binding:"required,oneof=income expense transfer claim refund"`
	Note                *string         `json:"note"`
	Tags                []string        `json:"tags"`
	TransactionDate     *string         `json:"transaction_date"`
	ParentTransactionID *string         `json:"parent_transaction_id"`
}

type transactionResponse struct {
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

func toTransactionResponse(t domain.Transaction) transactionResponse {
	resp := transactionResponse{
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

func (h *TransactionHandler) List(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	txs, err := h.svc.List(ctx, userID, bookID)
	if err != nil {
		respondTxError(ctx, err)
		return
	}
	resp := make([]transactionResponse, len(txs))
	for i, t := range txs {
		resp[i] = toTransactionResponse(t)
	}
	ctx.JSON(http.StatusOK, resp)
}

func (h *TransactionHandler) Get(ctx *gin.Context) {
	txID, err := uuid.Parse(ctx.Param("transaction_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid transaction_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	t, err := h.svc.Get(ctx, userID, txID)
	if err != nil {
		respondTxError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, toTransactionResponse(t))
}

func (h *TransactionHandler) Create(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	var req createTransactionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	params, err := buildCreateParams(bookID, req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	var t domain.Transaction
	switch domain.TransactionType(req.Type) {
	case domain.TransactionTypeIncome:
		t, err = h.svc.CreateIncome(ctx, userID, params)
	case domain.TransactionTypeExpense:
		t, err = h.svc.CreateExpense(ctx, userID, params)
	case domain.TransactionTypeTransfer:
		t, err = h.svc.CreateTransfer(ctx, userID, params)
	case domain.TransactionTypeClaim:
		t, err = h.svc.CreateClaim(ctx, userID, params)
	case domain.TransactionTypeRefund:
		t, err = h.svc.CreateRefund(ctx, userID, params)
	}
	if err != nil {
		respondTxError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, toTransactionResponse(t))
}

func buildCreateParams(bookID uuid.UUID, req createTransactionRequest) (domain.CreateTransactionParams, error) {
	params := domain.CreateTransactionParams{
		BookID: bookID,
		Amount: req.Amount,
		Note:   req.Note,
		Tags:   req.Tags,
	}

	if req.FromAccountID != nil {
		id, err := uuid.Parse(*req.FromAccountID)
		if err != nil {
			return params, errors.New("invalid from_account_id")
		}
		params.FromAccountID = &id
	}
	if req.ToAccountID != nil {
		id, err := uuid.Parse(*req.ToAccountID)
		if err != nil {
			return params, errors.New("invalid to_account_id")
		}
		params.ToAccountID = &id
	}
	if req.CategoryID != nil {
		id, err := uuid.Parse(*req.CategoryID)
		if err != nil {
			return params, errors.New("invalid category_id")
		}
		params.CategoryID = &id
	}
	if req.ParentTransactionID != nil {
		id, err := uuid.Parse(*req.ParentTransactionID)
		if err != nil {
			return params, errors.New("invalid parent_transaction_id")
		}
		params.ParentTransactionID = &id
	}
	if req.TransactionDate != nil {
		t, err := time.Parse("2006-01-02", *req.TransactionDate)
		if err != nil {
			return params, errors.New("invalid transaction_date format, use YYYY-MM-DD")
		}
		params.TransactionDate = t
	}
	return params, nil
}

func respondTxError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrTransactionNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrTransactionForbidden):
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrBookNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrBookForbidden):
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrAccountNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrInsufficientBalance):
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrSameAccount):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrInvalidClaimRef):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
