package account

import (
	"context"

	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
)

//go:generate mockgen -source=$GOFILE -destination=mock/service.go -package=mock
type Service interface {
	Create(ctx context.Context, userID uuid.UUID, params domain.CreateAccountParams) (domain.Account, error)
	List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.Account, error)
	Get(ctx context.Context, userID, accountID uuid.UUID) (domain.Account, error)
	Update(ctx context.Context, userID uuid.UUID, params domain.UpdateAccountParams) (domain.Account, error)
	Delete(ctx context.Context, userID, accountID uuid.UUID) error
}

type service struct {
	repo     domain.AccountRepository
	bookRepo domain.BookRepository
}

func ProvideService(repo domain.AccountRepository, bookRepo domain.BookRepository) Service {
	return &service{repo: repo, bookRepo: bookRepo}
}

func (s *service) Create(ctx context.Context, userID uuid.UUID, params domain.CreateAccountParams) (domain.Account, error) {
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.Account{}, err
	}
	return s.repo.Create(ctx, params)
}

func (s *service) List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.Account, error) {
	if err := s.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return nil, err
	}
	return s.repo.ListByBook(ctx, bookID)
}

func (s *service) Get(ctx context.Context, userID, accountID uuid.UUID) (domain.Account, error) {
	account, err := s.repo.GetByID(ctx, accountID)
	if err != nil {
		return domain.Account{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, account.BookID); err != nil {
		return domain.Account{}, errs.ErrAccountForbidden
	}
	return account, nil
}

func (s *service) Update(ctx context.Context, userID uuid.UUID, params domain.UpdateAccountParams) (domain.Account, error) {
	account, err := s.repo.GetByID(ctx, params.ID)
	if err != nil {
		return domain.Account{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, account.BookID); err != nil {
		return domain.Account{}, errs.ErrAccountForbidden
	}
	return s.repo.Update(ctx, params)
}

func (s *service) Delete(ctx context.Context, userID, accountID uuid.UUID) error {
	account, err := s.repo.GetByID(ctx, accountID)
	if err != nil {
		return err
	}
	if err := s.verifyBookOwnership(ctx, userID, account.BookID); err != nil {
		return errs.ErrAccountForbidden
	}
	return s.repo.Delete(ctx, accountID)
}

func (s *service) verifyBookOwnership(ctx context.Context, userID, bookID uuid.UUID) error {
	book, err := s.bookRepo.GetByID(ctx, bookID)
	if err != nil {
		return errs.ErrBookNotFound
	}
	if book.UserID != userID {
		return errs.ErrBookForbidden
	}
	return nil
}
