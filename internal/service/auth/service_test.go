package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"golang.org/x/crypto/bcrypt"

	"github.com/siraphopw/money-tracker/internal/config"
	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/domain/mock"
	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/internal/service/auth"
	"github.com/siraphopw/money-tracker/pkg/token"
)

const testSymmetricKey = "12345678901234567890123456789012" // 32 chars

func newMaker(t *testing.T) *token.PasetoMaker {
	t.Helper()
	maker, err := token.ProvidePasetoMaker(config.Config{
		TokenSymmetricKey:   testSymmetricKey,
		AccessTokenDuration: 15 * time.Minute,
	})
	require.NoError(t, err)
	return maker
}

func newHashedPassword(t *testing.T, plain string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.MinCost)
	require.NoError(t, err)
	return string(h)
}

func TestService_Register_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mock.NewMockUserRepository(ctrl)
	cfg := config.Config{TokenSymmetricKey: testSymmetricKey, AccessTokenDuration: 15 * time.Minute}
	svc := auth.ProvideService(repo, newMaker(t), cfg)

	wantUser := domain.User{
		ID:           uuid.New(),
		Email:        "test@example.com",
		BaseCurrency: "THB",
		CreatedAt:    time.Now(),
	}

	repo.EXPECT().
		Create(gomock.Any(), gomock.AssignableToTypeOf(domain.CreateUserParams{})).
		DoAndReturn(func(_ context.Context, p domain.CreateUserParams) (domain.User, error) {
			assert.Equal(t, "test@example.com", p.Email)
			assert.Equal(t, "THB", p.BaseCurrency)
			assert.NotEmpty(t, p.HashedPassword)
			return wantUser, nil
		})

	got, err := svc.Register(context.Background(), auth.RegisterParams{
		Email:        "test@example.com",
		Password:     "secret123",
		BaseCurrency: "THB",
	})

	require.NoError(t, err)
	assert.Equal(t, wantUser.Email, got.Email)
}

func TestService_Register_DefaultCurrency(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mock.NewMockUserRepository(ctrl)
	cfg := config.Config{TokenSymmetricKey: testSymmetricKey, AccessTokenDuration: 15 * time.Minute}
	svc := auth.ProvideService(repo, newMaker(t), cfg)

	repo.EXPECT().
		Create(gomock.Any(), gomock.AssignableToTypeOf(domain.CreateUserParams{})).
		DoAndReturn(func(_ context.Context, p domain.CreateUserParams) (domain.User, error) {
			assert.Equal(t, "THB", p.BaseCurrency) // default applied
			return domain.User{BaseCurrency: "THB"}, nil
		})

	_, err := svc.Register(context.Background(), auth.RegisterParams{
		Email:    "a@b.com",
		Password: "pass123",
		// BaseCurrency omitted
	})

	require.NoError(t, err)
}

func TestService_Login_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mock.NewMockUserRepository(ctrl)
	cfg := config.Config{TokenSymmetricKey: testSymmetricKey, AccessTokenDuration: 15 * time.Minute}
	svc := auth.ProvideService(repo, newMaker(t), cfg)

	password := "secret123"
	user := domain.User{
		ID:             uuid.New(),
		Email:          "test@example.com",
		HashedPassword: newHashedPassword(t, password),
		BaseCurrency:   "THB",
		CreatedAt:      time.Now(),
	}

	repo.EXPECT().GetByEmail(gomock.Any(), user.Email).Return(user, nil)

	result, err := svc.Login(context.Background(), user.Email, password)

	require.NoError(t, err)
	assert.NotEmpty(t, result.AccessToken)
	assert.Equal(t, user.ID, result.User.ID)
}

func TestService_Login_UserNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mock.NewMockUserRepository(ctrl)
	cfg := config.Config{TokenSymmetricKey: testSymmetricKey, AccessTokenDuration: 15 * time.Minute}
	svc := auth.ProvideService(repo, newMaker(t), cfg)

	repo.EXPECT().GetByEmail(gomock.Any(), "ghost@example.com").Return(domain.User{}, errs.ErrUserNotFound)

	_, err := svc.Login(context.Background(), "ghost@example.com", "pass")

	assert.ErrorIs(t, err, errs.ErrInvalidCredentials)
}

func TestService_Login_WrongPassword(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mock.NewMockUserRepository(ctrl)
	cfg := config.Config{TokenSymmetricKey: testSymmetricKey, AccessTokenDuration: 15 * time.Minute}
	svc := auth.ProvideService(repo, newMaker(t), cfg)

	user := domain.User{
		ID:             uuid.New(),
		Email:          "test@example.com",
		HashedPassword: newHashedPassword(t, "correctpassword"),
	}

	repo.EXPECT().GetByEmail(gomock.Any(), user.Email).Return(user, nil)

	_, err := svc.Login(context.Background(), user.Email, "wrongpassword")

	assert.ErrorIs(t, err, errs.ErrInvalidCredentials)
}
