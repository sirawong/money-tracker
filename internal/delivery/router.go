package delivery

import (
	"github.com/gin-gonic/gin"

	"github.com/siraphopw/money-tracker/internal/delivery/handler"
	"github.com/siraphopw/money-tracker/pkg/token"
)

func ProvideRouter(tokenMaker *token.PasetoMaker, authHandler *handler.AuthHandler) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	{
		authRoutes := v1.Group("/auth")
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
	}

	return r
}
