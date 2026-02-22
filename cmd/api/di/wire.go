//go:build wireinject

package di

import (
	"github.com/google/wire"

	"github.com/siraphopw/money-tracker/config"
	dbpool "github.com/siraphopw/money-tracker/db"
	"github.com/siraphopw/money-tracker/internal/delivery"
	"github.com/siraphopw/money-tracker/pkg/token"
)

// NewApplication is the wire injector. Dependency graph:
//
//	cfgPath → config.Load → Config
//	  Config → db.NewPool  → (*pgxpool.Pool, cleanup:pool.Close)
//	  Config → newTokenMaker → *PasetoMaker → delivery.NewRouter → *gin.Engine
//	  Config + *gin.Engine + *pgxpool.Pool → newHTTPServer → *http.Server
//	  *http.Server + Config → newApplication → *Application
//
// Returned cleanup = pool.Close only; HTTP shutdown is via Application.Shutdown(ctx).
func NewApplication(cfgPath string) (*Application, func(), error) {
	wire.Build(
		config.Load,
		dbpool.NewPool,
		token.NewPasetoMaker,
		delivery.NewRouter,
		newHTTPServer,
		newApplication,
	)
	return nil, nil, nil
}
