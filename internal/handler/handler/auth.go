package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/siraphopw/money-tracker/internal/domain"
	"github.com/siraphopw/money-tracker/internal/handler/dto"
	"github.com/siraphopw/money-tracker/internal/handler/response"
	"github.com/siraphopw/money-tracker/internal/service/auth"
)

type AuthHandler struct {
	uc auth.Service
}

func ProvideAuthHandler(uc auth.Service) *AuthHandler {
	return &AuthHandler{uc: uc}
}

func (h *AuthHandler) Register(ctx *gin.Context) {
	var req dto.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.uc.Register(ctx, domain.RegisterParams{
		Email:        req.Email,
		Password:     req.Password,
		BaseCurrency: req.BaseCurrency,
	})
	if err != nil {
		response.HandleCreatedResponse(ctx, nil, err)
		return
	}

	response.HandleCreatedResponse(ctx, dto.ToUserResponse(user), nil)
}

func (h *AuthHandler) Login(ctx *gin.Context) {
	var req dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.uc.Login(ctx, req.Email, req.Password)
	if err != nil {
		response.HandleResponse(ctx, nil, err)
		return
	}

	response.HandleResponse(ctx, dto.LoginResponse{
		AccessToken: result.AccessToken,
		User:        dto.ToUserResponse(result.User),
	}, nil)
}
