package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/sandoxlabs99/api/internal/middleware"
	"github.com/sandoxlabs99/api/internal/utils"
)

type GetCurrentUserResponse struct {
	ID        string `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
}

func (h *Handler) GetCurrentUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId, ok := middleware.GetUserIDFromContext(r.Context())
		if !ok {
			utils.InternalServerError(w, r, utils.APIError{
				Err: errors.New("Failed to retrieve user from context"),
			}, h.logger)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		user, err := h.service.GetCurrentUser(ctx, userId)
		if err != nil {
			utils.InternalServerError(w, r, utils.APIError{
				Err: err,
			}, h.logger)
			return
		}

		if err := utils.JSONResponse(w, http.StatusOK, GetCurrentUserResponse{
			ID:        user.PublicID,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Email:     user.Email,
		}); err != nil {
			utils.InternalServerError(w, r, utils.APIError{
				Err: err,
			}, h.logger)
			return
		}
	}
}
