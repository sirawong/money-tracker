package dto

import "github.com/siraphopw/money-tracker/internal/domain"

type BookRequest struct {
	Name  string  `json:"name"  binding:"required"`
	Icon  *string `json:"icon"`
	Color *string `json:"color" binding:"omitempty,len=7"`
}

type BookResponse struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Icon      *string `json:"icon"`
	Color     *string `json:"color"`
	CreatedAt string  `json:"created_at"`
}

func ToBookResponse(b domain.Book) BookResponse {
	return BookResponse{
		ID:        b.ID.String(),
		Name:      b.Name,
		Icon:      b.Icon,
		Color:     b.Color,
		CreatedAt: b.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
