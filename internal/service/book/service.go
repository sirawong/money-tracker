package book

import (
	"context"

	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
)

type Service struct {
	repo domain.BookRepository
}

func ProvideService(repo domain.BookRepository) *Service {
	return &Service{repo: repo}
}

func (u *Service) Create(ctx context.Context, userID uuid.UUID, params domain.CreateBookParams) (domain.Book, error) {
	params.UserID = userID
	return u.repo.Create(ctx, params)
}

func (u *Service) List(ctx context.Context, userID uuid.UUID) ([]domain.Book, error) {
	return u.repo.ListByUser(ctx, userID)
}

func (u *Service) Get(ctx context.Context, userID, bookID uuid.UUID) (domain.Book, error) {
	book, err := u.repo.GetByID(ctx, bookID)
	if err != nil {
		return domain.Book{}, err
	}
	if book.UserID != userID {
		return domain.Book{}, domain.ErrBookForbidden
	}
	return book, nil
}

func (u *Service) Update(ctx context.Context, userID uuid.UUID, params domain.UpdateBookParams) (domain.Book, error) {
	book, err := u.repo.GetByID(ctx, params.ID)
	if err != nil {
		return domain.Book{}, err
	}
	if book.UserID != userID {
		return domain.Book{}, domain.ErrBookForbidden
	}
	return u.repo.Update(ctx, params)
}

func (u *Service) Delete(ctx context.Context, userID, bookID uuid.UUID) error {
	book, err := u.repo.GetByID(ctx, bookID)
	if err != nil {
		return err
	}
	if book.UserID != userID {
		return domain.ErrBookForbidden
	}
	return u.repo.Delete(ctx, bookID)
}
