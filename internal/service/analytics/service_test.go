package analytics_test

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
	"github.com/siraphopw/money-tracker/internal/service/analytics"
)

func setup(t *testing.T) (analytics.Service, *mock.MockAnalyticsRepository, *mock.MockSavingGoalRepository, *mock.MockBookRepository) {
	t.Helper()
	ctrl := gomock.NewController(t)
	analyticsRepo := mock.NewMockAnalyticsRepository(ctrl)
	goalRepo := mock.NewMockSavingGoalRepository(ctrl)
	bookRepo := mock.NewMockBookRepository(ctrl)
	svc := analytics.ProvideService(analyticsRepo, bookRepo, goalRepo)
	return svc, analyticsRepo, goalRepo, bookRepo
}

func expectBookOwned(bookRepo *mock.MockBookRepository, bookID, userID uuid.UUID) {
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{ID: bookID, UserID: userID}, nil)
}

func expectBookForbidden(bookRepo *mock.MockBookRepository, bookID uuid.UUID) {
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{ID: bookID, UserID: uuid.New()}, nil)
}

var (
	testFrom = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	testTo   = time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
)

// ── GetCashFlow ───────────────────────────────────────────────────────────────

func TestService_GetCashFlow_Monthly(t *testing.T) {
	svc, aRepo, _, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()

	expectBookOwned(bookRepo, bookID, userID)
	aRepo.EXPECT().GetCashFlowMonthly(gomock.Any(), bookID, testFrom, testTo).
		Return([]domain.CashFlowPeriod{{Period: testFrom, Income: decimal.NewFromInt(1000)}}, nil)

	got, err := svc.GetCashFlow(context.Background(), userID, bookID, "monthly", testFrom, testTo)

	require.NoError(t, err)
	assert.Len(t, got, 1)
}

func TestService_GetCashFlow_Yearly(t *testing.T) {
	svc, aRepo, _, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()

	expectBookOwned(bookRepo, bookID, userID)
	aRepo.EXPECT().GetCashFlowYearly(gomock.Any(), bookID, testFrom, testTo).
		Return([]domain.CashFlowPeriod{{Period: testFrom}}, nil)

	got, err := svc.GetCashFlow(context.Background(), userID, bookID, "yearly", testFrom, testTo)

	require.NoError(t, err)
	assert.Len(t, got, 1)
}

