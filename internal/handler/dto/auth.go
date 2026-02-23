package dto

import "github.com/siraphopw/money-tracker/internal/domain"

type RegisterRequest struct {
	Email        string `json:"email"         binding:"required,email"`
	Password     string `json:"password"      binding:"required,min=6"`
	BaseCurrency string `json:"base_currency" binding:"omitempty,len=3"`
}

type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UserResponse struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	BaseCurrency string `json:"base_currency"`
	CreatedAt    string `json:"created_at"`
}

type LoginResponse struct {
	AccessToken string       `json:"access_token"`
	User        UserResponse `json:"user"`
}

func ToUserResponse(u domain.User) UserResponse {
	return UserResponse{
		ID:           u.ID.String(),
		Email:        u.Email,
		BaseCurrency: u.BaseCurrency,
		CreatedAt:    u.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
