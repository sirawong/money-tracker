package handler_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/internal/handler/dto"
	"github.com/siraphopw/money-tracker/internal/handler/handler"
	booksvc "github.com/siraphopw/money-tracker/internal/service/book"
	mockbooksvc "github.com/siraphopw/money-tracker/internal/service/book/mock"
)

func newBookRouter(svc booksvc.Service, userID uuid.UUID) *gin.Engine {
	r := gin.New()
	r.Use(injectAuth(userID))
	h := handler.ProvideBookHandler(svc)
	r.POST("/books", h.Create)
	r.GET("/books", h.List)
	r.GET("/books/:book_id", h.Get)
	r.PUT("/books/:book_id", h.Update)
	r.DELETE("/books/:book_id", h.Delete)
	return r
}

func fakeBook(userID uuid.UUID) domain.Book {
	return domain.Book{
		ID:        uuid.New(),
		UserID:    userID,
		Name:      "Test Book",
		CreatedAt: time.Now(),
	}
}

// ── Create ────────────────────────────────────────────────────────────────────

func TestBookHandler_Create_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userID := uuid.New()
	svc := mockbooksvc.NewMockService(ctrl)
	r := newBookRouter(svc, userID)

	b := fakeBook(userID)

	svc.EXPECT().
		Create(gomock.Any(), userID, gomock.Any()).
		Return(b, nil)

	w := doRequest(r, http.MethodPost, "/books", `{"name":"Test Book"}`)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp dto.BookResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, b.ID.String(), resp.ID)
	assert.Equal(t, "Test Book", resp.Name)
}

func TestBookHandler_Create_BadRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockbooksvc.NewMockService(ctrl)
	r := newBookRouter(svc, uuid.New())

	// name is required — empty body should fail binding
	w := doRequest(r, http.MethodPost, "/books", `{}`)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ── List ──────────────────────────────────────────────────────────────────────

func TestBookHandler_List_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userID := uuid.New()
	svc := mockbooksvc.NewMockService(ctrl)
	r := newBookRouter(svc, userID)

	books := []domain.Book{fakeBook(userID), fakeBook(userID)}

	svc.EXPECT().List(gomock.Any(), userID).Return(books, nil)

	w := doRequest(r, http.MethodGet, "/books", "")

	assert.Equal(t, http.StatusOK, w.Code)

	var resp []dto.BookResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Len(t, resp, 2)
}

func TestBookHandler_List_Empty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userID := uuid.New()
	svc := mockbooksvc.NewMockService(ctrl)
	r := newBookRouter(svc, userID)

	svc.EXPECT().List(gomock.Any(), userID).Return([]domain.Book{}, nil)

	w := doRequest(r, http.MethodGet, "/books", "")

	assert.Equal(t, http.StatusOK, w.Code)
}

// ── Get ───────────────────────────────────────────────────────────────────────

func TestBookHandler_Get_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userID := uuid.New()
	svc := mockbooksvc.NewMockService(ctrl)
	r := newBookRouter(svc, userID)

	b := fakeBook(userID)

	svc.EXPECT().Get(gomock.Any(), userID, b.ID).Return(b, nil)

	w := doRequest(r, http.MethodGet, "/books/"+b.ID.String(), "")

	assert.Equal(t, http.StatusOK, w.Code)

	var resp dto.BookResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, b.ID.String(), resp.ID)
}

func TestBookHandler_Get_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userID := uuid.New()
	svc := mockbooksvc.NewMockService(ctrl)
	r := newBookRouter(svc, userID)

	bookID := uuid.New()
	svc.EXPECT().Get(gomock.Any(), userID, bookID).Return(domain.Book{}, errs.ErrBookNotFound)

	w := doRequest(r, http.MethodGet, "/books/"+bookID.String(), "")

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestBookHandler_Get_Forbidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userID := uuid.New()
	svc := mockbooksvc.NewMockService(ctrl)
	r := newBookRouter(svc, userID)

	bookID := uuid.New()
	svc.EXPECT().Get(gomock.Any(), userID, bookID).Return(domain.Book{}, errs.ErrBookForbidden)

	w := doRequest(r, http.MethodGet, "/books/"+bookID.String(), "")

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestBookHandler_Get_InvalidID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockbooksvc.NewMockService(ctrl)
	r := newBookRouter(svc, uuid.New())

	w := doRequest(r, http.MethodGet, "/books/not-a-uuid", "")

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ── Update ────────────────────────────────────────────────────────────────────

func TestBookHandler_Update_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userID := uuid.New()
	svc := mockbooksvc.NewMockService(ctrl)
	r := newBookRouter(svc, userID)

	b := fakeBook(userID)
	updated := b
	updated.Name = "Renamed"

	svc.EXPECT().
		Update(gomock.Any(), userID, domain.UpdateBookParams{ID: b.ID, Name: "Renamed"}).
		Return(updated, nil)

	w := doRequest(r, http.MethodPut, "/books/"+b.ID.String(), `{"name":"Renamed"}`)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp dto.BookResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "Renamed", resp.Name)
}

func TestBookHandler_Update_Forbidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userID := uuid.New()
	svc := mockbooksvc.NewMockService(ctrl)
	r := newBookRouter(svc, userID)

	bookID := uuid.New()
	svc.EXPECT().
		Update(gomock.Any(), userID, gomock.Any()).
		Return(domain.Book{}, errs.ErrBookForbidden)

	w := doRequest(r, http.MethodPut, fmt.Sprintf("/books/%s", bookID), `{"name":"x"}`)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// ── Delete ────────────────────────────────────────────────────────────────────

func TestBookHandler_Delete_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userID := uuid.New()
	svc := mockbooksvc.NewMockService(ctrl)
	r := newBookRouter(svc, userID)

	bookID := uuid.New()
	svc.EXPECT().Delete(gomock.Any(), userID, bookID).Return(nil)

	w := doRequest(r, http.MethodDelete, "/books/"+bookID.String(), "")

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestBookHandler_Delete_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userID := uuid.New()
	svc := mockbooksvc.NewMockService(ctrl)
	r := newBookRouter(svc, userID)

	bookID := uuid.New()
	svc.EXPECT().Delete(gomock.Any(), userID, bookID).Return(errs.ErrBookNotFound)

	w := doRequest(r, http.MethodDelete, "/books/"+bookID.String(), "")

	assert.Equal(t, http.StatusNotFound, w.Code)
}
