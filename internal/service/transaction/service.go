package transaction

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
)

//go:generate mockgen -source=$GOFILE -destination=mock/service.go -package=mock
type Service interface {
	List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.Transaction, error)
	Get(ctx context.Context, userID, txID uuid.UUID) (domain.Transaction, error)
	CreateIncome(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error)
	CreateExpense(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error)
	CreateTransfer(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error)
	CreateClaim(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error)
	CreateRefund(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error)
}

type service struct {
	txRepo   domain.TransactionRepository
	bookRepo domain.BookRepository
}

func ProvideService(txRepo domain.TransactionRepository, bookRepo domain.BookRepository) Service {
	return &service{txRepo: txRepo, bookRepo: bookRepo}
}

func (s *service) List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.Transaction, error) {
	if err := s.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return nil, err
	}
	return s.txRepo.ListByBook(ctx, bookID)
}

func (s *service) Get(ctx context.Context, userID, txID uuid.UUID) (domain.Transaction, error) {
	tx, err := s.txRepo.GetByID(ctx, txID)
	if err != nil {
		return domain.Transaction{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, tx.BookID); err != nil {
		return domain.Transaction{}, errs.ErrTransactionForbidden
	}
	return tx, nil
}

func (s *service) CreateIncome(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error) {
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.Transaction{}, err
	}
	params.Type = domain.TransactionTypeIncome
	return s.txRepo.CreateAtomic(ctx, params)
}

func (s *service) CreateExpense(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error) {
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.Transaction{}, err
	}
	params.Type = domain.TransactionTypeExpense
	return s.txRepo.CreateAtomic(ctx, params)
}

func (s *service) CreateTransfer(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error) {
	if params.FromAccountID == nil || params.ToAccountID == nil {
		return domain.Transaction{}, errors.New("transfer requires both from_account_id and to_account_id")
	}
	if *params.FromAccountID == *params.ToAccountID {
		return domain.Transaction{}, errs.ErrSameAccount
	}
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.Transaction{}, err
	}
	params.Type = domain.TransactionTypeTransfer
	return s.txRepo.CreateAtomic(ctx, params)
}

func (s *service) CreateClaim(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error) {
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.Transaction{}, err
	}
	params.Type = domain.TransactionTypeClaim
	return s.txRepo.CreateAtomic(ctx, params)
}

func (s *service) CreateRefund(ctx context.Context, userID uuid.UUID, params domain.CreateTransactionParams) (domain.Transaction, error) {
	if params.ParentTransactionID == nil {
		return domain.Transaction{}, errs.ErrInvalidClaimRef
	}
	parent, err := s.txRepo.GetByID(ctx, *params.ParentTransactionID)
	if err != nil || parent.Type != domain.TransactionTypeClaim {
		return domain.Transaction{}, errs.ErrInvalidClaimRef
	}
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.Transaction{}, err
	}
	params.Type = domain.TransactionTypeRefund
	return s.txRepo.CreateAtomic(ctx, params)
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
