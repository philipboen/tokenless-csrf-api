package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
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
	Password  string `json:"password" validate:"required,min=8,max=72"`
}

type CreateUserResponse struct {
	PublicID string `json:"id"`
	LastName string `json:"surname"`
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

		created, err := h.service.RegisterUser(ctx, serviceauth.RegisterParam{
			FirstName: payload.FirstName,
			LastName:  payload.LastName,
			Email:     payload.Email,
			Password:  payload.Password,
		})

		if err != nil {
			switch {
			case errors.Is(err, utils.ErrDuplicateEmail):
				utils.BadRequestResponse(w, r, err.Error(), nil, h.logger)
			default:
				utils.InternalServerError(w, r, err.Error(), h.logger)
			}
			return
		}

		if err := utils.JSONResponse(w, http.StatusCreated, CreateUserResponse{
			PublicID: created.PublicID,
			LastName: created.LastName,
		}); err != nil {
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

		err := h.service.SigninUser(ctx, serviceauth.SigninParam{
			Email:    payload.Email,
			Password: payload.Password,
		})
		if err != nil {
			switch {
			case errors.Is(err, utils.ErrInvalidCredentials):
				utils.BadRequestResponse(w, r, utils.ErrInvalidCredentials.Error(), nil, h.logger)

			case errors.Is(err, utils.ErrEmailNotVerified):
				utils.BadRequestResponse(w, r, utils.ErrEmailNotVerified.Error(), nil, h.logger)

			default:
				utils.InternalServerError(w, r, err.Error(), h.logger)
			}
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

type ResendVerificationRequest struct {
	Email string `json:"email" validate:"required,email"`
}

func (h *Handler) ResendVerification() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var payload ResendVerificationRequest

		if err := utils.ValidateJSONReq(w, r, &payload); err != nil {
			utils.BadRequestResponse(w, r, err.Error(), nil, h.logger)
			return
		}

		if err := h.validate.Struct(payload); err != nil {
			utils.BadRequestResponse(w, r, utils.FormatValidationErrors(err), nil, h.logger)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		err := h.service.ResendVerification(ctx, payload.Email)
		if err != nil {
			utils.InternalServerError(w, r, err.Error(), h.logger)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}
