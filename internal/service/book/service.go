package book

import (
	"context"

	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
)

//go:generate mockgen -source=$GOFILE -destination=mock/service.go -package=mock
type Service interface {
	Create(ctx context.Context, userID uuid.UUID, params domain.CreateBookParams) (domain.Book, error)
	List(ctx context.Context, userID uuid.UUID) ([]domain.Book, error)
	Get(ctx context.Context, userID, bookID uuid.UUID) (domain.Book, error)
	Update(ctx context.Context, userID uuid.UUID, params domain.UpdateBookParams) (domain.Book, error)
	Delete(ctx context.Context, userID, bookID uuid.UUID) error
}

type service struct {
	repo domain.BookRepository
}

func ProvideService(repo domain.BookRepository) Service {
	return &service{repo: repo}
}

func (u *service) Create(ctx context.Context, userID uuid.UUID, params domain.CreateBookParams) (domain.Book, error) {
	params.UserID = userID
	return u.repo.Create(ctx, params)
}

func (u *service) List(ctx context.Context, userID uuid.UUID) ([]domain.Book, error) {
	return u.repo.ListByUser(ctx, userID)
}

func (u *service) Get(ctx context.Context, userID, bookID uuid.UUID) (domain.Book, error) {
	book, err := u.repo.GetByID(ctx, bookID)
	if err != nil {
		return domain.Book{}, err
	}
	if book.UserID != userID {
		return domain.Book{}, errs.ErrBookForbidden
	}
	return book, nil
}

func (u *service) Update(ctx context.Context, userID uuid.UUID, params domain.UpdateBookParams) (domain.Book, error) {
	book, err := u.repo.GetByID(ctx, params.ID)
	if err != nil {
		return domain.Book{}, err
	}
	if book.UserID != userID {
		return domain.Book{}, errs.ErrBookForbidden
	}
	return u.repo.Update(ctx, params)
}

func (u *service) Delete(ctx context.Context, userID, bookID uuid.UUID) error {
	book, err := u.repo.GetByID(ctx, bookID)
	if err != nil {
		return err
	}
	if book.UserID != userID {
		return errs.ErrBookForbidden
	}
	return u.repo.Delete(ctx, bookID)
}
