package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrDuplicateEmail = errors.New("email already registered")
var ErrUserNotFound = errors.New("user not found")
var ErrInvalidCredentials = errors.New("invalid email or password")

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
