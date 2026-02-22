package category

import (
	"context"

	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
)

type Service struct {
	catRepo  domain.CategoryRepository
	bookRepo domain.BookRepository
}

func ProvideService(catRepo domain.CategoryRepository, bookRepo domain.BookRepository) *Service {
	return &Service{catRepo: catRepo, bookRepo: bookRepo}
}

func (u *Service) verifyBookOwnership(ctx context.Context, userID, bookID uuid.UUID) error {
	book, err := u.bookRepo.GetByID(ctx, bookID)
	if err != nil {
		return err
	}
	if book.UserID != userID {
		return domain.ErrBookForbidden
	}
	return nil
}

func (u *Service) Create(ctx context.Context, userID uuid.UUID, params domain.CreateCategoryParams) (domain.Category, error) {
	if err := u.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.Category{}, err
	}
	return u.catRepo.Create(ctx, params)
}

func (u *Service) List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.Category, error) {
	if err := u.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return nil, err
	}
	return u.catRepo.ListByBook(ctx, bookID)
}

func (u *Service) Get(ctx context.Context, userID, bookID, categoryID uuid.UUID) (domain.Category, error) {
	if err := u.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return domain.Category{}, err
	}
	cat, err := u.catRepo.GetByID(ctx, categoryID)
	if err != nil {
		return domain.Category{}, err
	}
	if cat.BookID != bookID {
		return domain.Category{}, domain.ErrCategoryForbidden
	}
	return cat, nil
}

func (u *Service) Update(ctx context.Context, userID, bookID uuid.UUID, params domain.UpdateCategoryParams) (domain.Category, error) {
	if err := u.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return domain.Category{}, err
	}
	cat, err := u.catRepo.GetByID(ctx, params.ID)
	if err != nil {
		return domain.Category{}, err
	}
	if cat.BookID != bookID {
		return domain.Category{}, domain.ErrCategoryForbidden
	}
	return u.catRepo.Update(ctx, params)
}

func (u *Service) Delete(ctx context.Context, userID, bookID, categoryID uuid.UUID) error {
	if err := u.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return err
	}
	cat, err := u.catRepo.GetByID(ctx, categoryID)
	if err != nil {
		return err
	}
	if cat.BookID != bookID {
		return domain.ErrCategoryForbidden
	}
	return u.catRepo.Delete(ctx, categoryID)
}
