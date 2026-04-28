package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/sandoxlabs99/api/internal/api/handlers/auth"
	serviceauth "github.com/sandoxlabs99/api/internal/service/auth"
	"github.com/sandoxlabs99/api/internal/shared"
)

func RegisterAuthRoutes(r chi.Router, deps *shared.Dependencies) {
	authsvc := serviceauth.NewService(deps.Store.Users)
	handler := auth.NewHandler(deps.Logger, deps.Validate, authsvc)

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", handler.RegisterUser())
		r.Post("/login", handler.SigninUser())
	})
}
