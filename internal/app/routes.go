package app

import (
	"fmt"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/sandoxlabs99/api/internal/api/routes"
	"github.com/sandoxlabs99/api/internal/middleware"
)

func (a *App) registerRoutes() {
	// A good base middleware stack
	a.Router.Use(chiMiddleware.RequestID)
	a.Router.Use(chiMiddleware.RealIP)
	a.Router.Use(middleware.ZapLogger(a.Deps.Logger))
	a.Router.Use(middleware.ZapRecoverer(a.Deps.Logger))

	basePath := fmt.Sprintf("/api/%s", a.Config.ApiVersion)

	a.Router.Route(basePath, func(r chi.Router) {
		routes.RegisterHealthRoutes(r, a.Deps, a.Config, a.TagVersion)
		routes.RegisterAuthRoutes(r, a.Deps, a.Config)
	})
}
