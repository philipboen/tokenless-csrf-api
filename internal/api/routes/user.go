package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/sandoxlabs99/api/internal/api/handlers/user"
	"github.com/sandoxlabs99/api/internal/shared"
)

func RegisterUserRoutes(r chi.Router, deps *shared.Dependencies) {
	handler := user.NewHandler(deps)

	r.Route("/users", func(r chi.Router) {
		r.Post("/", handler.CreateUser())
	})
}
