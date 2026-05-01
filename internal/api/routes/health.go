package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/sandoxlabs99/api/internal/api/handlers/health"
	"github.com/sandoxlabs99/api/internal/shared"
	"github.com/sandoxlabs99/api/internal/vars"
)

func RegisterHealthRoutes(r chi.Router, deps *shared.Dependencies, cfg *vars.Config, tagVersion string) {
	handler := health.NewHandler(deps.Logger, cfg.ApiVersion, cfg.AppEnv, tagVersion)

	r.Route("/health", func(r chi.Router) {
		r.Get("/", handler.Get())
	})
}
