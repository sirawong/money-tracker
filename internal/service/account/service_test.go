package account_test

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
	"github.com/siraphopw/money-tracker/internal/service/account"
)

func fakeAccount(bookID uuid.UUID) domain.Account {
	return domain.Account{
		ID:        uuid.New(),
		BookID:    bookID,
		Name:      "Cash",
		Type:      domain.AccountTypeCash,
		Balance:   decimal.NewFromInt(1000),
		Currency:  "THB",
		CreatedAt: time.Now(),
	}
}

func fakeBook(userID uuid.UUID, bookID uuid.UUID) domain.Book {
	return domain.Book{ID: bookID, UserID: userID}
}

func setup(t *testing.T) (account.Service, *mock.MockAccountRepository, *mock.MockBookRepository) {
	t.Helper()
	ctrl := gomock.NewController(t)
	accRepo := mock.NewMockAccountRepository(ctrl)
	bookRepo := mock.NewMockBookRepository(ctrl)
	svc := account.ProvideService(accRepo, bookRepo)
	return svc, accRepo, bookRepo
}

func expectBookOwned(bookRepo *mock.MockBookRepository, bookID, userID uuid.UUID) {
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(fakeBook(userID, bookID), nil)
}

// ── Create ────────────────────────────────────────────────────────────────────

func TestService_Create_Success(t *testing.T) {
	svc, accRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	acc := fakeAccount(bookID)

	expectBookOwned(bookRepo, bookID, userID)
	accRepo.EXPECT().Create(gomock.Any(), domain.CreateAccountParams{
		BookID: bookID, Name: "Cash", Type: domain.AccountTypeCash,
	}).Return(acc, nil)

	got, err := svc.Create(context.Background(), userID, domain.CreateAccountParams{
		BookID: bookID, Name: "Cash", Type: domain.AccountTypeCash,
	})

	require.NoError(t, err)
	assert.Equal(t, acc.ID, got.ID)
}

func TestService_Create_BookNotFound(t *testing.T) {
	svc, _, bookRepo := setup(t)
	bookID := uuid.New()
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{}, errs.ErrBookNotFound)

	_, err := svc.Create(context.Background(), uuid.New(), domain.CreateAccountParams{BookID: bookID})

	assert.ErrorIs(t, err, errs.ErrBookNotFound)
}

func TestService_Create_BookForbidden(t *testing.T) {
	svc, _, bookRepo := setup(t)
	bookID := uuid.New()
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(fakeBook(uuid.New(), bookID), nil)

	_, err := svc.Create(context.Background(), uuid.New(), domain.CreateAccountParams{BookID: bookID})

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

// ── List ──────────────────────────────────────────────────────────────────────

func TestService_List_Success(t *testing.T) {
	svc, accRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	accs := []domain.Account{fakeAccount(bookID)}

	expectBookOwned(bookRepo, bookID, userID)
	accRepo.EXPECT().ListByBook(gomock.Any(), bookID).Return(accs, nil)

	got, err := svc.List(context.Background(), userID, bookID)

	require.NoError(t, err)
	assert.Len(t, got, 1)
}

func TestService_List_BookForbidden(t *testing.T) {
	svc, _, bookRepo := setup(t)
	bookID := uuid.New()
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(fakeBook(uuid.New(), bookID), nil)

	_, err := svc.List(context.Background(), uuid.New(), bookID)

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

// ── Get ───────────────────────────────────────────────────────────────────────

func TestService_Get_Success(t *testing.T) {
	svc, accRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	acc := fakeAccount(bookID)

	accRepo.EXPECT().GetByID(gomock.Any(), acc.ID).Return(acc, nil)
	expectBookOwned(bookRepo, bookID, userID)

	got, err := svc.Get(context.Background(), userID, acc.ID)

	require.NoError(t, err)
	assert.Equal(t, acc.ID, got.ID)
}

func TestService_Get_NotFound(t *testing.T) {
	svc, accRepo, _ := setup(t)
	accRepo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(domain.Account{}, errs.ErrAccountNotFound)

	_, err := svc.Get(context.Background(), uuid.New(), uuid.New())

	assert.ErrorIs(t, err, errs.ErrAccountNotFound)
}

func TestService_Get_Forbidden(t *testing.T) {
	svc, accRepo, bookRepo := setup(t)
	bookID := uuid.New()
	acc := fakeAccount(bookID)

	accRepo.EXPECT().GetByID(gomock.Any(), acc.ID).Return(acc, nil)
	// book is owned by a different user
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(fakeBook(uuid.New(), bookID), nil)

	_, err := svc.Get(context.Background(), uuid.New(), acc.ID)

	assert.ErrorIs(t, err, errs.ErrAccountForbidden)
}

// ── Update ────────────────────────────────────────────────────────────────────

func TestService_Update_Success(t *testing.T) {
	svc, accRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	acc := fakeAccount(bookID)
	updated := acc
	updated.Name = "Savings"

	params := domain.UpdateAccountParams{ID: acc.ID, Name: "Savings", Type: domain.AccountTypeBank}

	accRepo.EXPECT().GetByID(gomock.Any(), acc.ID).Return(acc, nil)
	expectBookOwned(bookRepo, bookID, userID)
	accRepo.EXPECT().Update(gomock.Any(), params).Return(updated, nil)

	got, err := svc.Update(context.Background(), userID, params)

	require.NoError(t, err)
	assert.Equal(t, "Savings", got.Name)
}

func TestService_Update_NotFound(t *testing.T) {
	svc, accRepo, _ := setup(t)
	accRepo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(domain.Account{}, errs.ErrAccountNotFound)

	_, err := svc.Update(context.Background(), uuid.New(), domain.UpdateAccountParams{})

	assert.ErrorIs(t, err, errs.ErrAccountNotFound)
}

func TestService_Update_Forbidden(t *testing.T) {
	svc, accRepo, bookRepo := setup(t)
	bookID := uuid.New()
	acc := fakeAccount(bookID)

	accRepo.EXPECT().GetByID(gomock.Any(), acc.ID).Return(acc, nil)
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(fakeBook(uuid.New(), bookID), nil)

	_, err := svc.Update(context.Background(), uuid.New(), domain.UpdateAccountParams{ID: acc.ID})

	assert.ErrorIs(t, err, errs.ErrAccountForbidden)
}

// ── Delete ────────────────────────────────────────────────────────────────────

func TestService_Delete_Success(t *testing.T) {
	svc, accRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	acc := fakeAccount(bookID)

	accRepo.EXPECT().GetByID(gomock.Any(), acc.ID).Return(acc, nil)
	expectBookOwned(bookRepo, bookID, userID)
	accRepo.EXPECT().Delete(gomock.Any(), acc.ID).Return(nil)

	err := svc.Delete(context.Background(), userID, acc.ID)

	require.NoError(t, err)
}

func TestService_Delete_Forbidden(t *testing.T) {
	svc, accRepo, bookRepo := setup(t)
	bookID := uuid.New()
	acc := fakeAccount(bookID)

	accRepo.EXPECT().GetByID(gomock.Any(), acc.ID).Return(acc, nil)
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(fakeBook(uuid.New(), bookID), nil)

	err := svc.Delete(context.Background(), uuid.New(), acc.ID)

	assert.ErrorIs(t, err, errs.ErrAccountForbidden)
}
