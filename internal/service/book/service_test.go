package book_test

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
	"github.com/siraphopw/money-tracker/internal/service/book"
)

func newBook(userID uuid.UUID) domain.Book {
	return domain.Book{
		ID:        uuid.New(),
		UserID:    userID,
		Name:      "My Book",
		CreatedAt: time.Now(),
	}
}

func TestService_Create(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mock.NewMockBookRepository(ctrl)
	svc := book.ProvideService(repo)

	userID := uuid.New()
	params := domain.CreateBookParams{Name: "My Book"}
	want := newBook(userID)

	repo.EXPECT().
		Create(gomock.Any(), gomock.AssignableToTypeOf(domain.CreateBookParams{})).
		DoAndReturn(func(_ context.Context, p domain.CreateBookParams) (domain.Book, error) {
			assert.Equal(t, userID, p.UserID)
			assert.Equal(t, "My Book", p.Name)
			return want, nil
		})

	got, err := svc.Create(context.Background(), userID, params)

	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestService_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mock.NewMockBookRepository(ctrl)
	svc := book.ProvideService(repo)

	userID := uuid.New()
	books := []domain.Book{newBook(userID), newBook(userID)}

	repo.EXPECT().ListByUser(gomock.Any(), userID).Return(books, nil)

	got, err := svc.List(context.Background(), userID)

	require.NoError(t, err)
	assert.Len(t, got, 2)
}

func TestService_Get_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mock.NewMockBookRepository(ctrl)
	svc := book.ProvideService(repo)

	userID := uuid.New()
	b := newBook(userID)

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)

	got, err := svc.Get(context.Background(), userID, b.ID)

	require.NoError(t, err)
	assert.Equal(t, b, got)
}

func TestService_Get_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mock.NewMockBookRepository(ctrl)
	svc := book.ProvideService(repo)

	bookID := uuid.New()
	repo.EXPECT().GetByID(gomock.Any(), bookID).Return(domain.Book{}, errs.ErrBookNotFound)

	_, err := svc.Get(context.Background(), uuid.New(), bookID)

	assert.ErrorIs(t, err, errs.ErrBookNotFound)
}

func TestService_Get_Forbidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mock.NewMockBookRepository(ctrl)
	svc := book.ProvideService(repo)

	ownerID := uuid.New()
	otherUserID := uuid.New()
	b := newBook(ownerID)

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)

	_, err := svc.Get(context.Background(), otherUserID, b.ID)

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

func TestService_Update_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mock.NewMockBookRepository(ctrl)
	svc := book.ProvideService(repo)

	userID := uuid.New()
	b := newBook(userID)
	updated := b
	updated.Name = "Renamed"

	params := domain.UpdateBookParams{ID: b.ID, Name: "Renamed"}

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)
	repo.EXPECT().Update(gomock.Any(), params).Return(updated, nil)

	got, err := svc.Update(context.Background(), userID, params)

	require.NoError(t, err)
	assert.Equal(t, "Renamed", got.Name)
}

func TestService_Update_Forbidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mock.NewMockBookRepository(ctrl)
	svc := book.ProvideService(repo)

	ownerID := uuid.New()
	b := newBook(ownerID)

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)

	_, err := svc.Update(context.Background(), uuid.New(), domain.UpdateBookParams{ID: b.ID, Name: "x"})

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}

func TestService_Delete_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mock.NewMockBookRepository(ctrl)
	svc := book.ProvideService(repo)

	userID := uuid.New()
	b := newBook(userID)

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)
	repo.EXPECT().Delete(gomock.Any(), b.ID).Return(nil)

	err := svc.Delete(context.Background(), userID, b.ID)

	require.NoError(t, err)
}

func TestService_Delete_Forbidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mock.NewMockBookRepository(ctrl)
	svc := book.ProvideService(repo)

	ownerID := uuid.New()
	b := newBook(ownerID)

	repo.EXPECT().GetByID(gomock.Any(), b.ID).Return(b, nil)

	err := svc.Delete(context.Background(), uuid.New(), b.ID)

	assert.ErrorIs(t, err, errs.ErrBookForbidden)
}
