package budget

import (
	"context"

	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
)

//go:generate mockgen -source=$GOFILE -destination=mock/service.go -package=mock
type Service interface {
	Create(ctx context.Context, userID uuid.UUID, params domain.CreateBudgetParams) (domain.BudgetConsumption, error)
	List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.BudgetConsumption, error)
	Get(ctx context.Context, userID, budgetID uuid.UUID) (domain.BudgetConsumption, error)
	Update(ctx context.Context, userID uuid.UUID, params domain.UpdateBudgetParams) (domain.BudgetConsumption, error)
	Delete(ctx context.Context, userID, budgetID uuid.UUID) error
	AddCategory(ctx context.Context, userID, budgetID, categoryID uuid.UUID) error
	RemoveCategory(ctx context.Context, userID, budgetID, categoryID uuid.UUID) error
}

type service struct {
	repo     domain.BudgetRepository
	bookRepo domain.BookRepository
}

func ProvideService(repo domain.BudgetRepository, bookRepo domain.BookRepository) Service {
	return &service{repo: repo, bookRepo: bookRepo}
}

func (s *service) Create(ctx context.Context, userID uuid.UUID, params domain.CreateBudgetParams) (domain.BudgetConsumption, error) {
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.BudgetConsumption{}, err
	}
	b, err := s.repo.Create(ctx, params)
	if err != nil {
		return domain.BudgetConsumption{}, err
	}
	return s.withConsumption(ctx, b)
}

func (s *service) List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.BudgetConsumption, error) {
	if err := s.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return nil, err
	}
	budgets, err := s.repo.ListByBook(ctx, bookID)
	if err != nil {
		return nil, err
	}
	result := make([]domain.BudgetConsumption, len(budgets))
	for i, b := range budgets {
		bc, err := s.withConsumption(ctx, b)
		if err != nil {
			return nil, err
		}
		result[i] = bc
	}
	return result, nil
}

func (s *service) Get(ctx context.Context, userID, budgetID uuid.UUID) (domain.BudgetConsumption, error) {
	b, err := s.repo.GetByID(ctx, budgetID)
	if err != nil {
		return domain.BudgetConsumption{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, b.BookID); err != nil {
		return domain.BudgetConsumption{}, errs.ErrBudgetForbidden
	}
	return s.withConsumption(ctx, b)
}

func (s *service) Update(ctx context.Context, userID uuid.UUID, params domain.UpdateBudgetParams) (domain.BudgetConsumption, error) {
	b, err := s.repo.GetByID(ctx, params.ID)
	if err != nil {
		return domain.BudgetConsumption{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, b.BookID); err != nil {
		return domain.BudgetConsumption{}, errs.ErrBudgetForbidden
	}
	updated, err := s.repo.Update(ctx, params)
	if err != nil {
		return domain.BudgetConsumption{}, err
	}
	return s.withConsumption(ctx, updated)
}

func (s *service) Delete(ctx context.Context, userID, budgetID uuid.UUID) error {
	b, err := s.repo.GetByID(ctx, budgetID)
	if err != nil {
		return err
	}
	if err := s.verifyBookOwnership(ctx, userID, b.BookID); err != nil {
		return errs.ErrBudgetForbidden
	}
	return s.repo.Delete(ctx, budgetID)
}

func (s *service) AddCategory(ctx context.Context, userID, budgetID, categoryID uuid.UUID) error {
	b, err := s.repo.GetByID(ctx, budgetID)
	if err != nil {
		return err
	}
	if err := s.verifyBookOwnership(ctx, userID, b.BookID); err != nil {
		return errs.ErrBudgetForbidden
	}
	return s.repo.AddCategory(ctx, budgetID, categoryID)
}

func (s *service) RemoveCategory(ctx context.Context, userID, budgetID, categoryID uuid.UUID) error {
	b, err := s.repo.GetByID(ctx, budgetID)
	if err != nil {
		return err
	}
	if err := s.verifyBookOwnership(ctx, userID, b.BookID); err != nil {
		return errs.ErrBudgetForbidden
	}
	return s.repo.RemoveCategory(ctx, budgetID, categoryID)
}

func (s *service) withConsumption(ctx context.Context, b domain.Budget) (domain.BudgetConsumption, error) {
	start, end := b.CurrentPeriodRange()
	consumed, err := s.repo.GetConsumption(ctx, b.BookID, b.ID, start, end)
	if err != nil {
		return domain.BudgetConsumption{}, err
	}
	remaining := b.Amount.Sub(consumed)
	return domain.BudgetConsumption{
		Budget:     b,
		Consumed:   consumed,
		Remaining:  remaining,
		OverBudget: consumed.GreaterThan(b.Amount),
	}, nil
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
