package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/sandoxlabs99/api/internal/api/handlers/health"
)

func RegisterHealthRoutes(r chi.Router) {
	r.Route("/health", func(r chi.Router) {
		r.Get("/", health.Get())
	})
}
