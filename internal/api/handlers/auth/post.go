package auth

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	serviceauth "github.com/sandoxlabs99/api/internal/service/auth"
	"github.com/sandoxlabs99/api/internal/utils"
	"go.uber.org/zap"
)

type Handler struct {
	logger   *zap.SugaredLogger
	validate *validator.Validate
	service  *serviceauth.Service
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

func (h *Handler) RegisterUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var payload CreateUserRequest

		if err := utils.ValidateJSONReq(w, r, &payload); err != nil {
			message := "malformed payload"
			utils.BadRequestResponse(w, r, err.Error(), &message, h.logger)
			return
		}

		if err := h.validate.Struct(payload); err != nil {
			utils.BadRequestResponse(w, r, utils.FormatValidationErrors(err), nil, h.logger)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		created, err := h.service.RegisterUser(ctx, serviceauth.RegisterParam(payload))
		if err != nil {
			if errors.Is(err, utils.ErrDuplicateEmail) {
				utils.BadRequestResponse(w, r, utils.ErrDuplicateEmail.Error(), nil, h.logger)
				return
			}
			if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
				utils.BadRequestResponse(w, r, utils.ErrDuplicateEmail.Error(), nil, h.logger)
				return
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				utils.InternalServerError(w, r, err.Error(), h.logger)
				return
			}
		}

		responseUser := CreateUserResponse{
			PublicID:   created.PublicID,
			IsVerified: created.IsVerified,
			CreatedAt:  created.CreatedAt,
			UpdatedAt:  created.UpdatedAt,
		}

		if err := utils.JSONResponse(w, http.StatusCreated, responseUser); err != nil {
			utils.InternalServerError(w, r, err.Error(), h.logger)
			return
		}
	}
}

type SigninUserRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (h *Handler) SigninUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var payload SigninUserRequest
		if err := utils.ValidateJSONReq(w, r, &payload); err != nil {
			message := "malformed payload"
			utils.BadRequestResponse(w, r, err.Error(), &message, h.logger)
			return
		}

		if err := h.validate.Struct(payload); err != nil {
			utils.BadRequestResponse(w, r, utils.FormatValidationErrors(err), nil, h.logger)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		err := h.service.SigninUser(ctx, serviceauth.SigninParam(payload))
		if err != nil {
			if errors.Is(err, utils.ErrInvalidCredentials) {
				utils.UnAuthorizedErrorResponse(w, r, utils.ErrInvalidCredentials, h.logger)
				return
			}

			utils.InternalServerError(w, r, err.Error(), h.logger)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
