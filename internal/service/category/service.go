package category

import (
	"context"

	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
)

//go:generate mockgen -source=$GOFILE -destination=mock/service.go -package=mock
type Service interface {
	Create(ctx context.Context, userID uuid.UUID, params domain.CreateCategoryParams) (domain.Category, error)
	List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.Category, error)
	Get(ctx context.Context, userID, bookID, categoryID uuid.UUID) (domain.Category, error)
	Update(ctx context.Context, userID, bookID uuid.UUID, params domain.UpdateCategoryParams) (domain.Category, error)
	Delete(ctx context.Context, userID, bookID, categoryID uuid.UUID) error
}

type service struct {
	catRepo  domain.CategoryRepository
	bookRepo domain.BookRepository
}

func ProvideService(catRepo domain.CategoryRepository, bookRepo domain.BookRepository) Service {
	return &service{catRepo: catRepo, bookRepo: bookRepo}
}

func (u *service) verifyBookOwnership(ctx context.Context, userID, bookID uuid.UUID) error {
	book, err := u.bookRepo.GetByID(ctx, bookID)
	if err != nil {
		return err
	}
	if book.UserID != userID {
		return errs.ErrBookForbidden
	}
	return nil
}

func (u *service) Create(ctx context.Context, userID uuid.UUID, params domain.CreateCategoryParams) (domain.Category, error) {
	if err := u.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.Category{}, err
	}
	return u.catRepo.Create(ctx, params)
}

func (u *service) List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.Category, error) {
	if err := u.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return nil, err
	}
	return u.catRepo.ListByBook(ctx, bookID)
}

func (u *service) Get(ctx context.Context, userID, bookID, categoryID uuid.UUID) (domain.Category, error) {
	if err := u.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return domain.Category{}, err
	}
	cat, err := u.catRepo.GetByID(ctx, categoryID)
	if err != nil {
		return domain.Category{}, err
	}
	if cat.BookID != bookID {
		return domain.Category{}, errs.ErrCategoryForbidden
	}
	return cat, nil
}

func (u *service) Update(ctx context.Context, userID, bookID uuid.UUID, params domain.UpdateCategoryParams) (domain.Category, error) {
	if err := u.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return domain.Category{}, err
	}
	cat, err := u.catRepo.GetByID(ctx, params.ID)
	if err != nil {
		return domain.Category{}, err
	}
	if cat.BookID != bookID {
		return domain.Category{}, errs.ErrCategoryForbidden
	}
	return u.catRepo.Update(ctx, params)
}

func (u *service) Delete(ctx context.Context, userID, bookID, categoryID uuid.UUID) error {
	if err := u.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return err
	}
	cat, err := u.catRepo.GetByID(ctx, categoryID)
	if err != nil {
		return err
	}
	if cat.BookID != bookID {
		return errs.ErrCategoryForbidden
	}
	return u.catRepo.Delete(ctx, categoryID)
}
