package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Category struct {
	ID        uuid.UUID
	BookID    uuid.UUID
	ParentID  *uuid.UUID // nil for root categories
	Name      string
	Type      *string
	Icon      *string
	Color     *string
	IsDefault bool
	CreatedAt time.Time
}

type CreateCategoryParams struct {
	BookID   uuid.UUID
	ParentID *uuid.UUID
	Name     string
	Type     *string
	Icon     *string
	Color    *string
}

type UpdateCategoryParams struct {
	ID    uuid.UUID
	Name  string
	Icon  *string
	Color *string
}

//go:generate mockgen -source=$GOFILE -destination=mock/category_repo.go -package=mock
type CategoryRepository interface {
	Create(ctx context.Context, params CreateCategoryParams) (Category, error)
	GetByID(ctx context.Context, id uuid.UUID) (Category, error)
	ListByBook(ctx context.Context, bookID uuid.UUID) ([]Category, error)
	Update(ctx context.Context, params UpdateCategoryParams) (Category, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
