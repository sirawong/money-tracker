package di

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/siraphopw/money-tracker/config"
)

// Application holds the wired-up dependencies for the running server.
type Application struct {
	httpServer *http.Server
	cfg        config.Config
}

func newApplication(srv *http.Server, cfg config.Config, _ *pgxpool.Pool) *Application {
	return &Application{httpServer: srv, cfg: cfg}
}

// newHTTPServer builds the *http.Server.
// The _ *pgxpool.Pool param keeps db.NewPool in the wire graph so pool.Close()
// is included in the cleanup chain, even though the pool isn't used here directly.
func newHTTPServer(cfg config.Config, router *gin.Engine) *http.Server {
	return &http.Server{
		Addr:    cfg.ServerAddress,
		Handler: router,
	}
}

// Start launches the HTTP server in a background goroutine.
func (a *Application) Start() {
	go func() {
		log.Printf("server listening on %s", a.cfg.ServerAddress)
		if err := a.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()
}

// Shutdown gracefully stops the HTTP server using the provided context.
func (a *Application) Shutdown(ctx context.Context) error {
	return a.httpServer.Shutdown(ctx)
}
