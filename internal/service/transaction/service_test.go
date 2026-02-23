package transaction_test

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
	"github.com/siraphopw/money-tracker/internal/service/transaction"
)

func fakeTx(bookID uuid.UUID) domain.Transaction {
	return domain.Transaction{
		ID:              uuid.New(),
		BookID:          bookID,
		Amount:          decimal.NewFromInt(500),
		Type:            domain.TransactionTypeExpense,
		TransactionDate: time.Now(),
		CreatedAt:       time.Now(),
	}
}

func setup(t *testing.T) (transaction.Service, *mock.MockTransactionRepository, *mock.MockBookRepository) {
	t.Helper()
	ctrl := gomock.NewController(t)
	txRepo := mock.NewMockTransactionRepository(ctrl)
	bookRepo := mock.NewMockBookRepository(ctrl)
	svc := transaction.ProvideService(txRepo, bookRepo)
	return svc, txRepo, bookRepo
}

func expectBookOwned(bookRepo *mock.MockBookRepository, bookID, userID uuid.UUID) {
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{ID: bookID, UserID: userID}, nil)
}

func expectBookForbidden(bookRepo *mock.MockBookRepository, bookID uuid.UUID) {
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{ID: bookID, UserID: uuid.New()}, nil)
}

// ── List ──────────────────────────────────────────────────────────────────────

func TestService_List_Success(t *testing.T) {
	svc, txRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()

	expectBookOwned(bookRepo, bookID, userID)
	txRepo.EXPECT().ListByBook(gomock.Any(), bookID).Return([]domain.Transaction{fakeTx(bookID)}, nil)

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
	svc, txRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	tx := fakeTx(bookID)

	txRepo.EXPECT().GetByID(gomock.Any(), tx.ID).Return(tx, nil)
	expectBookOwned(bookRepo, bookID, userID)

	got, err := svc.Get(context.Background(), userID, tx.ID)

	require.NoError(t, err)
	assert.Equal(t, tx.ID, got.ID)
}

func TestService_Get_NotFound(t *testing.T) {
	svc, txRepo, _ := setup(t)
	txRepo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(domain.Transaction{}, errs.ErrTransactionNotFound)

	_, err := svc.Get(context.Background(), uuid.New(), uuid.New())

	assert.ErrorIs(t, err, errs.ErrTransactionNotFound)
}

func TestService_Get_Forbidden(t *testing.T) {
	svc, txRepo, bookRepo := setup(t)
	bookID := uuid.New()
	tx := fakeTx(bookID)

	txRepo.EXPECT().GetByID(gomock.Any(), tx.ID).Return(tx, nil)
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.Get(context.Background(), uuid.New(), tx.ID)

	assert.ErrorIs(t, err, errs.ErrTransactionForbidden)
}

// ── CreateTransfer validations ────────────────────────────────────────────────

func TestService_CreateTransfer_NilFromAccount(t *testing.T) {
	svc, _, _ := setup(t)
	toID := uuid.New()

	_, err := svc.CreateTransfer(context.Background(), uuid.New(), domain.CreateTransactionParams{
		BookID:      uuid.New(),
		ToAccountID: &toID,
		// FromAccountID nil
	})

	assert.Error(t, err)
}

func TestService_CreateTransfer_NilToAccount(t *testing.T) {
	svc, _, _ := setup(t)
	fromID := uuid.New()

	_, err := svc.CreateTransfer(context.Background(), uuid.New(), domain.CreateTransactionParams{
		BookID:        uuid.New(),
		FromAccountID: &fromID,
		// ToAccountID nil
	})

	assert.Error(t, err)
}

func TestService_CreateTransfer_SameAccount(t *testing.T) {
	svc, _, _ := setup(t)
	id := uuid.New()

	_, err := svc.CreateTransfer(context.Background(), uuid.New(), domain.CreateTransactionParams{
		BookID:        uuid.New(),
		FromAccountID: &id,
		ToAccountID:   &id,
	})

	assert.ErrorIs(t, err, errs.ErrSameAccount)
}

