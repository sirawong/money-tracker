package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID             uuid.UUID
	Email          string
	HashedPassword string
	BaseCurrency   string
	CreatedAt      time.Time
}

type CreateUserParams struct {
	Email          string
	HashedPassword string
	BaseCurrency   string
}

type UserRepository interface {
	Create(ctx context.Context, params CreateUserParams) (User, error)
	GetByEmail(ctx context.Context, email string) (User, error)
	GetByID(ctx context.Context, id uuid.UUID) (User, error)
}
