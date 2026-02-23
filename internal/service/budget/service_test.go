package budget_test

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
	"github.com/siraphopw/money-tracker/internal/service/budget"
)

func fakeBudget(bookID uuid.UUID) domain.Budget {
	return domain.Budget{
		ID:        uuid.New(),
		BookID:    bookID,
		Name:      "Monthly Food",
		Amount:    decimal.NewFromInt(5000),
		Period:    domain.BudgetPeriodMonthly,
		StartDate: time.Now(),
		CreatedAt: time.Now(),
	}
}

func setup(t *testing.T) (budget.Service, *mock.MockBudgetRepository, *mock.MockBookRepository) {
	t.Helper()
	ctrl := gomock.NewController(t)
	repo := mock.NewMockBudgetRepository(ctrl)
	bookRepo := mock.NewMockBookRepository(ctrl)
	svc := budget.ProvideService(repo, bookRepo)
	return svc, repo, bookRepo
}

func expectBookOwned(bookRepo *mock.MockBookRepository, bookID, userID uuid.UUID) {
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{ID: bookID, UserID: userID}, nil)
}

func expectBookForbidden(bookRepo *mock.MockBookRepository, bookID uuid.UUID) {
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{ID: bookID, UserID: uuid.New()}, nil)
}

// withConsumption always calls GetConsumption — helper to set that expectation.
func expectConsumption(repo *mock.MockBudgetRepository, b domain.Budget, consumed decimal.Decimal) {
	start, end := b.CurrentPeriodRange()
	repo.EXPECT().GetConsumption(gomock.Any(), b.BookID, b.ID, start, end).Return(consumed, nil)
}

// ── Create ────────────────────────────────────────────────────────────────────

func TestService_Create_Success(t *testing.T) {
	svc, repo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	b := fakeBudget(bookID)
	params := domain.CreateBudgetParams{BookID: bookID, Name: "Monthly Food", Amount: b.Amount, Period: domain.BudgetPeriodMonthly}

	expectBookOwned(bookRepo, bookID, userID)
	repo.EXPECT().Create(gomock.Any(), params).Return(b, nil)
	expectConsumption(repo, b, decimal.Zero)

	got, err := svc.Create(context.Background(), userID, params)

	require.NoError(t, err)
	assert.Equal(t, b.ID, got.Budget.ID)
	assert.True(t, got.Consumed.IsZero())
}

func TestService_Create_BookForbidden(t *testing.T) {
	svc, _, bookRepo := setup(t)
	bookID := uuid.New()
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.Create(context.Background(), uuid.New(), domain.CreateBudgetParams{BookID: bookID})

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

// ── List ──────────────────────────────────────────────────────────────────────

func TestService_List_Success(t *testing.T) {
	svc, repo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	b := fakeBudget(bookID)

	expectBookOwned(bookRepo, bookID, userID)
	repo.EXPECT().ListByBook(gomock.Any(), bookID).Return([]domain.Budget{b}, nil)
	expectConsumption(repo, b, decimal.NewFromInt(1000))

	got, err := svc.List(context.Background(), userID, bookID)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.True(t, got[0].Consumed.Equal(decimal.NewFromInt(1000)))
	assert.True(t, got[0].Remaining.Equal(decimal.NewFromInt(4000)))
	assert.False(t, got[0].OverBudget)
}

func TestService_List_OverBudget(t *testing.T) {
	svc, repo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	b := fakeBudget(bookID) // Amount = 5000

	expectBookOwned(bookRepo, bookID, userID)
	repo.EXPECT().ListByBook(gomock.Any(), bookID).Return([]domain.Budget{b}, nil)
	expectConsumption(repo, b, decimal.NewFromInt(6000)) // consumed > amount

	got, err := svc.List(context.Background(), userID, bookID)

	require.NoError(t, err)
	assert.True(t, got[0].OverBudget)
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
	svc, repo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	b := fakeBudget(bookID)

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)
	expectBookOwned(bookRepo, bookID, userID)
	expectConsumption(repo, b, decimal.Zero)

	got, err := svc.Get(context.Background(), userID, b.ID)

	require.NoError(t, err)
	assert.Equal(t, b.ID, got.Budget.ID)
}

