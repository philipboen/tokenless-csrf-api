package app

import (
	"fmt"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/philipboen/tokenless-csrf-api/internal/api/routes"
	"github.com/philipboen/tokenless-csrf-api/internal/middleware"

	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

func (a *App) registerRoutes() {
	// A good base middleware stack
	a.Router.Use(chiMiddleware.RequestID)
	a.Router.Use(chiMiddleware.RealIP)
	a.Router.Use(middleware.ZapLogger(a.Deps.Logger))
	a.Router.Use(middleware.ZapRecoverer(a.Deps.Logger))

	a.Router.Use(middleware.AppRateLimiter(
		a.Config.AppRateLimiterCfg.Average,
		a.Config.AppRateLimiterCfg.Burst,
		a.Deps.Logger,
	))

	a.Router.Use(
		middleware.FetchMetadataPolicy(a.Deps.Logger),
		middleware.OriginRefererPolicy(a.Config.WEB_URL, a.Deps.Logger),
	)
	a.Router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{a.Config.WEB_URL},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	a.Router.Use(middleware.ForcePreflight(a.Deps.Logger))

	basePath := fmt.Sprintf("/api/%s", a.Config.ApiVersion)

	a.Router.Route(basePath, func(r chi.Router) {
		routes.RegisterHealthRoutes(r, a.Deps, a.Config, a.TagVersion)
		routes.RegisterAuthRoutes(r, a.Deps, a.Config)
	})
}
