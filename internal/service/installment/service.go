package installment

import (
	"context"

	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
)

//go:generate mockgen -source=$GOFILE -destination=mock/service.go -package=mock
type Service interface {
	Create(ctx context.Context, userID uuid.UUID, params domain.CreateInstallmentParams) (domain.InstallmentPlan, error)
	List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.InstallmentPlan, error)
	Get(ctx context.Context, userID, planID uuid.UUID) (domain.InstallmentPlan, error)
	Pay(ctx context.Context, userID, planID uuid.UUID) (domain.InstallmentPlan, error)
	Cancel(ctx context.Context, userID, planID uuid.UUID) (domain.InstallmentPlan, error)
}

type service struct {
	installRepo domain.InstallmentRepository
	bookRepo    domain.BookRepository
}

func ProvideService(installRepo domain.InstallmentRepository, bookRepo domain.BookRepository) Service {
	return &service{installRepo: installRepo, bookRepo: bookRepo}
}

func (s *service) Create(ctx context.Context, userID uuid.UUID, params domain.CreateInstallmentParams) (domain.InstallmentPlan, error) {
	if err := s.verifyBookOwnership(ctx, userID, params.BookID); err != nil {
		return domain.InstallmentPlan{}, err
	}
	return s.installRepo.Create(ctx, params)
}

func (s *service) List(ctx context.Context, userID, bookID uuid.UUID) ([]domain.InstallmentPlan, error) {
	if err := s.verifyBookOwnership(ctx, userID, bookID); err != nil {
		return nil, err
	}
	return s.installRepo.ListByBook(ctx, bookID)
}

func (s *service) Get(ctx context.Context, userID, planID uuid.UUID) (domain.InstallmentPlan, error) {
	plan, err := s.installRepo.GetByID(ctx, planID)
	if err != nil {
		return domain.InstallmentPlan{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, plan.BookID); err != nil {
		return domain.InstallmentPlan{}, errs.ErrInstallmentForbidden
	}
	return plan, nil
}

func (s *service) Pay(ctx context.Context, userID, planID uuid.UUID) (domain.InstallmentPlan, error) {
	plan, err := s.installRepo.GetByID(ctx, planID)
	if err != nil {
		return domain.InstallmentPlan{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, plan.BookID); err != nil {
		return domain.InstallmentPlan{}, errs.ErrInstallmentForbidden
	}
	if plan.Status != domain.InstallmentStatusActive {
		return domain.InstallmentPlan{}, errs.ErrInstallmentNotActive
	}
	if plan.CurrentPeriod >= plan.TotalPeriods {
		return domain.InstallmentPlan{}, errs.ErrInstallmentAlreadyPaid
	}
	return s.installRepo.Pay(ctx, plan)
}

func (s *service) Cancel(ctx context.Context, userID, planID uuid.UUID) (domain.InstallmentPlan, error) {
	plan, err := s.installRepo.GetByID(ctx, planID)
	if err != nil {
		return domain.InstallmentPlan{}, err
	}
	if err := s.verifyBookOwnership(ctx, userID, plan.BookID); err != nil {
		return domain.InstallmentPlan{}, errs.ErrInstallmentForbidden
	}
	return s.installRepo.Cancel(ctx, planID)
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