func TestService_Get_NotFound(t *testing.T) {
	svc, repo, _ := setup(t)
	repo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(domain.Budget{}, errs.ErrBudgetNotFound)

	_, err := svc.Get(context.Background(), uuid.New(), uuid.New())

	assert.ErrorIs(t, err, errs.ErrBudgetNotFound)
}

func TestService_Get_Forbidden(t *testing.T) {
	svc, repo, bookRepo := setup(t)
	bookID := uuid.New()
	b := fakeBudget(bookID)

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.Get(context.Background(), uuid.New(), b.ID)

	assert.ErrorIs(t, err, errs.ErrBudgetForbidden)
}

// ── Update ────────────────────────────────────────────────────────────────────

func TestService_Update_Success(t *testing.T) {
	svc, repo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	b := fakeBudget(bookID)
	updated := b
	updated.Name = "Yearly Food"
	params := domain.UpdateBudgetParams{ID: b.ID, Name: "Yearly Food", Amount: b.Amount, Period: domain.BudgetPeriodYearly}

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)
	expectBookOwned(bookRepo, bookID, userID)
	repo.EXPECT().Update(gomock.Any(), params).Return(updated, nil)
	expectConsumption(repo, updated, decimal.Zero)

	got, err := svc.Update(context.Background(), userID, params)

	require.NoError(t, err)
	assert.Equal(t, "Yearly Food", got.Budget.Name)
}

func TestService_Update_Forbidden(t *testing.T) {
	svc, repo, bookRepo := setup(t)
	bookID := uuid.New()
	b := fakeBudget(bookID)

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.Update(context.Background(), uuid.New(), domain.UpdateBudgetParams{ID: b.ID})

	assert.ErrorIs(t, err, errs.ErrBudgetForbidden)
}

// ── Delete ────────────────────────────────────────────────────────────────────

func TestService_Delete_Success(t *testing.T) {
	svc, repo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	b := fakeBudget(bookID)

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)
	expectBookOwned(bookRepo, bookID, userID)
	repo.EXPECT().Delete(gomock.Any(), b.ID).Return(nil)

	require.NoError(t, svc.Delete(context.Background(), userID, b.ID))
}

func TestService_Delete_Forbidden(t *testing.T) {
	svc, repo, bookRepo := setup(t)
	bookID := uuid.New()
	b := fakeBudget(bookID)

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)
	expectBookForbidden(bookRepo, bookID)

	assert.ErrorIs(t, svc.Delete(context.Background(), uuid.New(), b.ID), errs.ErrBudgetForbidden)
}

// ── AddCategory / RemoveCategory ──────────────────────────────────────────────

func TestService_AddCategory_Success(t *testing.T) {
	svc, repo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	b := fakeBudget(bookID)
	catID := uuid.New()

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)
	expectBookOwned(bookRepo, bookID, userID)
	repo.EXPECT().AddCategory(gomock.Any(), b.ID, catID).Return(nil)

	require.NoError(t, svc.AddCategory(context.Background(), userID, b.ID, catID))
}

func TestService_AddCategory_Forbidden(t *testing.T) {
	svc, repo, bookRepo := setup(t)
	bookID := uuid.New()
	b := fakeBudget(bookID)

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)
	expectBookForbidden(bookRepo, bookID)

	assert.ErrorIs(t, svc.AddCategory(context.Background(), uuid.New(), b.ID, uuid.New()), errs.ErrBudgetForbidden)
}

func TestService_RemoveCategory_Success(t *testing.T) {
	svc, repo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	b := fakeBudget(bookID)
	catID := uuid.New()

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)
	expectBookOwned(bookRepo, bookID, userID)
	repo.EXPECT().RemoveCategory(gomock.Any(), b.ID, catID).Return(nil)

	require.NoError(t, svc.RemoveCategory(context.Background(), userID, b.ID, catID))
}

func TestService_RemoveCategory_Forbidden(t *testing.T) {
	svc, repo, bookRepo := setup(t)
	bookID := uuid.New()
	b := fakeBudget(bookID)

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)
	expectBookForbidden(bookRepo, bookID)

	assert.ErrorIs(t, svc.RemoveCategory(context.Background(), uuid.New(), b.ID, uuid.New()), errs.ErrBudgetForbidden)
}
