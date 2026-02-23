package auth

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"

	"github.com/siraphopw/money-tracker/internal/config"
	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/pkg/token"
)

type RegisterParams struct {
	Email        string
	Password     string
	BaseCurrency string
}

type LoginResult struct {
	AccessToken string
	User        domain.User
}

type Service interface {
	Register(ctx context.Context, params RegisterParams) (domain.User, error)
	Login(ctx context.Context, email, password string) (LoginResult, error)
}

type service struct {
	userRepo domain.UserRepository
	maker    *token.PasetoMaker
	cfg      config.Config
}

func ProvideService(userRepo domain.UserRepository, maker *token.PasetoMaker, cfg config.Config) Service {
	return &service{userRepo: userRepo, maker: maker, cfg: cfg}
}

func (u *service) Register(ctx context.Context, params RegisterParams) (domain.User, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(params.Password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, err
	}

	baseCurrency := params.BaseCurrency
	if baseCurrency == "" {
		baseCurrency = "THB"
	}

	return u.userRepo.Create(ctx, domain.CreateUserParams{
		Email:          params.Email,
		HashedPassword: string(hashed),
		BaseCurrency:   baseCurrency,
	})
}

func (u *service) Login(ctx context.Context, email, password string) (LoginResult, error) {
	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, errs.ErrUserNotFound) {
			return LoginResult{}, errs.ErrInvalidCredentials
		}
		return LoginResult{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(password)); err != nil {
		return LoginResult{}, errs.ErrInvalidCredentials
	}

	accessToken, _, err := u.maker.CreateToken(user.ID, u.cfg.AccessTokenDuration)
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{AccessToken: accessToken, User: user}, nil
}
