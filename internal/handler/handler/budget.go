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
	"github.com/siraphopw/money-tracker/internal/service/budget"
	"github.com/siraphopw/money-tracker/pkg/token"
)

type BudgetHandler struct {
	svc budget.Service
}

func ProvideBudgetHandler(svc budget.Service) *BudgetHandler {
	return &BudgetHandler{svc: svc}
}

func (h *BudgetHandler) Create(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	var req dto.CreateBudgetRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date format, use YYYY-MM-DD"})
		return
	}
	catIDs, err := parseUUIDs(req.CategoryIDs)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid category_id: " + err.Error()})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	bc, err := h.svc.Create(ctx, userID, domain.CreateBudgetParams{
		BookID:      bookID,
		Name:        req.Name,
		Amount:      req.Amount,
		Period:      domain.BudgetPeriod(req.Period),
		StartDate:   startDate,
		CategoryIDs: catIDs,
	})
	if err != nil {
		respondBudgetError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, dto.ToBudgetResponse(bc))
}

func (h *BudgetHandler) List(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	bcs, err := h.svc.List(ctx, userID, bookID)
	if err != nil {
		respondBudgetError(ctx, err)
		return
	}
	resp := make([]dto.BudgetResponse, len(bcs))
	for i, bc := range bcs {
		resp[i] = dto.ToBudgetResponse(bc)
	}
	ctx.JSON(http.StatusOK, resp)
}

func (h *BudgetHandler) Get(ctx *gin.Context) {
	budgetID, err := uuid.Parse(ctx.Param("budget_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid budget_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	bc, err := h.svc.Get(ctx, userID, budgetID)
	if err != nil {
		respondBudgetError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.ToBudgetResponse(bc))
}

func (h *BudgetHandler) Update(ctx *gin.Context) {
	budgetID, err := uuid.Parse(ctx.Param("budget_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid budget_id"})
		return
	}
	var req dto.UpdateBudgetRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date format, use YYYY-MM-DD"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	bc, err := h.svc.Update(ctx, userID, domain.UpdateBudgetParams{
		ID:        budgetID,
		Name:      req.Name,
		Amount:    req.Amount,
		Period:    domain.BudgetPeriod(req.Period),
		StartDate: startDate,
	})
	if err != nil {
		respondBudgetError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.ToBudgetResponse(bc))
}

func (h *BudgetHandler) Delete(ctx *gin.Context) {
	budgetID, err := uuid.Parse(ctx.Param("budget_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid budget_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	if err := h.svc.Delete(ctx, userID, budgetID); err != nil {
		respondBudgetError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func (h *BudgetHandler) AddCategory(ctx *gin.Context) {
	budgetID, err := uuid.Parse(ctx.Param("budget_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid budget_id"})
		return
	}
	var req dto.AddCategoryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	catID, _ := uuid.Parse(req.CategoryID)
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	if err := h.svc.AddCategory(ctx, userID, budgetID, catID); err != nil {
		respondBudgetError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func (h *BudgetHandler) RemoveCategory(ctx *gin.Context) {
	budgetID, err := uuid.Parse(ctx.Param("budget_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid budget_id"})
		return
	}
	catID, err := uuid.Parse(ctx.Param("category_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid category_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	if err := h.svc.RemoveCategory(ctx, userID, budgetID, catID); err != nil {
		respondBudgetError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func parseUUIDs(ss []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, len(ss))
	for i, s := range ss {
		id, err := uuid.Parse(s)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}
	return ids, nil
}

func respondBudgetError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrBudgetNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrBudgetForbidden):
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrBookNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrBookForbidden):
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