func TestService_CreateTransfer_BookForbidden(t *testing.T) {
	svc, _, bookRepo := setup(t)
	bookID := uuid.New()
	from, to := uuid.New(), uuid.New()

	expectBookForbidden(bookRepo, bookID)

	_, err := svc.CreateTransfer(context.Background(), uuid.New(), domain.CreateTransactionParams{
		BookID:        bookID,
		FromAccountID: &from,
		ToAccountID:   &to,
		Amount:        decimal.NewFromInt(100),
	})

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

// ── CreateIncome / Expense / Claim / Transfer / Refund — success paths ───────

func TestService_CreateIncome_Success(t *testing.T) {
	svc, txRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	toID := uuid.New()
	want := fakeTx(bookID)
	want.Type = domain.TransactionTypeIncome

	expectBookOwned(bookRepo, bookID, userID)
	txRepo.EXPECT().CreateAtomic(gomock.Any(), gomock.Any()).Return(want, nil)

	got, err := svc.CreateIncome(context.Background(), userID, domain.CreateTransactionParams{
		BookID: bookID, ToAccountID: &toID, Amount: decimal.NewFromInt(500),
	})

	require.NoError(t, err)
	assert.Equal(t, domain.TransactionTypeIncome, got.Type)
}

func TestService_CreateExpense_Success(t *testing.T) {
	svc, txRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	fromID := uuid.New()
	want := fakeTx(bookID)
	want.Type = domain.TransactionTypeExpense

	expectBookOwned(bookRepo, bookID, userID)
	txRepo.EXPECT().CreateAtomic(gomock.Any(), gomock.Any()).Return(want, nil)

	got, err := svc.CreateExpense(context.Background(), userID, domain.CreateTransactionParams{
		BookID: bookID, FromAccountID: &fromID, Amount: decimal.NewFromInt(200),
	})

	require.NoError(t, err)
	assert.Equal(t, domain.TransactionTypeExpense, got.Type)
}

func TestService_CreateTransfer_Success(t *testing.T) {
	svc, txRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	from, to := uuid.New(), uuid.New()
	want := fakeTx(bookID)
	want.Type = domain.TransactionTypeTransfer

	expectBookOwned(bookRepo, bookID, userID)
	txRepo.EXPECT().CreateAtomic(gomock.Any(), gomock.Any()).Return(want, nil)

	got, err := svc.CreateTransfer(context.Background(), userID, domain.CreateTransactionParams{
		BookID: bookID, FromAccountID: &from, ToAccountID: &to, Amount: decimal.NewFromInt(100),
	})

	require.NoError(t, err)
	assert.Equal(t, domain.TransactionTypeTransfer, got.Type)
}

func TestService_CreateClaim_Success(t *testing.T) {
	svc, txRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	want := fakeTx(bookID)
	want.Type = domain.TransactionTypeClaim

	expectBookOwned(bookRepo, bookID, userID)
	txRepo.EXPECT().CreateAtomic(gomock.Any(), gomock.Any()).Return(want, nil)

	got, err := svc.CreateClaim(context.Background(), userID, domain.CreateTransactionParams{
		BookID: bookID, Amount: decimal.NewFromInt(300),
	})

	require.NoError(t, err)
	assert.Equal(t, domain.TransactionTypeClaim, got.Type)
}

func TestService_CreateRefund_Success(t *testing.T) {
	svc, txRepo, bookRepo := setup(t)
	userID := uuid.New()
	bookID := uuid.New()
	parentID := uuid.New()
	parent := fakeTx(bookID)
	parent.ID = parentID
	parent.Type = domain.TransactionTypeClaim
	want := fakeTx(bookID)
	want.Type = domain.TransactionTypeRefund

	txRepo.EXPECT().GetByID(gomock.Any(), parentID).Return(parent, nil)
	expectBookOwned(bookRepo, bookID, userID)
	txRepo.EXPECT().CreateAtomic(gomock.Any(), gomock.Any()).Return(want, nil)

	got, err := svc.CreateRefund(context.Background(), userID, domain.CreateTransactionParams{
		BookID: bookID, ParentTransactionID: &parentID, Amount: decimal.NewFromInt(100),
	})

	require.NoError(t, err)
	assert.Equal(t, domain.TransactionTypeRefund, got.Type)
}

// ── CreateIncome / Expense / Claim — book ownership gates ────────────────────

func TestService_CreateIncome_BookForbidden(t *testing.T) {
	svc, _, bookRepo := setup(t)
	bookID := uuid.New()
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.CreateIncome(context.Background(), uuid.New(), domain.CreateTransactionParams{
		BookID: bookID, Amount: decimal.NewFromInt(100),
	})

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

func TestService_CreateExpense_BookForbidden(t *testing.T) {
	svc, _, bookRepo := setup(t)
	bookID := uuid.New()
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.CreateExpense(context.Background(), uuid.New(), domain.CreateTransactionParams{
		BookID: bookID, Amount: decimal.NewFromInt(100),
	})

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

func TestService_CreateClaim_BookForbidden(t *testing.T) {
	svc, _, bookRepo := setup(t)
	bookID := uuid.New()
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.CreateClaim(context.Background(), uuid.New(), domain.CreateTransactionParams{
		BookID: bookID, Amount: decimal.NewFromInt(100),
	})

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

// ── CreateRefund validations ──────────────────────────────────────────────────

func TestService_CreateRefund_NilParent(t *testing.T) {
	svc, _, _ := setup(t)

	_, err := svc.CreateRefund(context.Background(), uuid.New(), domain.CreateTransactionParams{
		BookID: uuid.New(),
		// ParentTransactionID nil
	})

	assert.ErrorIs(t, err, errs.ErrInvalidClaimRef)
}

func TestService_CreateRefund_ParentNotFound(t *testing.T) {
	svc, txRepo, _ := setup(t)
	parentID := uuid.New()

	txRepo.EXPECT().GetByID(gomock.Any(), parentID).Return(domain.Transaction{}, errs.ErrTransactionNotFound)

	_, err := svc.CreateRefund(context.Background(), uuid.New(), domain.CreateTransactionParams{
		BookID:              uuid.New(),
		ParentTransactionID: &parentID,
	})

	assert.ErrorIs(t, err, errs.ErrInvalidClaimRef)
}

func TestService_CreateRefund_ParentNotClaim(t *testing.T) {
	svc, txRepo, _ := setup(t)
	parentID := uuid.New()
	bookID := uuid.New()
	parent := fakeTx(bookID)
	parent.ID = parentID
	parent.Type = domain.TransactionTypeExpense // not a claim

	txRepo.EXPECT().GetByID(gomock.Any(), parentID).Return(parent, nil)

	_, err := svc.CreateRefund(context.Background(), uuid.New(), domain.CreateTransactionParams{
		BookID:              bookID,
		ParentTransactionID: &parentID,
	})

	assert.ErrorIs(t, err, errs.ErrInvalidClaimRef)
}

func TestService_CreateRefund_BookForbidden(t *testing.T) {
	svc, txRepo, bookRepo := setup(t)
	parentID := uuid.New()
	bookID := uuid.New()
	parent := fakeTx(bookID)
	parent.ID = parentID
	parent.Type = domain.TransactionTypeClaim

	txRepo.EXPECT().GetByID(gomock.Any(), parentID).Return(parent, nil)
	expectBookForbidden(bookRepo, bookID)

	_, err := svc.CreateRefund(context.Background(), uuid.New(), domain.CreateTransactionParams{
		BookID:              bookID,
		ParentTransactionID: &parentID,
	})

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}
