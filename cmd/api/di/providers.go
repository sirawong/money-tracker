package di

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/siraphopw/money-tracker/config"
	db "github.com/siraphopw/money-tracker/internal/repository/db"
)

// newQueries bridges *pgxpool.Pool → *db.Queries for wire (db.New takes a DBTX interface).
func newQueries(pool *pgxpool.Pool) *db.Queries {
	return db.New(pool)
}

// newHTTPServer builds the *http.Server.
func newHTTPServer(cfg config.Config, router *gin.Engine) *http.Server {
	return &http.Server{
		Addr:    cfg.ServerAddress,
		Handler: router,
	}
}
