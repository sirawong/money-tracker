package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrBookNotFound = errors.New("book not found")
var ErrBookForbidden = errors.New("access to book forbidden")

type Book struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Name      string
	Icon      *string
	Color     *string
	CreatedAt time.Time
}

type CreateBookParams struct {
	UserID uuid.UUID
	Name   string
	Icon   *string
	Color  *string
}

type UpdateBookParams struct {
	ID    uuid.UUID
	Name  string
	Icon  *string
	Color *string
}

type BookRepository interface {
	Create(ctx context.Context, params CreateBookParams) (Book, error)
	GetByID(ctx context.Context, id uuid.UUID) (Book, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]Book, error)
	Update(ctx context.Context, params UpdateBookParams) (Book, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
