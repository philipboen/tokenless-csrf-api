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
			utils.BadRequestResponse(w, r, "missing token", nil, h.logger)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		err := h.service.VerifyEmail(ctx, token)
		var invalidMsg string = "invalid or expired token"
		if err != nil {
			switch {
			case errors.Is(err, utils.ErrInvalidToken):
				utils.BadRequestResponse(w, r, utils.ErrInvalidToken.Error(), &invalidMsg, h.logger)
			case errors.Is(err, utils.ErrTokenExpired):
				utils.BadRequestResponse(w, r, utils.ErrTokenExpired.Error(), &invalidMsg, h.logger)
			default:
				utils.InternalServerError(w, r, err.Error(), h.logger)
			}
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}
