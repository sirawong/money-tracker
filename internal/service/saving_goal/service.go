package saving_goal

import (
	"context"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/siraphopw/money-tracker/internal/domain"
)

type Service interface {
	Create(ctx context.Context, userID uuid.UUID, params domain.CreateSavingGoalParams) (domain.SavingGoal, error)
	List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.SavingGoal, error)
	Get(ctx context.Context, userID, goalID uuid.UUID) (domain.SavingGoal, error)
	Update(ctx context.Context, userID uuid.UUID, params domain.UpdateSavingGoalParams) (domain.SavingGoal, error)
	Delete(ctx context.Context, userID, goalID uuid.UUID) error
	Deposit(ctx context.Context, userID, goalID uuid.UUID, amount decimal.Decimal) (domain.SavingGoal, error)
	Withdraw(ctx context.Context, userID, goalID uuid.UUID, amount decimal.Decimal) (domain.SavingGoal, error)
}

type service struct {
	repo     domain.SavingGoalRepository
	bookRepo domain.BookRepository
}

func ProvideService(repo domain.SavingGoalRepository, bookRepo domain.BookRepository) Service {
	return &service{repo: repo, bookRepo: bookRepo}
}

func (s *service) Create(ctx context.Context, userID uuid.UUID, params domain.CreateSavingGoalParams) (domain.SavingGoal, error) {
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.SavingGoal{}, err
	}
	return s.repo.Create(ctx, params)
}

func (s *service) List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.SavingGoal, error) {
	if err := s.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return nil, err
	}
	return s.repo.ListByBook(ctx, bookID)
}

func (s *service) Get(ctx context.Context, userID, goalID uuid.UUID) (domain.SavingGoal, error) {
	goal, err := s.repo.GetByID(ctx, goalID)
	if err != nil {
		return domain.SavingGoal{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, goal.BookID); err != nil {
		return domain.SavingGoal{}, domain.ErrSavingGoalForbidden
	}
	return goal, nil
}

func (s *service) Update(ctx context.Context, userID uuid.UUID, params domain.UpdateSavingGoalParams) (domain.SavingGoal, error) {
	goal, err := s.repo.GetByID(ctx, params.ID)
	if err != nil {
		return domain.SavingGoal{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, goal.BookID); err != nil {
		return domain.SavingGoal{}, domain.ErrSavingGoalForbidden
	}
	return s.repo.Update(ctx, params)
}

func (s *service) Delete(ctx context.Context, userID, goalID uuid.UUID) error {
	goal, err := s.repo.GetByID(ctx, goalID)
	if err != nil {
		return err
	}
	if err := s.verifyBookOwnership(ctx, userID, goal.BookID); err != nil {
		return domain.ErrSavingGoalForbidden
	}
	return s.repo.Delete(ctx, goalID)
}

func (s *service) Deposit(ctx context.Context, userID, goalID uuid.UUID, amount decimal.Decimal) (domain.SavingGoal, error) {
	goal, err := s.repo.GetByID(ctx, goalID)
	if err != nil {
		return domain.SavingGoal{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, goal.BookID); err != nil {
		return domain.SavingGoal{}, domain.ErrSavingGoalForbidden
	}
	return s.repo.Adjust(ctx, goalID, amount)
}

func (s *service) Withdraw(ctx context.Context, userID, goalID uuid.UUID, amount decimal.Decimal) (domain.SavingGoal, error) {
	goal, err := s.repo.GetByID(ctx, goalID)
	if err != nil {
		return domain.SavingGoal{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, goal.BookID); err != nil {
		return domain.SavingGoal{}, domain.ErrSavingGoalForbidden
	}
	if goal.CurrentAmount.LessThan(amount) {
		return domain.SavingGoal{}, domain.ErrWithdrawExceedsBalance
	}
	return s.repo.Adjust(ctx, goalID, amount.Neg())
}

func (s *service) verifyBookOwnership(ctx context.Context, userID, bookID uuid.UUID) error {
	book, err := s.bookRepo.GetByID(ctx, bookID)
	if err != nil {
		return domain.ErrBookNotFound
	}
	if book.UserID != userID {
		return domain.ErrBookForbidden
	}
	return nil
}
