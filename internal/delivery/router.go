package delivery

import (
	"github.com/gin-gonic/gin"
	"github.com/siraphopw/money-tracker/pkg/token"
)

func NewRouter(tokenMaker *token.PasetoMaker) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"status": "ok"})
	})

	// v1 routes will be registered here per phase
	// v1 := r.Group("/api/v1")

	return r
}
