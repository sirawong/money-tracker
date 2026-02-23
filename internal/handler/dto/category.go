package dto

import "github.com/siraphopw/money-tracker/internal/domain"

type CreateCategoryRequest struct {
	ParentID *string `json:"parent_id"`
	Name     string  `json:"name"  binding:"required"`
	Type     *string `json:"type"  binding:"omitempty,oneof=income expense"`
	Icon     *string `json:"icon"`
	Color    *string `json:"color" binding:"omitempty,len=7"`
}

type UpdateCategoryRequest struct {
	Name  string  `json:"name"  binding:"required"`
	Icon  *string `json:"icon"`
	Color *string `json:"color" binding:"omitempty,len=7"`
}

type CategoryResponse struct {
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

func ToCategoryResponse(c domain.Category) CategoryResponse {
	var parentID *string
	if c.ParentID != nil {
		s := c.ParentID.String()
		parentID = &s
	}
	return CategoryResponse{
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
