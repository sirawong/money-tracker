package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/internal/repository/db"
)

type categoryRepo struct {
	q *db.Queries
}

func ProvideCategoryRepo(q *db.Queries) domain.CategoryRepository {
	return &categoryRepo{q: q}
}

func (r *categoryRepo) Create(ctx context.Context, params domain.CreateCategoryParams) (domain.Category, error) {
	parentID := pgtype.UUID{} // Valid=false → NULL
	if params.ParentID != nil {
		parentID = pgtype.UUID{Bytes: *params.ParentID, Valid: true}
	}
	row, err := r.q.CreateCategory(ctx, db.CreateCategoryParams{
		BookID:   pgtype.UUID{Bytes: params.BookID, Valid: true},
		ParentID: parentID,
		Name:     params.Name,
		Type:     params.Type,
		Icon:     params.Icon,
		Color:    params.Color,
	})
	if err != nil {
		return domain.Category{}, err
	}
	return toCategory(row), nil
}

func (r *categoryRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Category, error) {
	row, err := r.q.GetCategory(ctx, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return domain.Category{}, errs.ErrCategoryNotFound
	}
	return toCategory(row), nil
}

func (r *categoryRepo) ListByBook(ctx context.Context, bookID uuid.UUID) ([]domain.Category, error) {
	rows, err := r.q.ListCategoriesByBook(ctx, pgtype.UUID{Bytes: bookID, Valid: true})
	if err != nil {
		return nil, err
	}
	cats := make([]domain.Category, len(rows))
	for i, row := range rows {
		cats[i] = toCategory(row)
	}
	return cats, nil
}

func (r *categoryRepo) Update(ctx context.Context, params domain.UpdateCategoryParams) (domain.Category, error) {
	row, err := r.q.UpdateCategory(ctx, db.UpdateCategoryParams{
		ID:    pgtype.UUID{Bytes: params.ID, Valid: true},
		Name:  params.Name,
		Icon:  params.Icon,
		Color: params.Color,
	})
	if err != nil {
		return domain.Category{}, err
	}
	return toCategory(row), nil
}

func (r *categoryRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteCategory(ctx, pgtype.UUID{Bytes: id, Valid: true})
}

func toCategory(c db.Category) domain.Category {
	var parentID *uuid.UUID
	if c.ParentID.Valid {
		id := uuid.UUID(c.ParentID.Bytes)
		parentID = &id
	}
	isDefault := false
	if c.IsDefault != nil {
		isDefault = *c.IsDefault
	}
	return domain.Category{
		ID:        uuid.UUID(c.ID.Bytes),
		BookID:    uuid.UUID(c.BookID.Bytes),
		ParentID:  parentID,
		Name:      c.Name,
		Type:      c.Type,
		Icon:      c.Icon,
		Color:     c.Color,
		IsDefault: isDefault,
		CreatedAt: c.CreatedAt.Time,
	}
}
