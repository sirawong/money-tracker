//go:build wireinject

package di

import (
	"github.com/google/wire"

	internalDi "github.com/siraphopw/money-tracker/internal/di"
	pkgDi "github.com/siraphopw/money-tracker/pkg/di"
)

// NewApplication is the wire injector. Dependency graph:
//
//	cfgPath → config.ProvideConfig → Config
//	  Config → db.ProvidePool  → (*pgxpool.Pool, cleanup:pool.Close)
//	  *pgxpool.Pool → newQueries → *db.Queries
//	  *db.Queries → postgres.ProvideUserRepo → domain.UserRepository
//	  domain.UserRepository + *PasetoMaker + Config → auth.ProvideUsecase → *auth.Usecase
//	  *auth.Usecase → handler.ProvideAuthHandler → *handler.AuthHandler
//	  Config → token.ProvidePasetoMaker → *PasetoMaker
//	  *PasetoMaker + *AuthHandler → delivery.ProvideRouter → *gin.Engine
//	  Config + *gin.Engine → newHTTPServer → *http.Server
//	  *http.Server + Config → newApplication → *Application
func NewApplication(cfgPath string) (*Application, func(), error) {
	wire.Build(
		internalDi.InternalSet,
		pkgDi.PkgSet,
		newApplication,
	)
	return nil, nil, nil
}
