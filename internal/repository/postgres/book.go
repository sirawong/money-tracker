package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/internal/repository/db"
)

type bookRepo struct {
	q *db.Queries
}

func ProvideBookRepo(q *db.Queries) domain.BookRepository {
	return &bookRepo{q: q}
}

func (r *bookRepo) Create(ctx context.Context, params domain.CreateBookParams) (domain.Book, error) {
	row, err := r.q.CreateBook(ctx, db.CreateBookParams{
		UserID: pgtype.UUID{Bytes: params.UserID, Valid: true},
		Name:   params.Name,
		Icon:   params.Icon,
		Color:  params.Color,
	})
	if err != nil {
		return domain.Book{}, err
	}
	return toBook(row), nil
}

func (r *bookRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Book, error) {
	row, err := r.q.GetBook(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return domain.Book{}, errs.ErrBookNotFound
	}
	return toBook(row), nil
}

func (r *bookRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Book, error) {
	rows, err := r.q.ListBooksByUser(ctx, pgtype.UUID{Bytes: userID, Valid: true})
	if err != nil {
		return nil, err
	}
	books := make([]domain.Book, len(rows))
	for i, row := range rows {
		books[i] = toBook(row)
	}
	return books, nil
}

func (r *bookRepo) Update(ctx context.Context, params domain.UpdateBookParams) (domain.Book, error) {
	row, err := r.q.UpdateBook(ctx, db.UpdateBookParams{
		ID:    pgtype.UUID{Bytes: params.ID, Valid: true},
		Name:  params.Name,
		Icon:  params.Icon,
		Color: params.Color,
	})
	if err != nil {
		return domain.Book{}, err
	}
	return toBook(row), nil
}

func (r *bookRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteBook(ctx, pgtype.UUID{Bytes: id, Valid: true})
}

func toBook(b db.Book) domain.Book {
	return domain.Book{
		ID:        uuid.UUID(b.ID.Bytes),
		UserID:    uuid.UUID(b.UserID.Bytes),
		Name:      b.Name,
		Icon:      b.Icon,
		Color:     b.Color,
		CreatedAt: b.CreatedAt.Time,
	}
}
