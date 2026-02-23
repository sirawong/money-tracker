package analytics

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
)

//go:generate mockgen -source=$GOFILE -destination=mock/service.go -package=mock
type Service interface {
	GetCashFlow(ctx context.Context, userID, bookID uuid.UUID, period string, from, to time.Time) ([]domain.CashFlowPeriod, error)
	GetSpendingBreakdown(ctx context.Context, userID, bookID uuid.UUID, from, to time.Time) ([]domain.SpendingItem, error)
	GetNetWorth(ctx context.Context, userID, bookID uuid.UUID) (domain.NetWorth, error)
	GetCreditCardSummary(ctx context.Context, userID, bookID uuid.UUID) ([]domain.CreditCardSummary, error)
	GetSavingGoalVelocity(ctx context.Context, userID, bookID uuid.UUID) ([]domain.SavingGoalVelocity, error)
	GetClaimExposure(ctx context.Context, userID, bookID uuid.UUID) (domain.ClaimExposure, error)
}

type service struct {
	repo     domain.AnalyticsRepository
	bookRepo domain.BookRepository
	goalRepo domain.SavingGoalRepository
}

func ProvideService(repo domain.AnalyticsRepository, bookRepo domain.BookRepository, goalRepo domain.SavingGoalRepository) Service {
	return &service{repo: repo, bookRepo: bookRepo, goalRepo: goalRepo}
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

func (s *service) GetCashFlow(ctx context.Context, userID, bookID uuid.UUID, period string, from, to time.Time) ([]domain.CashFlowPeriod, error) {
	if err := s.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return nil, err
	}
	if period == "yearly" {
		return s.repo.GetCashFlowYearly(ctx, bookID, from, to)
	}
	return s.repo.GetCashFlowMonthly(ctx, bookID, from, to)
}

func (s *service) GetSpendingBreakdown(ctx context.Context, userID, bookID uuid.UUID, from, to time.Time) ([]domain.SpendingItem, error) {
	if err := s.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return nil, err
	}
	return s.repo.GetSpendingBreakdown(ctx, bookID, from, to)
}

func (s *service) GetNetWorth(ctx context.Context, userID, bookID uuid.UUID) (domain.NetWorth, error) {
	if err := s.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return domain.NetWorth{}, err
	}
	return s.repo.GetNetWorth(ctx, bookID)
}

func (s *service) GetCreditCardSummary(ctx context.Context, userID, bookID uuid.UUID) ([]domain.CreditCardSummary, error) {
	if err := s.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return nil, err
	}
	return s.repo.GetCreditCardSummary(ctx, bookID)
}

func (s *service) GetSavingGoalVelocity(ctx context.Context, userID, bookID uuid.UUID) ([]domain.SavingGoalVelocity, error) {
	if err := s.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return nil, err
	}
	goals, err := s.goalRepo.ListByBook(ctx, bookID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	result := make([]domain.SavingGoalVelocity, len(goals))
	for i, g := range goals {
		v := domain.SavingGoalVelocity{SavingGoal: g}
		if !g.IsCompleted() && g.CurrentAmount.IsPositive() {
			daysElapsed := now.Sub(g.CreatedAt).Hours() / 24
			if daysElapsed >= 1 {
				dailyRate := g.CurrentAmount.Div(decimal.NewFromFloat(daysElapsed))
				if dailyRate.IsPositive() {
					remaining := g.TargetAmount.Sub(g.CurrentAmount)
					daysToComplete := int(remaining.Div(dailyRate).IntPart())
					completion := now.AddDate(0, 0, daysToComplete)
					v.EstimatedCompletion = &completion
				}
			}
		}
		result[i] = v
	}
	return result, nil
}

func (s *service) GetClaimExposure(ctx context.Context, userID, bookID uuid.UUID) (domain.ClaimExposure, error) {
	if err := s.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return domain.ClaimExposure{}, err
	}
	return s.repo.GetClaimExposure(ctx, bookID)
}
