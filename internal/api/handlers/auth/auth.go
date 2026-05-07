package auth

import (
	"context"

	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"

	serviceauth "github.com/sandoxlabs99/api/internal/service/auth"
)

type Handler struct {
	logger   *zap.SugaredLogger
	validate *validator.Validate
	service  AuthService
}

func NewHandler(
	logger *zap.SugaredLogger,
	validate *validator.Validate,
	service *serviceauth.Service,
) *Handler {
	return &Handler{
		logger:   logger,
		validate: validate,
		service:  service,
	}
}

type AuthService interface {
	RegisterUser(ctx context.Context, payload serviceauth.RegisterParam) (*serviceauth.RegisterArgs, error)
	SigninUser(ctx context.Context, payload serviceauth.SigninParam) (*serviceauth.SessionToken, error)
	ResendVerification(ctx context.Context, email string) error
	VerifyEmail(ctx context.Context, payload serviceauth.VerifyEmailParam) (*serviceauth.SessionToken, error)
	GetCurrentUser(ctx context.Context, userId int64) (*serviceauth.GetCurrentUserArgs, error)
}
