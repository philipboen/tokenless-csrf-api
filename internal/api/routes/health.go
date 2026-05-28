package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/philipboen/tokenless-csrf-api/internal/api/handlers/health"
	"github.com/philipboen/tokenless-csrf-api/internal/shared"
	"github.com/philipboen/tokenless-csrf-api/internal/vars"
)

func RegisterHealthRoutes(r chi.Router, deps *shared.Dependencies, cfg *vars.Config, tagVersion string) {
	handler := health.NewHandler(deps.Logger, cfg.ApiVersion, cfg.AppEnv, tagVersion, deps.DB)

	r.Route("/health", func(r chi.Router) {
		r.Get("/", handler.Get())
		r.Get("/live", handler.Live())
		r.Get("/ready", handler.Ready())
	})
}
