package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/handler/middleware"
	"github.com/siraphopw/money-tracker/internal/service/category"
	"github.com/siraphopw/money-tracker/pkg/token"
)

type CategoryHandler struct {
	uc *category.Service
}

func ProvideCategoryHandler(uc *category.Service) *CategoryHandler {
	return &CategoryHandler{uc: uc}
}

type createCategoryRequest struct {
	ParentID *string `json:"parent_id"`
	Name     string  `json:"name"  binding:"required"`
	Type     *string `json:"type"  binding:"omitempty,oneof=income expense"`
	Icon     *string `json:"icon"`
	Color    *string `json:"color" binding:"omitempty,len=7"`
}

type updateCategoryRequest struct {
	Name  string  `json:"name"  binding:"required"`
	Icon  *string `json:"icon"`
	Color *string `json:"color" binding:"omitempty,len=7"`
}

type categoryResponse struct {
	ID        string  `json:"id"`
	BookID    string  `json:"book_id"`
	ParentID  *string `json:"parent_id"`
	Name      string  `json:"name"`
	Type      *string `json:"type"`
	Icon      *string `json:"icon"`
	Color     *string `json:"color"`
	IsDefault bool    `json:"is_default"`
	CreatedAt string  `json:"created_at"`
}

func toCategoryResponse(c domain.Category) categoryResponse {
	var parentID *string
	if c.ParentID != nil {
		s := c.ParentID.String()
		parentID = &s
	}
	return categoryResponse{
		ID:        c.ID.String(),
		BookID:    c.BookID.String(),
		ParentID:  parentID,
		Name:      c.Name,
		Type:      c.Type,
		Icon:      c.Icon,
		Color:     c.Color,
		IsDefault: c.IsDefault,
		CreatedAt: c.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func (h *CategoryHandler) Create(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	var req createCategoryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var parentID *uuid.UUID
	if req.ParentID != nil {
		id, err := uuid.Parse(*req.ParentID)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid parent_id"})
			return
		}
		parentID = &id
	}

	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	cat, err := h.uc.Create(ctx, userID, domain.CreateCategoryParams{
		BookID:   bookID,
		ParentID: parentID,
		Name:     req.Name,
		Type:     req.Type,
		Icon:     req.Icon,
		Color:    req.Color,
	})
	if err != nil {
		respondCategoryError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, toCategoryResponse(cat))
}

func (h *CategoryHandler) List(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	cats, err := h.uc.List(ctx, userID, bookID)
	if err != nil {
		respondCategoryError(ctx, err)
		return
	}
	resp := make([]categoryResponse, len(cats))
	for i, c := range cats {
		resp[i] = toCategoryResponse(c)
	}
	ctx.JSON(http.StatusOK, resp)
}

func (h *CategoryHandler) Get(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	categoryID, err := uuid.Parse(ctx.Param("category_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid category_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	cat, err := h.uc.Get(ctx, userID, bookID, categoryID)
	if err != nil {
		respondCategoryError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, toCategoryResponse(cat))
}

func (h *CategoryHandler) Update(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	categoryID, err := uuid.Parse(ctx.Param("category_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid category_id"})
		return
	}
	var req updateCategoryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	cat, err := h.uc.Update(ctx, userID, bookID, domain.UpdateCategoryParams{
		ID:    categoryID,
		Name:  req.Name,
		Icon:  req.Icon,
		Color: req.Color,
	})
	if err != nil {
		respondCategoryError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, toCategoryResponse(cat))
}

func (h *CategoryHandler) Delete(ctx *gin.Context) {
	bookID, err := uuid.Parse(ctx.Param("book_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid book_id"})
		return
	}
	categoryID, err := uuid.Parse(ctx.Param("category_id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid category_id"})
		return
	}
	userID := ctx.MustGet(middleware.AuthPayloadKey).(*token.Payload).UserID
	if err := h.uc.Delete(ctx, userID, bookID, categoryID); err != nil {
		respondCategoryError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func respondCategoryError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrBookNotFound), errors.Is(err, domain.ErrCategoryNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrBookForbidden), errors.Is(err, domain.ErrCategoryForbidden):
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
