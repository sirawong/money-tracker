package category_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/domain/mock"
	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/internal/service/category"
)

func newCat(bookID uuid.UUID) domain.Category {
	return domain.Category{
		ID:        uuid.New(),
		BookID:    bookID,
		Name:      "Food",
		CreatedAt: time.Now(),
	}
}

func setupCategory(t *testing.T) (category.Service, *mock.MockCategoryRepository, *mock.MockBookRepository) {
	t.Helper()
	ctrl := gomock.NewController(t)
	catRepo := mock.NewMockCategoryRepository(ctrl)
	bookRepo := mock.NewMockBookRepository(ctrl)
	svc := category.ProvideService(catRepo, bookRepo)
	return svc, catRepo, bookRepo
}

// helper: book owned by userID, GetByID returns it
func expectBookOwned(bookRepo *mock.MockBookRepository, bookID, userID uuid.UUID) {
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{
		ID:     bookID,
		UserID: userID,
	}, nil)
}

func TestService_Create_Success(t *testing.T) {
	svc, catRepo, bookRepo := setupCategory(t)

	userID := uuid.New()
	bookID := uuid.New()
	want := newCat(bookID)

	expectBookOwned(bookRepo, bookID, userID)
	catRepo.EXPECT().Create(gomock.Any(), domain.CreateCategoryParams{
		BookID: bookID,
		Name:   "Food",
	}).Return(want, nil)

	got, err := svc.Create(context.Background(), userID, domain.CreateCategoryParams{
		BookID: bookID,
		Name:   "Food",
	})

	require.NoError(t, err)
	assert.Equal(t, want.ID, got.ID)
}

func TestService_Create_BookForbidden(t *testing.T) {
	svc, _, bookRepo := setupCategory(t)

	bookID := uuid.New()
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{
		ID:     bookID,
		UserID: uuid.New(), // different owner
	}, nil)

	_, err := svc.Create(context.Background(), uuid.New(), domain.CreateCategoryParams{
		BookID: bookID,
		Name:   "Food",
	})

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

func TestService_Create_BookNotFound(t *testing.T) {
	svc, _, bookRepo := setupCategory(t)

	bookID := uuid.New()
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{}, errs.ErrBookNotFound)

	_, err := svc.Create(context.Background(), uuid.New(), domain.CreateCategoryParams{
		BookID: bookID,
		Name:   "Food",
	})

	assert.ErrorIs(t, err, errs.ErrBookNotFound)
}

func TestService_List_Success(t *testing.T) {
	svc, catRepo, bookRepo := setupCategory(t)

	userID := uuid.New()
	bookID := uuid.New()
	cats := []domain.Category{newCat(bookID), newCat(bookID)}

	expectBookOwned(bookRepo, bookID, userID)
	catRepo.EXPECT().ListByBook(gomock.Any(), bookID).Return(cats, nil)

	got, err := svc.List(context.Background(), userID, bookID)

	require.NoError(t, err)
	assert.Len(t, got, 2)
}

func TestService_Get_Success(t *testing.T) {
	svc, catRepo, bookRepo := setupCategory(t)

	userID := uuid.New()
	bookID := uuid.New()
	cat := newCat(bookID)

	expectBookOwned(bookRepo, bookID, userID)
	catRepo.EXPECT().GetByID(gomock.Any(), cat.ID).Return(cat, nil)

	got, err := svc.Get(context.Background(), userID, bookID, cat.ID)

	require.NoError(t, err)
	assert.Equal(t, cat.ID, got.ID)
}

func TestService_Get_CategoryWrongBook(t *testing.T) {
	svc, catRepo, bookRepo := setupCategory(t)

	userID := uuid.New()
	bookID := uuid.New()
	otherBookID := uuid.New()

	// category belongs to a different book
	cat := newCat(otherBookID)

	expectBookOwned(bookRepo, bookID, userID)
	catRepo.EXPECT().GetByID(gomock.Any(), cat.ID).Return(cat, nil)

	_, err := svc.Get(context.Background(), userID, bookID, cat.ID)

	assert.ErrorIs(t, err, errs.ErrCategoryForbidden)
}

func TestService_Update_Success(t *testing.T) {
	svc, catRepo, bookRepo := setupCategory(t)

	userID := uuid.New()
	bookID := uuid.New()
	cat := newCat(bookID)
	updated := cat
	updated.Name = "Transport"

	params := domain.UpdateCategoryParams{ID: cat.ID, Name: "Transport"}

	expectBookOwned(bookRepo, bookID, userID)
	catRepo.EXPECT().GetByID(gomock.Any(), cat.ID).Return(cat, nil)
	catRepo.EXPECT().Update(gomock.Any(), params).Return(updated, nil)

	got, err := svc.Update(context.Background(), userID, bookID, params)

	require.NoError(t, err)
	assert.Equal(t, "Transport", got.Name)
}

func TestService_Delete_Success(t *testing.T) {
	svc, catRepo, bookRepo := setupCategory(t)

	userID := uuid.New()
	bookID := uuid.New()
	cat := newCat(bookID)

	expectBookOwned(bookRepo, bookID, userID)
	catRepo.EXPECT().GetByID(gomock.Any(), cat.ID).Return(cat, nil)
	catRepo.EXPECT().Delete(gomock.Any(), cat.ID).Return(nil)

	err := svc.Delete(context.Background(), userID, bookID, cat.ID)

	require.NoError(t, err)
}

func TestService_Update_CategoryWrongBook(t *testing.T) {
	svc, catRepo, bookRepo := setupCategory(t)

	userID := uuid.New()
	bookID := uuid.New()
	otherBookID := uuid.New()
	cat := newCat(otherBookID) // belongs to a different book

	expectBookOwned(bookRepo, bookID, userID)
	catRepo.EXPECT().GetByID(gomock.Any(), cat.ID).Return(cat, nil)

	_, err := svc.Update(context.Background(), userID, bookID, domain.UpdateCategoryParams{ID: cat.ID, Name: "x"})

	assert.ErrorIs(t, err, errs.ErrCategoryForbidden)
}

func TestService_Delete_CategoryWrongBook(t *testing.T) {
	svc, catRepo, bookRepo := setupCategory(t)

	userID := uuid.New()
	bookID := uuid.New()
	otherBookID := uuid.New()
	cat := newCat(otherBookID) // belongs to a different book

	expectBookOwned(bookRepo, bookID, userID)
	catRepo.EXPECT().GetByID(gomock.Any(), cat.ID).Return(cat, nil)

	err := svc.Delete(context.Background(), userID, bookID, cat.ID)

	assert.ErrorIs(t, err, errs.ErrCategoryForbidden)
}

func TestService_Delete_BookForbidden(t *testing.T) {
	svc, _, bookRepo := setupCategory(t)

	bookID := uuid.New()
	bookRepo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{
		ID:     bookID,
		UserID: uuid.New(), // different owner
	}, nil)

	err := svc.Delete(context.Background(), uuid.New(), bookID, uuid.New())

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}
