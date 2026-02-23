package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/handler/dto"
	"github.com/siraphopw/money-tracker/internal/handler/middleware"
	"github.com/siraphopw/money-tracker/internal/handler/response"
	"github.com/siraphopw/money-tracker/internal/service/transaction"
	"github.com/siraphopw/money-tracker/pkg/token"
)

type TransactionHandler struct {
	svc transaction.Service
}

func ProvideTransactionHandler(svc transaction.Service) *TransactionHandler {
	return &TransactionHandler{svc: svc}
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
		response.HandleResponse(ctx, nil, err)
		return
	}
	resp := make([]dto.TransactionResponse, len(txs))
	for i, t := range txs {
		resp[i] = dto.ToTransactionResponse(t)
	}
	response.HandleResponse(ctx, resp, nil)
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
		response.HandleResponse(ctx, nil, err)
		return
	}
	response.HandleResponse(ctx, dto.ToTransactionResponse(t), nil)
}

func (h *TransactionHandler) Create(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	var req dto.CreateTransactionRequest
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
		response.HandleCreatedResponse(ctx, nil, err)
		return
	}
	response.HandleCreatedResponse(ctx, dto.ToTransactionResponse(t), nil)
}

func buildCreateParams(bookID uuid.UUID, req dto.CreateTransactionRequest) (domain.CreateTransactionParams, error) {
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