func TestService_GetCashFlow_BookForbidden(t *testing.T) {
	svc, _, _, bookRepo := setup(t)
	bookID := uuid.New()
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.GetCashFlow(context.Background(), uuid.New(), bookID, "monthly", testFrom, testTo)

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

// ── GetSpendingBreakdown ──────────────────────────────────────────────────────

func TestService_GetSpendingBreakdown_Success(t *testing.T) {
	svc, aRepo, _, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	items := []domain.SpendingItem{
		{CategoryID: uuid.New(), CategoryName: "Food", Total: decimal.NewFromInt(2000)},
	}

	expectBookOwned(bookRepo, bookID, userID)
	aRepo.EXPECT().GetSpendingBreakdown(gomock.Any(), bookID, testFrom, testTo).Return(items, nil)

	got, err := svc.GetSpendingBreakdown(context.Background(), userID, bookID, testFrom, testTo)

	require.NoError(t, err)
	assert.Len(t, got, 1)
}

func TestService_GetSpendingBreakdown_BookForbidden(t *testing.T) {
	svc, _, _, bookRepo := setup(t)
	bookID := uuid.New()
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.GetSpendingBreakdown(context.Background(), uuid.New(), bookID, testFrom, testTo)

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

// ── GetNetWorth ───────────────────────────────────────────────────────────────

func TestService_GetNetWorth_Success(t *testing.T) {
	svc, aRepo, _, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	nw := domain.NetWorth{
		Assets:      decimal.NewFromInt(100000),
		Liabilities: decimal.NewFromInt(30000),
		Total:       decimal.NewFromInt(70000),
	}

	expectBookOwned(bookRepo, bookID, userID)
	aRepo.EXPECT().GetNetWorth(gomock.Any(), bookID).Return(nw, nil)

	got, err := svc.GetNetWorth(context.Background(), userID, bookID)

	require.NoError(t, err)
	assert.True(t, got.Total.Equal(decimal.NewFromInt(70000)))
}

// ── GetCreditCardSummary ──────────────────────────────────────────────────────

func TestService_GetCreditCardSummary_Success(t *testing.T) {
	svc, aRepo, _, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	cards := []domain.CreditCardSummary{
		{AccountID: uuid.New(), Name: "Visa", Balance: decimal.NewFromInt(3000), CreditLimit: decimal.NewFromInt(10000)},
	}

	expectBookOwned(bookRepo, bookID, userID)
	aRepo.EXPECT().GetCreditCardSummary(gomock.Any(), bookID).Return(cards, nil)

	got, err := svc.GetCreditCardSummary(context.Background(), userID, bookID)

	require.NoError(t, err)
	assert.Len(t, got, 1)
}

// ── GetSavingGoalVelocity ─────────────────────────────────────────────────────

func TestService_GetSavingGoalVelocity_Empty(t *testing.T) {
	svc, _, goalRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()

	expectBookOwned(bookRepo, bookID, userID)
	goalRepo.EXPECT().ListByBook(gomock.Any(), bookID).Return([]domain.SavingGoal{}, nil)

	got, err := svc.GetSavingGoalVelocity(context.Background(), userID, bookID)

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestService_GetSavingGoalVelocity_WithEstimation(t *testing.T) {
	svc, _, goalRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()

	// Goal created 30 days ago with good progress → should have estimated completion
	goal := domain.SavingGoal{
		ID:            uuid.New(),
		BookID:        bookID,
		Name:          "Car",
		TargetAmount:  decimal.NewFromInt(100000),
		CurrentAmount: decimal.NewFromInt(10000),
		CreatedAt:     time.Now().AddDate(0, 0, -30),
	}

	expectBookOwned(bookRepo, bookID, userID)
	goalRepo.EXPECT().ListByBook(gomock.Any(), bookID).Return([]domain.SavingGoal{goal}, nil)

	got, err := svc.GetSavingGoalVelocity(context.Background(), userID, bookID)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.NotNil(t, got[0].EstimatedCompletion)
}

func TestService_GetSavingGoalVelocity_CompletedGoal(t *testing.T) {
	svc, _, goalRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()

	// Completed goal — no estimation needed
	goal := domain.SavingGoal{
		ID:            uuid.New(),
		BookID:        bookID,
		TargetAmount:  decimal.NewFromInt(5000),
		CurrentAmount: decimal.NewFromInt(5000), // IsCompleted() = true
		CreatedAt:     time.Now().AddDate(0, 0, -60),
	}

	expectBookOwned(bookRepo, bookID, userID)
	goalRepo.EXPECT().ListByBook(gomock.Any(), bookID).Return([]domain.SavingGoal{goal}, nil)

	got, err := svc.GetSavingGoalVelocity(context.Background(), userID, bookID)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Nil(t, got[0].EstimatedCompletion)
}

func TestService_GetSavingGoalVelocity_ZeroAmount(t *testing.T) {
	svc, _, goalRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()

	// No savings yet — cannot estimate
	goal := domain.SavingGoal{
		ID:            uuid.New(),
		BookID:        bookID,
		TargetAmount:  decimal.NewFromInt(10000),
		CurrentAmount: decimal.Zero,
		CreatedAt:     time.Now().AddDate(0, 0, -5),
	}

	expectBookOwned(bookRepo, bookID, userID)
	goalRepo.EXPECT().ListByBook(gomock.Any(), bookID).Return([]domain.SavingGoal{goal}, nil)

	got, err := svc.GetSavingGoalVelocity(context.Background(), userID, bookID)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Nil(t, got[0].EstimatedCompletion)
}

func TestService_GetSavingGoalVelocity_NewGoalLessThanOneDay(t *testing.T) {
	svc, _, goalRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()

	// Created just now — daysElapsed < 1
	goal := domain.SavingGoal{
		ID:            uuid.New(),
		BookID:        bookID,
		TargetAmount:  decimal.NewFromInt(10000),
		CurrentAmount: decimal.NewFromInt(1000),
		CreatedAt:     time.Now(), // today
	}

	expectBookOwned(bookRepo, bookID, userID)
	goalRepo.EXPECT().ListByBook(gomock.Any(), bookID).Return([]domain.SavingGoal{goal}, nil)

	got, err := svc.GetSavingGoalVelocity(context.Background(), userID, bookID)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Nil(t, got[0].EstimatedCompletion)
}

func TestService_GetSavingGoalVelocity_BookForbidden(t *testing.T) {
	svc, _, _, bookRepo := setup(t)
	bookID := uuid.New()
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.GetSavingGoalVelocity(context.Background(), uuid.New(), bookID)

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

// ── GetClaimExposure ──────────────────────────────────────────────────────────

func TestService_GetClaimExposure_Success(t *testing.T) {
	svc, aRepo, _, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	exposure := domain.ClaimExposure{
		Receivables: decimal.NewFromInt(5000),
		Recovered:   decimal.NewFromInt(2000),
		Outstanding: decimal.NewFromInt(3000),
	}

	expectBookOwned(bookRepo, bookID, userID)
	aRepo.EXPECT().GetClaimExposure(gomock.Any(), bookID).Return(exposure, nil)

	got, err := svc.GetClaimExposure(context.Background(), userID, bookID)

	require.NoError(t, err)
	assert.True(t, got.Outstanding.Equal(decimal.NewFromInt(3000)))
}

func TestService_GetClaimExposure_BookForbidden(t *testing.T) {
	svc, _, _, bookRepo := setup(t)
	bookID := uuid.New()
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.GetClaimExposure(context.Background(), uuid.New(), bookID)

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}
