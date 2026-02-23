package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/siraphopw/money-tracker/cmd/api/di"
	"github.com/siraphopw/money-tracker/pkg/logger"
)

func main() {
	logger.ProvideGlobalLogger()

	app, cleanup, err := di.NewApplication(".")
	if err != nil {
		logger.Error("cannot initialize application", err)
		os.Exit(1)
	}
	defer cleanup()

	logger.Info("application initialized, starting server...")
	app.Start()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.Shutdown(ctx); err != nil {
		logger.Error("shutdown error", err)
	}
}
