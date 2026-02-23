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
	savinggoal "github.com/siraphopw/money-tracker/internal/service/saving_goal"
	"github.com/siraphopw/money-tracker/pkg/token"
)

type SavingGoalHandler struct {
	svc savinggoal.Service
}

func ProvideSavingGoalHandler(svc savinggoal.Service) *SavingGoalHandler {
	return &SavingGoalHandler{svc: svc}
}

func (h *SavingGoalHandler) Create(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	var req dto.CreateSavingGoalRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	deadline, err := parseOptionalDate(req.Deadline)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid deadline format, use YYYY-MM-DD"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	goal, err := h.svc.Create(ctx, userID, domain.CreateSavingGoalParams{
		BookID:        bookID,
		Name:          req.Name,
		TargetAmount:  req.TargetAmount,
		CurrentAmount: req.CurrentAmount,
		Deadline:      deadline,
	})
	if err != nil {
		respondSavingGoalError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, dto.ToSavingGoalResponse(goal))
}

func (h *SavingGoalHandler) List(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	goals, err := h.svc.List(ctx, userID, bookID)
	if err != nil {
		respondSavingGoalError(ctx, err)
		return
	}
	resp := make([]dto.SavingGoalResponse, len(goals))
	for i, g := range goals {
		resp[i] = dto.ToSavingGoalResponse(g)
	}
	ctx.JSON(http.StatusOK, resp)
}

func (h *SavingGoalHandler) Get(ctx *gin.Context) {
	goalID, err := uuid.Parse(ctx.Param("goal_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid goal_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	goal, err := h.svc.Get(ctx, userID, goalID)
	if err != nil {
		respondSavingGoalError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.ToSavingGoalResponse(goal))
}

func (h *SavingGoalHandler) Update(ctx *gin.Context) {
	goalID, err := uuid.Parse(ctx.Param("goal_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid goal_id"})
		return
	}
	var req dto.UpdateSavingGoalRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	deadline, err := parseOptionalDate(req.Deadline)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid deadline format, use YYYY-MM-DD"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	goal, err := h.svc.Update(ctx, userID, domain.UpdateSavingGoalParams{
		ID:           goalID,
		Name:         req.Name,
		TargetAmount: req.TargetAmount,
		Deadline:     deadline,
	})
	if err != nil {
		respondSavingGoalError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.ToSavingGoalResponse(goal))
}

func (h *SavingGoalHandler) Delete(ctx *gin.Context) {
	goalID, err := uuid.Parse(ctx.Param("goal_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid goal_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	if err := h.svc.Delete(ctx, userID, goalID); err != nil {
		respondSavingGoalError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func (h *SavingGoalHandler) Deposit(ctx *gin.Context) {
	goalID, err := uuid.Parse(ctx.Param("goal_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid goal_id"})
		return
	}
	var req dto.AdjustAmountRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	goal, err := h.svc.Deposit(ctx, userID, goalID, req.Amount)
	if err != nil {
		respondSavingGoalError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.ToSavingGoalResponse(goal))
}

func (h *SavingGoalHandler) Withdraw(ctx *gin.Context) {
	goalID, err := uuid.Parse(ctx.Param("goal_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid goal_id"})
		return
	}
	var req dto.AdjustAmountRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	goal, err := h.svc.Withdraw(ctx, userID, goalID, req.Amount)
	if err != nil {
		respondSavingGoalError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.ToSavingGoalResponse(goal))
}

func parseOptionalDate(s *string) (*time.Time, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", *s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func respondSavingGoalError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrSavingGoalNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrSavingGoalForbidden):
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrWithdrawExceedsBalance):
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrBookNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrBookForbidden):
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
