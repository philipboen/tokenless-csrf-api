package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/sandoxlabs99/api/internal/api/handlers/health"
	"github.com/sandoxlabs99/api/internal/shared"
)

func RegisterHealthRoutes(r chi.Router, deps *shared.Dependencies, version string) {
	handler := health.NewHandler(deps.Logger, version)

	r.Route("/health", func(r chi.Router) {
		r.Get("/", handler.Get())
	})
}
