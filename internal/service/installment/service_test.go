package installment_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/domain/mock"
	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/internal/service/installment"
)

func fakePlan(bookID uuid.UUID) domain.InstallmentPlan {
	return domain.InstallmentPlan{
		ID:            uuid.New(),
		BookID:        bookID,
		AccountID:     uuid.New(),
		CategoryID:    uuid.New(),
		Name:          "Car Loan",
		TotalAmount:   decimal.NewFromInt(120000),
		TotalPeriods:  12,
		CurrentPeriod: 3,
		InterestRate:  decimal.NewFromFloat(0.05),
		StartDate:     time.Now().AddDate(0, -3, 0),
		Status:        domain.InstallmentStatusActive,
		CreatedAt:     time.Now().AddDate(0, -3, 0),
	}
}

func setup(t *testing.T) (installment.Service, *mock.MockInstallmentRepository, *mock.MockBookRepository) {
	t.Helper()
	ctrl := gomock.NewController(t)
	installRepo := mock.NewMockInstallmentRepository(ctrl)
	bookRepo := mock.NewMockBookRepository(ctrl)
	svc := installment.ProvideService(installRepo, bookRepo)
	return svc, installRepo, bookRepo
}

func expectBookOwned(bookRepo *mock.MockBookRepository, bookID, userID uuid.UUID) {
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{ID: bookID, UserID: userID}, nil)
}

func expectBookForbidden(bookRepo *mock.MockBookRepository, bookID uuid.UUID) {
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{ID: bookID, UserID: uuid.New()}, nil)
}

// ── Create ────────────────────────────────────────────────────────────────────

func TestService_Create_Success(t *testing.T) {
	svc, installRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	plan := fakePlan(bookID)
	params := domain.CreateInstallmentParams{BookID: bookID, Name: "Car Loan"}

	expectBookOwned(bookRepo, bookID, userID)
	installRepo.EXPECT().Create(gomock.Any(), params).Return(plan, nil)

	got, err := svc.Create(context.Background(), userID, params)

	require.NoError(t, err)
	assert.Equal(t, plan.ID, got.ID)
}

