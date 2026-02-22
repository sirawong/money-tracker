package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/siraphopw/money-tracker/internal/config"
)

func ProvideHTTPServer(cfg config.Config, router *gin.Engine) *http.Server {
	return &http.Server{
		Addr:    cfg.ServerAddress,
		Handler: router,
	}
}
