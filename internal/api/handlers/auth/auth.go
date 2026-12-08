package auth

import (
	"context"

	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"

	serviceauth "github.com/philipboen/tokenless-csrf-api/internal/service/auth"
)

type Handler struct {
	logger         *zap.SugaredLogger
	validate       *validator.Validate
	authService    AuthService
	sessionService SessionService
	allowedEmails  []string
	secureCookie   bool
}

func NewHandler(
	logger *zap.SugaredLogger,
	validate *validator.Validate,
	authService AuthService,
	sessionService SessionService,
	allowedEmails []string,
	secureCookie bool,
) *Handler {
	return &Handler{
		logger:         logger,
		validate:       validate,
		authService:    authService,
		sessionService: sessionService,
		allowedEmails:  allowedEmails,
		secureCookie:   secureCookie,
	}
}

type AuthService interface {
	RegisterUser(ctx context.Context, payload serviceauth.RegisterParam) (*serviceauth.RegisterArgs, error)
	SigninUser(ctx context.Context, payload serviceauth.SigninParam) (*serviceauth.SessionToken, error)
	ResendVerification(ctx context.Context, email string) error
	VerifyEmail(ctx context.Context, payload serviceauth.VerifyEmailParam) (*serviceauth.SessionToken, error)
	GetCurrentUser(ctx context.Context, userId int64) (*serviceauth.GetCurrentUserArgs, error)
	ForgotPassword(ctx context.Context, email string) error
	VerifyResetPasswordToken(ctx context.Context, token string) error
	ResetPassword(ctx context.Context, token, newPassword string) error
}

type SessionService interface {
	InvalidateSession(ctx context.Context, token string) error
}
