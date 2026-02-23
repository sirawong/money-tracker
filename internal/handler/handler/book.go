package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/handler/dto"
	"github.com/siraphopw/money-tracker/internal/handler/middleware"
	"github.com/siraphopw/money-tracker/internal/handler/response"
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
		response.HandleCreatedResponse(ctx, nil, err)
		return
	}
	response.HandleCreatedResponse(ctx, dto.ToBookResponse(b), nil)
}

func (h *BookHandler) List(ctx *gin.Context) {
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	books, err := h.uc.List(ctx, userID)
	if err != nil {
		response.HandleResponse(ctx, nil, err)
		return
	}
	resp := make([]dto.BookResponse, len(books))
	for i, b := range books {
		resp[i] = dto.ToBookResponse(b)
	}
	response.HandleResponse(ctx, resp, nil)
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
		response.HandleResponse(ctx, nil, err)
		return
	}
	response.HandleResponse(ctx, dto.ToBookResponse(b), nil)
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
		response.HandleResponse(ctx, nil, err)
		return
	}
	response.HandleResponse(ctx, dto.ToBookResponse(b), nil)
}

func (h *BookHandler) Delete(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	if err := h.uc.Delete(ctx, userID, bookID); err != nil {
		response.HandleResponse(ctx, nil, err)
		return
	}
	response.HandleResponse(ctx, nil, nil)
}
