package saving_goal_test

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
	savinggoal "github.com/siraphopw/money-tracker/internal/service/saving_goal"
)

func fakeGoal(bookID uuid.UUID) domain.SavingGoal {
	return domain.SavingGoal{
		ID:            uuid.New(),
		BookID:        bookID,
		Name:          "Vacation",
		TargetAmount:  decimal.NewFromInt(10000),
		CurrentAmount: decimal.NewFromInt(3000),
		CreatedAt:     time.Now(),
	}
}

func setup(t *testing.T) (savinggoal.Service, *mock.MockSavingGoalRepository, *mock.MockBookRepository) {
	t.Helper()
	ctrl := gomock.NewController(t)
	goalRepo := mock.NewMockSavingGoalRepository(ctrl)
	bookRepo := mock.NewMockBookRepository(ctrl)
	svc := savinggoal.ProvideService(goalRepo, bookRepo)
	return svc, goalRepo, bookRepo
}

func expectBookOwned(bookRepo *mock.MockBookRepository, bookID, userID uuid.UUID) {
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{ID: bookID, UserID: userID}, nil)
}

func expectBookForbidden(bookRepo *mock.MockBookRepository, bookID uuid.UUID) {
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{ID: bookID, UserID: uuid.New()}, nil)
}

// ── Create ────────────────────────────────────────────────────────────────────

func TestService_Create_Success(t *testing.T) {
	svc, goalRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	goal := fakeGoal(bookID)
	params := domain.CreateSavingGoalParams{BookID: bookID, Name: "Vacation", TargetAmount: goal.TargetAmount}

	expectBookOwned(bookRepo, bookID, userID)
	goalRepo.EXPECT().Create(gomock.Any(), params).Return(goal, nil)

	got, err := svc.Create(context.Background(), userID, params)

	require.NoError(t, err)
	assert.Equal(t, goal.ID, got.ID)
}

