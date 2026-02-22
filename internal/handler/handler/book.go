package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/handler/middleware"
	"github.com/siraphopw/money-tracker/internal/service/book"
	"github.com/siraphopw/money-tracker/pkg/token"
)

type BookHandler struct {
	uc *book.Service
}

func ProvideBookHandler(uc *book.Service) *BookHandler {
	return &BookHandler{uc: uc}
}

type bookRequest struct {
	Name  string  `json:"name"  binding:"required"`
	Icon  *string `json:"icon"`
	Color *string `json:"color" binding:"omitempty,len=7"`
}

type bookResponse struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Icon      *string `json:"icon"`
	Color     *string `json:"color"`
	CreatedAt string  `json:"created_at"`
}

func toBookResponse(b domain.Book) bookResponse {
	return bookResponse{
		ID:        b.ID.String(),
		Name:      b.Name,
		Icon:      b.Icon,
		Color:     b.Color,
		CreatedAt: b.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func (h *BookHandler) Create(ctx *gin.Context) {
	var req bookRequest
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
	ctx.JSON(http.StatusCreated, toBookResponse(b))
}

func (h *BookHandler) List(ctx *gin.Context) {
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	books, err := h.uc.List(ctx, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	resp := make([]bookResponse, len(books))
	for i, b := range books {
		resp[i] = toBookResponse(b)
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
	ctx.JSON(http.StatusOK, toBookResponse(b))
}

func (h *BookHandler) Update(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	var req bookRequest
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
	ctx.JSON(http.StatusOK, toBookResponse(b))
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
