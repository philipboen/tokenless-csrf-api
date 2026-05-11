package middleware

import (
	"context"
	"fmt"
	"net/http"

	"github.com/philipboen/tokenless-csrf-api/internal/utils"
	"go.uber.org/zap"
)

type SessionService interface {
	ValidateSession(ctx context.Context, token string) (userId int64, err error)
}

type SessionAuth struct {
	service SessionService
	logger  *zap.SugaredLogger
}

func NewSessionAuth(service SessionService, logger *zap.SugaredLogger) *SessionAuth {
	return &SessionAuth{
		service: service,
		logger:  logger,
	}
}

type contextKey string

const ContextKeyUserID = contextKey("userId")

type sessionContextKey string

const ContextKeySessionToken = sessionContextKey("sessionToken")

func (s *SessionAuth) SessionAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil || cookie.Value == "" {
			utils.UnAuthorizedErrorResponse(w, r, utils.APIError{
				Err:     fmt.Errorf("missing or invalid session cookie"),
				Message: utils.ErrUnauthorized.Error(),
				Code:    utils.ErrCodeSessionInvalid,
			}, s.logger)
			return
		}

		userId, err := s.service.ValidateSession(r.Context(), cookie.Value)
		if err != nil {
			utils.UnAuthorizedErrorResponse(w, r, utils.APIError{
				Err:     err,
				Message: utils.ErrUnauthorized.Error(),
				Code:    utils.ErrCodeSessionInvalid,
			}, s.logger)
			return
		}

		r1 := r.WithContext(context.WithValue(r.Context(), ContextKeyUserID, userId))
		newReq := r1.WithContext(context.WithValue(r1.Context(), ContextKeySessionToken, cookie.Value))
		next.ServeHTTP(w, newReq)
	})
}

func GetUserIDFromContext(ctx context.Context) (int64, bool) {
	userId, ok := ctx.Value(ContextKeyUserID).(int64)
	return userId, ok
}

func GetSessionTokenFromContext(ctx context.Context) (string, bool) {
	token, ok := ctx.Value(ContextKeySessionToken).(string)
	return token, ok
}