func TestService_Create_BookForbidden(t *testing.T) {
	svc, _, bookRepo := setup(t)
	bookID := uuid.New()
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.Create(context.Background(), uuid.New(), domain.CreateSavingGoalParams{BookID: bookID})

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

// ── List ──────────────────────────────────────────────────────────────────────

func TestService_List_Success(t *testing.T) {
	svc, goalRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()

	expectBookOwned(bookRepo, bookID, userID)
	goalRepo.EXPECT().ListByBook(gomock.Any(), bookID).Return([]domain.SavingGoal{fakeGoal(bookID)}, nil)

	got, err := svc.List(context.Background(), userID, bookID)

	require.NoError(t, err)
	assert.Len(t, got, 1)
}

func TestService_List_BookForbidden(t *testing.T) {
	svc, _, bookRepo := setup(t)
	bookID := uuid.New()
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.List(context.Background(), uuid.New(), bookID)

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

// ── Get ───────────────────────────────────────────────────────────────────────

func TestService_Get_Success(t *testing.T) {
	svc, goalRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	goal := fakeGoal(bookID)

	goalRepo.EXPECT().GetByID(gomock.Any(), goal.ID).Return(goal, nil)
	expectBookOwned(bookRepo, bookID, userID)

	got, err := svc.Get(context.Background(), userID, goal.ID)

	require.NoError(t, err)
	assert.Equal(t, goal.ID, got.ID)
}

func TestService_Get_NotFound(t *testing.T) {
	svc, goalRepo, _ := setup(t)
	goalRepo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(domain.SavingGoal{}, errs.ErrSavingGoalNotFound)

	_, err := svc.Get(context.Background(), uuid.New(), uuid.New())

	assert.ErrorIs(t, err, errs.ErrSavingGoalNotFound)
}

func TestService_Get_Forbidden(t *testing.T) {
	svc, goalRepo, bookRepo := setup(t)
	bookID := uuid.New()
	goal := fakeGoal(bookID)

	goalRepo.EXPECT().GetByID(gomock.Any(), goal.ID).Return(goal, nil)
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.Get(context.Background(), uuid.New(), goal.ID)

	assert.ErrorIs(t, err, errs.ErrSavingGoalForbidden)
}

// ── Update ────────────────────────────────────────────────────────────────────

func TestService_Update_Success(t *testing.T) {
	svc, goalRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	goal := fakeGoal(bookID)
	updated := goal
	updated.Name = "Car Fund"
	params := domain.UpdateSavingGoalParams{ID: goal.ID, Name: "Car Fund", TargetAmount: goal.TargetAmount}

	goalRepo.EXPECT().GetByID(gomock.Any(), goal.ID).Return(goal, nil)
	expectBookOwned(bookRepo, bookID, userID)
	goalRepo.EXPECT().Update(gomock.Any(), params).Return(updated, nil)

	got, err := svc.Update(context.Background(), userID, params)

	require.NoError(t, err)
	assert.Equal(t, "Car Fund", got.Name)
}

func TestService_Update_Forbidden(t *testing.T) {
	svc, goalRepo, bookRepo := setup(t)
	bookID := uuid.New()
	goal := fakeGoal(bookID)

	goalRepo.EXPECT().GetByID(gomock.Any(), goal.ID).Return(goal, nil)
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.Update(context.Background(), uuid.New(), domain.UpdateSavingGoalParams{ID: goal.ID})

	assert.ErrorIs(t, err, errs.ErrSavingGoalForbidden)
}

// ── Delete ────────────────────────────────────────────────────────────────────

func TestService_Delete_Success(t *testing.T) {
	svc, goalRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	goal := fakeGoal(bookID)

	goalRepo.EXPECT().GetByID(gomock.Any(), goal.ID).Return(goal, nil)
	expectBookOwned(bookRepo, bookID, userID)
	goalRepo.EXPECT().Delete(gomock.Any(), goal.ID).Return(nil)

	require.NoError(t, svc.Delete(context.Background(), userID, goal.ID))
}

func TestService_Delete_Forbidden(t *testing.T) {
	svc, goalRepo, bookRepo := setup(t)
	bookID := uuid.New()
	goal := fakeGoal(bookID)

	goalRepo.EXPECT().GetByID(gomock.Any(), goal.ID).Return(goal, nil)
	expectBookForbidden(bookRepo, bookID)

	assert.ErrorIs(t, svc.Delete(context.Background(), uuid.New(), goal.ID), errs.ErrSavingGoalForbidden)
}

// ── Deposit ───────────────────────────────────────────────────────────────────

func TestService_Deposit_Success(t *testing.T) {
	svc, goalRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	goal := fakeGoal(bookID)
	amount := decimal.NewFromInt(500)
	deposited := goal
	deposited.CurrentAmount = goal.CurrentAmount.Add(amount)

	goalRepo.EXPECT().GetByID(gomock.Any(), goal.ID).Return(goal, nil)
	expectBookOwned(bookRepo, bookID, userID)
	goalRepo.EXPECT().Adjust(gomock.Any(), goal.ID, amount).Return(deposited, nil)

	got, err := svc.Deposit(context.Background(), userID, goal.ID, amount)

	require.NoError(t, err)
	assert.True(t, got.CurrentAmount.Equal(deposited.CurrentAmount))
}

func TestService_Deposit_Forbidden(t *testing.T) {
	svc, goalRepo, bookRepo := setup(t)
	bookID := uuid.New()
	goal := fakeGoal(bookID)

	goalRepo.EXPECT().GetByID(gomock.Any(), goal.ID).Return(goal, nil)
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.Deposit(context.Background(), uuid.New(), goal.ID, decimal.NewFromInt(100))

	assert.ErrorIs(t, err, errs.ErrSavingGoalForbidden)
}

// ── Withdraw ──────────────────────────────────────────────────────────────────

func TestService_Withdraw_Success(t *testing.T) {
	svc, goalRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	goal := fakeGoal(bookID) // CurrentAmount = 3000
	amount := decimal.NewFromInt(1000)
	withdrawn := goal
	withdrawn.CurrentAmount = goal.CurrentAmount.Sub(amount)

	goalRepo.EXPECT().GetByID(gomock.Any(), goal.ID).Return(goal, nil)
	expectBookOwned(bookRepo, bookID, userID)
	goalRepo.EXPECT().Adjust(gomock.Any(), goal.ID, amount.Neg()).Return(withdrawn, nil)

	got, err := svc.Withdraw(context.Background(), userID, goal.ID, amount)

	require.NoError(t, err)
	assert.True(t, got.CurrentAmount.Equal(withdrawn.CurrentAmount))
}

func TestService_Withdraw_ExceedsBalance(t *testing.T) {
	svc, goalRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	goal := fakeGoal(bookID) // CurrentAmount = 3000

	goalRepo.EXPECT().GetByID(gomock.Any(), goal.ID).Return(goal, nil)
	expectBookOwned(bookRepo, bookID, userID)

	_, err := svc.Withdraw(context.Background(), userID, goal.ID, decimal.NewFromInt(5000))

	assert.ErrorIs(t, err, errs.ErrWithdrawExceedsBalance)
}

func TestService_Withdraw_Forbidden(t *testing.T) {
	svc, goalRepo, bookRepo := setup(t)
	bookID := uuid.New()
	goal := fakeGoal(bookID)

	goalRepo.EXPECT().GetByID(gomock.Any(), goal.ID).Return(goal, nil)
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.Withdraw(context.Background(), uuid.New(), goal.ID, decimal.NewFromInt(100))

	assert.ErrorIs(t, err, errs.ErrSavingGoalForbidden)
}
