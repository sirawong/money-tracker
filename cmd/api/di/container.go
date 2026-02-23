package di

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/siraphopw/money-tracker/internal/config"
	"github.com/siraphopw/money-tracker/pkg/logger"
)

// Application holds the wired-up dependencies for the running server.
type Application struct {
	httpServer *http.Server
	cfg        config.Config
}

func newApplication(srv *http.Server, cfg config.Config, _ *logger.Logger) *Application {
	return &Application{httpServer: srv, cfg: cfg}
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
