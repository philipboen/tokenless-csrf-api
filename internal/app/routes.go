package app

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/philipboen/tokenless-csrf-api/internal/api/routes"
	"github.com/philipboen/tokenless-csrf-api/internal/middleware"

	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

func (a *App) registerRoutes() {
	a.Router.Use(chiMiddleware.RequestID)
	a.Router.Use(chiMiddleware.RealIP)
	a.Router.Use(middleware.ZapLogger(a.Deps.Logger))
	a.Router.Use(middleware.ZapRecoverer(a.Deps.Logger))

	basePath := fmt.Sprintf("/api/%s", a.Config.ApiVersion)

	cop := http.NewCrossOriginProtection()

	if err := cop.AddTrustedOrigin(a.Config.WEB_URL); err != nil {
		a.Deps.Logger.Fatalf("failed to add trusted origin: %v", err)
	}

	a.Router.Route(basePath, func(r chi.Router) {
		routes.RegisterHealthRoutes(
			r, a.Deps,
			a.Config, a.TagVersion,
		)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AppRateLimiter(
				a.Config.AppRateLimiterCfg.Average,
				a.Config.AppRateLimiterCfg.Burst,
				a.Deps.Logger,
			))

			r.Use(cors.Handler(cors.Options{
				AllowedOrigins: []string{a.Config.WEB_URL},
				AllowedMethods: []string{
					"GET", "POST", "PUT",
					"PATCH", "DELETE", "OPTIONS",
				},
				AllowedHeaders: []string{
					"Accept", "Authorization",
					"Content-Type", "X-CSRF-Protection",
				},
				AllowCredentials: true,
				MaxAge:           300,
			}))

			r.Use(
				cop.Handler,
				middleware.RequireCSRFHeader(a.Deps.Logger),
			)

			routes.RegisterAuthRoutes(r, a.Deps, a.Config)
		})
	})
}
