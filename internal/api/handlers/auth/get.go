package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/sandoxlabs99/api/internal/utils"
)

func (h *Handler) VerifyEmail() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		if token == "" {
			utils.BadRequestResponse(w, r, utils.APIError{Err: errors.New("missing token")}, h.logger)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		err := h.service.VerifyEmail(ctx, token)
		if err != nil {
			switch {
			case errors.Is(err, utils.ErrInvalidToken):
				utils.BadRequestResponse(w, r, utils.APIError{
					Err:     utils.ErrInvalidToken,
					Message: "invalid or expired token",
					Code:    utils.ErrCodeInvalidToken,
				}, h.logger)
			case errors.Is(err, utils.ErrTokenExpired):
				utils.BadRequestResponse(w, r, utils.APIError{
					Err:     utils.ErrTokenExpired,
					Message: "invalid or expired token",
					Code:    utils.ErrCodeInvalidToken,
				}, h.logger)
			default:
				utils.InternalServerError(w, r, utils.APIError{Err: err}, h.logger)
			}
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}
