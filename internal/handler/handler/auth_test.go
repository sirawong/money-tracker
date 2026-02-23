package handler_test

import (
	"encoding/json"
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
	authsvc "github.com/siraphopw/money-tracker/internal/service/auth"
	mockauthsvc "github.com/siraphopw/money-tracker/internal/service/auth/mock"
)

func newAuthRouter(svc authsvc.Service) *gin.Engine {
	r := gin.New()
	h := handler.ProvideAuthHandler(svc)
	r.POST("/auth/register", h.Register)
	r.POST("/auth/login", h.Login)
	return r
}

func TestAuthHandler_Register_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockauthsvc.NewMockService(ctrl)
	r := newAuthRouter(svc)

	wantUser := domain.User{
		ID:           uuid.New(),
		Email:        "user@example.com",
		BaseCurrency: "THB",
		CreatedAt:    time.Now(),
	}

	svc.EXPECT().
		Register(gomock.Any(), authsvc.RegisterParams{
			Email:        "user@example.com",
			Password:     "pass1234",
			BaseCurrency: "THB",
		}).
		Return(wantUser, nil)

	w := doRequest(r, http.MethodPost, "/auth/register", `{
		"email": "user@example.com",
		"password": "pass1234",
		"base_currency": "THB"
	}`)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp dto.UserResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, wantUser.ID.String(), resp.ID)
	assert.Equal(t, "user@example.com", resp.Email)
}

func TestAuthHandler_Register_BadRequest_MissingEmail(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockauthsvc.NewMockService(ctrl)
	r := newAuthRouter(svc)

	// No service call expected
	w := doRequest(r, http.MethodPost, "/auth/register", `{"password":"pass1234"}`)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandler_Register_BadRequest_ShortPassword(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockauthsvc.NewMockService(ctrl)
	r := newAuthRouter(svc)

	w := doRequest(r, http.MethodPost, "/auth/register", `{"email":"user@example.com","password":"abc"}`)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandler_Register_DuplicateEmail(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockauthsvc.NewMockService(ctrl)
	r := newAuthRouter(svc)

	svc.EXPECT().
		Register(gomock.Any(), gomock.Any()).
		Return(domain.User{}, errs.ErrDuplicateEmail)

	w := doRequest(r, http.MethodPost, "/auth/register", `{
		"email": "dup@example.com",
		"password": "pass1234"
	}`)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestAuthHandler_Login_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockauthsvc.NewMockService(ctrl)
	r := newAuthRouter(svc)

	user := domain.User{ID: uuid.New(), Email: "user@example.com", CreatedAt: time.Now()}

	svc.EXPECT().
		Login(gomock.Any(), "user@example.com", "pass1234").
		Return(authsvc.LoginResult{AccessToken: "tok.en.here", User: user}, nil)

	w := doRequest(r, http.MethodPost, "/auth/login", `{
		"email": "user@example.com",
		"password": "pass1234"
	}`)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp dto.LoginResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "tok.en.here", resp.AccessToken)
	assert.Equal(t, user.ID.String(), resp.User.ID)
}

func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockauthsvc.NewMockService(ctrl)
	r := newAuthRouter(svc)

	svc.EXPECT().
		Login(gomock.Any(), "user@example.com", "wrongpass").
		Return(authsvc.LoginResult{}, errs.ErrInvalidCredentials)

	w := doRequest(r, http.MethodPost, "/auth/login", `{
		"email": "user@example.com",
		"password": "wrongpass"
	}`)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
