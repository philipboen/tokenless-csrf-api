package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/philipboen/tokenless-csrf-api/internal/api/handlers/auth"
	"github.com/philipboen/tokenless-csrf-api/internal/middleware"
	serviceAuth "github.com/philipboen/tokenless-csrf-api/internal/service/auth"
	serviceSession "github.com/philipboen/tokenless-csrf-api/internal/service/session"
	"github.com/philipboen/tokenless-csrf-api/internal/shared"
	"github.com/philipboen/tokenless-csrf-api/internal/vars"
)

func RegisterAuthRoutes(r chi.Router, deps *shared.Dependencies, cfg *vars.Config) {
	authsvc := serviceAuth.NewService(
		deps.Store, deps.Hasher, deps.Mailer,
		deps.MailerWorker, serviceAuth.Config{
			VerificationURL:           cfg.MailCfg.Verification_URL,
			VerificationExp:           cfg.MailCfg.VerificationExp,
			VerificationExpFormatted:  cfg.MailCfg.VerificationExpFormatted,
			ResetPasswordURL:          cfg.MailCfg.ResetPasswordURL,
			ResetPasswordExp:          cfg.MailCfg.ResetPasswordExp,
			ResetPasswordExpFormatted: cfg.MailCfg.ResetPasswordExpFormatted,
		},
	)

	sessionSvc := serviceSession.NewService(deps.Store)
	sessionAuth := middleware.NewSessionAuth(sessionSvc, deps.Logger)
	handler := auth.NewHandler(deps.Logger, deps.Validate, authsvc, sessionSvc, cfg.AllowedEmails, cfg.SecureCookie)

	r.Route("/auth", func(r chi.Router) {
		r.Use(middleware.AuthRateLimiter(deps.RateLimiter, deps.Logger))
		r.Post("/register", handler.RegisterUser())
		r.Post("/login", handler.SigninUser())
		r.Route("/verify-email", func(r chi.Router) {
			r.Post("/activate", handler.VerifyEmail())
		})
		r.Route("/forgot-password", func(r chi.Router) {
			r.Post("/", handler.ForgotPassword())
			r.Post("/verify", handler.VerifyResetPassword())
			r.Post("/reset", handler.ResetPassword())
		})

		r.Group(func(r chi.Router) {
			r.Use(sessionAuth.SessionAuthentication)
			r.Get("/me", handler.GetCurrentUser())
			r.Post("/logout", handler.LogoutUser())
		})
	})
}
