package user

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	gonanoid "github.com/matoous/go-nanoid/v2"
	"github.com/sandoxlabs99/api/internal/shared"
	"github.com/sandoxlabs99/api/internal/store/users"
	"github.com/sandoxlabs99/api/internal/utils"
)

type Handler struct {
	deps *shared.Dependencies
}

func NewHandler(deps *shared.Dependencies) *Handler {
	return &Handler{
		deps: deps,
	}
}

type CreateUserRequest struct {
	FirstName string `json:"firstName" validate:"required"`
	LastName  string `json:"lastName" validate:"required"`
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=3,max=72"`
}

type CreateUserResponse struct {
	PublicID   string    `json:"id"`
	IsVerified bool      `json:"isVerified"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

func (h *Handler) CreateUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var payload CreateUserRequest

		if err := utils.ValidateJSONReq(w, r, &payload); err != nil {
			utils.BadRequestResponse(w, r, err.Error(), h.deps.Logger)
			return
		}

		if err := h.deps.Validate.Struct(payload); err != nil {
			utils.BadRequestResponse(w, r, utils.FormatValidationErrors(err), h.deps.Logger)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		_, err := h.deps.Store.Users.GetUserByEmail(ctx, payload.Email)
		if err == nil {
			utils.BadRequestResponse(w, r, utils.ErrDuplicateEmail, h.deps.Logger)
			return
		}

		if !errors.Is(err, pgx.ErrNoRows) {
			utils.InternalServerError(w, r, err.Error(), h.deps.Logger)
			return
		}

		publicID, err := gonanoid.New()
		if err != nil {
			utils.BadRequestResponse(w, r, err.Error(), h.deps.Logger)
			return
		}

		var params = users.CreateUserParams{
			PublicID:  publicID,
			FirstName: payload.FirstName,
			LastName:  payload.LastName,
			Email:     payload.Email,
			Password:  []byte(payload.Password),
		}

		dbUser, err := h.deps.Store.Users.CreateUser(ctx, params)
		if err != nil {
			if pgErr, ok := err.(*pgconn.PgError); ok {
				// duplicate user creation error
				if pgErr.Code == "23505" {
					utils.BadRequestResponse(w, r, utils.ErrDuplicateEmail, h.deps.Logger)
					return
				}
			}
			utils.InternalServerError(w, r, err.Error(), h.deps.Logger)
			return
		}

		responseUser := CreateUserResponse{
			PublicID:   dbUser.PublicID,
			IsVerified: dbUser.IsVerified,
			CreatedAt:  dbUser.CreatedAt,
			UpdatedAt:  dbUser.UpdatedAt,
		}

		if err := utils.JSONResponse(w, http.StatusCreated, responseUser); err != nil {
			utils.InternalServerError(w, r, err.Error(), h.deps.Logger)
			return
		}
	}
}
