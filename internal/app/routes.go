package app

import (
	"fmt"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/sandoxlabs99/api/internal/api/routes"
)

func (a *App) registerRoutes() {
	// A good base middleware stack
	a.Router.Use(middleware.RequestID)
	a.Router.Use(middleware.RealIP)
	a.Router.Use(middleware.Logger)
	a.Router.Use(middleware.Recoverer)

	basePath := fmt.Sprintf("/api/%s", a.Config.ApiVersion)

	a.Router.Route(basePath, func(r chi.Router) {
		routes.RegisterHealthRoutes(r, a.Deps, a.Config, a.TagVersion)
		routes.RegisterAuthRoutes(r, a.Deps, a.Config)
	})
}
