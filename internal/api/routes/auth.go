package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/sandoxlabs99/api/internal/api/handlers/auth"
	serviceauth "github.com/sandoxlabs99/api/internal/service/auth"
	"github.com/sandoxlabs99/api/internal/shared"
	"github.com/sandoxlabs99/api/internal/vars"
)

func RegisterAuthRoutes(r chi.Router, deps *shared.Dependencies, cfg *vars.Config) {
	authsvc := serviceauth.NewService(
		deps.Store.Users, deps.DB, deps.Hasher, deps.Mailer,
		deps.MailerWorker, serviceauth.Config{
			VerificationExp: cfg.MailCfg.VerificationExp,
			AppName:         cfg.AppName,
			Address:         cfg.ApiAddress,
		})
	handler := auth.NewHandler(deps.Logger, deps.Validate, authsvc)

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", handler.RegisterUser())
		r.Post("/login", handler.SigninUser())
		r.Route("/verify-email", func(r chi.Router) {
			r.Get("/activate", handler.VerifyEmail())
			r.Post("/resend", handler.ResendVerification())
		})
	})
}
