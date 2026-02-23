package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/handler/dto"
	"github.com/siraphopw/money-tracker/internal/handler/middleware"
	"github.com/siraphopw/money-tracker/internal/service/book"
	"github.com/siraphopw/money-tracker/pkg/token"
)

type BookHandler struct {
	uc book.Service
}

func ProvideBookHandler(uc book.Service) *BookHandler {
	return &BookHandler{uc: uc}
}

func (h *BookHandler) Create(ctx *gin.Context) {
	var req dto.BookRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	b, err := h.uc.Create(ctx, userID, domain.CreateBookParams{
		Name:  req.Name,
		Icon:  req.Icon,
		Color: req.Color,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusCreated, dto.ToBookResponse(b))
}

func (h *BookHandler) List(ctx *gin.Context) {
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	books, err := h.uc.List(ctx, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	resp := make([]dto.BookResponse, len(books))
	for i, b := range books {
		resp[i] = dto.ToBookResponse(b)
	}
	ctx.JSON(http.StatusOK, resp)
}

func (h *BookHandler) Get(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	b, err := h.uc.Get(ctx, userID, bookID)
	if err != nil {
		respondBookError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.ToBookResponse(b))
}

func (h *BookHandler) Update(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	var req dto.BookRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	b, err := h.uc.Update(ctx, userID, domain.UpdateBookParams{
		ID:    bookID,
		Name:  req.Name,
		Icon:  req.Icon,
		Color: req.Color,
	})
	if err != nil {
		respondBookError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.ToBookResponse(b))
}

func (h *BookHandler) Delete(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	if err := h.uc.Delete(ctx, userID, bookID); err != nil {
		respondBookError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func respondBookError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrBookNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrBookForbidden):
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
