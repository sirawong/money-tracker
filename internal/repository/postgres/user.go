package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/internal/repository/db"

	"github.com/google/uuid"
)

const uniqueViolation = "23505"

type userRepo struct {
	q *db.Queries
}

func ProvideUserRepo(q *db.Queries) domain.UserRepository {
	return &userRepo{q: q}
}

func (r *userRepo) Create(ctx context.Context, params domain.CreateUserParams) (domain.User, error) {
	baseCurrency := params.BaseCurrency
	row, err := r.q.CreateUser(ctx, db.CreateUserParams{
		Email:          params.Email,
		HashedPassword: params.HashedPassword,
		BaseCurrency:   &baseCurrency,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return domain.User{}, errs.ErrDuplicateEmail
		}
		return domain.User{}, err
	}
	return toUser(row), nil
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		return domain.User{}, errs.ErrUserNotFound
	}
	return toUser(row), nil
}

func (r *userRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	row, err := r.q.GetUserByID(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return domain.User{}, errs.ErrUserNotFound
	}
	return toUser(row), nil
}

func toUser(u db.User) domain.User {
	baseCurrency := "THB"
	if u.BaseCurrency != nil {
		baseCurrency = *u.BaseCurrency
	}
	return domain.User{
		ID:             uuid.UUID(u.ID.Bytes),
		Email:          u.Email,
		HashedPassword: u.HashedPassword,
		BaseCurrency:   baseCurrency,
		CreatedAt:      u.CreatedAt.Time,
	}
}
