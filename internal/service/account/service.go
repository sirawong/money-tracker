package account

import (
	"context"

	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
)

type Service struct {
	repo     domain.AccountRepository
	bookRepo domain.BookRepository
}

func ProvideService(repo domain.AccountRepository, bookRepo domain.BookRepository) *Service {
	return &Service{repo: repo, bookRepo: bookRepo}
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, params domain.CreateAccountParams) (domain.Account, error) {
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.Account{}, err
	}
	return s.repo.Create(ctx, params)
}

func (s *Service) List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.Account, error) {
	if err := s.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return nil, err
	}
	return s.repo.ListByBook(ctx, bookID)
}

func (s *Service) Get(ctx context.Context, userID, accountID uuid.UUID) (domain.Account, error) {
	account, err := s.repo.GetByID(ctx, accountID)
	if err != nil {
		return domain.Account{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, account.BookID); err != nil {
		return domain.Account{}, domain.ErrAccountForbidden
	}
	return account, nil
}

func (s *Service) Update(ctx context.Context, userID uuid.UUID, params domain.UpdateAccountParams) (domain.Account, error) {
	account, err := s.repo.GetByID(ctx, params.ID)
	if err != nil {
		return domain.Account{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, account.BookID); err != nil {
		return domain.Account{}, domain.ErrAccountForbidden
	}
	return s.repo.Update(ctx, params)
}

func (s *Service) Delete(ctx context.Context, userID, accountID uuid.UUID) error {
	account, err := s.repo.GetByID(ctx, accountID)
	if err != nil {
		return err
	}
	if err := s.verifyBookOwnership(ctx, userID, account.BookID); err != nil {
		return domain.ErrAccountForbidden
	}
	return s.repo.Delete(ctx, accountID)
}

func (s *Service) verifyBookOwnership(ctx context.Context, userID, bookID uuid.UUID) error {
	book, err := s.bookRepo.GetByID(ctx, bookID)
	if err != nil {
		return domain.ErrBookNotFound
	}
	if book.UserID != userID {
		return domain.ErrBookForbidden
	}
	return nil
}