func TestService_Create_BookForbidden(t *testing.T) {
	svc, _, bookRepo := setup(t)
	bookID := uuid.New()
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.Create(context.Background(), uuid.New(), domain.CreateInstallmentParams{BookID: bookID})

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

// ── List ──────────────────────────────────────────────────────────────────────

func TestService_List_Success(t *testing.T) {
	svc, installRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	plan := fakePlan(bookID)

	expectBookOwned(bookRepo, bookID, userID)
	installRepo.EXPECT().ListByBook(gomock.Any(), bookID).Return([]domain.InstallmentPlan{plan}, nil)

	got, err := svc.List(context.Background(), userID, bookID)

	require.NoError(t, err)
	assert.Len(t, got, 1)
}

// ── Get ───────────────────────────────────────────────────────────────────────

func TestService_Get_Success(t *testing.T) {
	svc, installRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	plan := fakePlan(bookID)

	installRepo.EXPECT().GetByID(gomock.Any(), plan.ID).Return(plan, nil)
	expectBookOwned(bookRepo, bookID, userID)

	got, err := svc.Get(context.Background(), userID, plan.ID)

	require.NoError(t, err)
	assert.Equal(t, plan.ID, got.ID)
}

func TestService_Get_NotFound(t *testing.T) {
	svc, installRepo, _ := setup(t)
	installRepo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(domain.InstallmentPlan{}, errs.ErrInstallmentNotFound)

	_, err := svc.Get(context.Background(), uuid.New(), uuid.New())

	assert.ErrorIs(t, err, errs.ErrInstallmentNotFound)
}

func TestService_Get_Forbidden(t *testing.T) {
	svc, installRepo, bookRepo := setup(t)
	bookID := uuid.New()
	plan := fakePlan(bookID)

	installRepo.EXPECT().GetByID(gomock.Any(), plan.ID).Return(plan, nil)
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.Get(context.Background(), uuid.New(), plan.ID)

	assert.ErrorIs(t, err, errs.ErrInstallmentForbidden)
}

// ── Pay ───────────────────────────────────────────────────────────────────────

func TestService_Pay_Success(t *testing.T) {
	svc, installRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	plan := fakePlan(bookID)
	paid := plan
	paid.CurrentPeriod++

	installRepo.EXPECT().GetByID(gomock.Any(), plan.ID).Return(plan, nil)
	expectBookOwned(bookRepo, bookID, userID)
	installRepo.EXPECT().Pay(gomock.Any(), plan).Return(paid, nil)

	got, err := svc.Pay(context.Background(), userID, plan.ID)

	require.NoError(t, err)
	assert.Equal(t, paid.CurrentPeriod, got.CurrentPeriod)
}

func TestService_Pay_NotFound(t *testing.T) {
	svc, installRepo, _ := setup(t)
	installRepo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(domain.InstallmentPlan{}, errs.ErrInstallmentNotFound)

	_, err := svc.Pay(context.Background(), uuid.New(), uuid.New())

	assert.ErrorIs(t, err, errs.ErrInstallmentNotFound)
}

func TestService_Pay_Forbidden(t *testing.T) {
	svc, installRepo, bookRepo := setup(t)
	bookID := uuid.New()
	plan := fakePlan(bookID)

	installRepo.EXPECT().GetByID(gomock.Any(), plan.ID).Return(plan, nil)
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.Pay(context.Background(), uuid.New(), plan.ID)

	assert.ErrorIs(t, err, errs.ErrInstallmentForbidden)
}

func TestService_Pay_NotActive(t *testing.T) {
	svc, installRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	plan := fakePlan(bookID)
	plan.Status = domain.InstallmentStatusCancelled

	installRepo.EXPECT().GetByID(gomock.Any(), plan.ID).Return(plan, nil)
	expectBookOwned(bookRepo, bookID, userID)

	_, err := svc.Pay(context.Background(), userID, plan.ID)

	assert.ErrorIs(t, err, errs.ErrInstallmentNotActive)
}

func TestService_Pay_AlreadyPaid(t *testing.T) {
	svc, installRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	plan := fakePlan(bookID)
	plan.CurrentPeriod = plan.TotalPeriods // all periods paid

	installRepo.EXPECT().GetByID(gomock.Any(), plan.ID).Return(plan, nil)
	expectBookOwned(bookRepo, bookID, userID)

	_, err := svc.Pay(context.Background(), userID, plan.ID)

	assert.ErrorIs(t, err, errs.ErrInstallmentAlreadyPaid)
}

// ── Cancel ────────────────────────────────────────────────────────────────────

func TestService_Cancel_Success(t *testing.T) {
	svc, installRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	plan := fakePlan(bookID)
	cancelled := plan
	cancelled.Status = domain.InstallmentStatusCancelled

	installRepo.EXPECT().GetByID(gomock.Any(), plan.ID).Return(plan, nil)
	expectBookOwned(bookRepo, bookID, userID)
	installRepo.EXPECT().Cancel(gomock.Any(), plan.ID).Return(cancelled, nil)

	got, err := svc.Cancel(context.Background(), userID, plan.ID)

	require.NoError(t, err)
	assert.Equal(t, domain.InstallmentStatusCancelled, got.Status)
}

func TestService_Cancel_Forbidden(t *testing.T) {
	svc, installRepo, bookRepo := setup(t)
	bookID := uuid.New()
	plan := fakePlan(bookID)

	installRepo.EXPECT().GetByID(gomock.Any(), plan.ID).Return(plan, nil)
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.Cancel(context.Background(), uuid.New(), plan.ID)

	assert.ErrorIs(t, err, errs.ErrInstallmentForbidden)
}
