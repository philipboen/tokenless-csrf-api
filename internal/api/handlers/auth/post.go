package auth

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/philipboen/tokenless-csrf-api/internal/middleware"
	serviceauth "github.com/philipboen/tokenless-csrf-api/internal/service/auth"
	"github.com/philipboen/tokenless-csrf-api/internal/utils"
)

type CreateUserRequest struct {
	FirstName string `json:"firstName" validate:"required,alpha,min=2,max=35"`
	LastName  string `json:"lastName" validate:"required,alpha,min=2,max=35"`
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8,max=32"`
}

type CreateUserResponse struct {
	PublicID string `json:"id"`
	LastName string `json:"surname"`
}

func (h *Handler) RegisterUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var payload CreateUserRequest

		if err := utils.ValidateJSONReq(w, r, &payload); err != nil {
			utils.BadRequestResponse(w, r, utils.APIError{
				Err:     err,
				Message: "malformed payload",
			}, h.logger)
			return
		}

		if err := h.validate.Struct(payload); err != nil {
			utils.BadRequestResponse(w, r, utils.APIError{
				Err: err, Message: utils.FormatValidationErrors(err)}, h.logger)
			return
		}

		if !utils.IsSecurePassword(payload.Password) {
			utils.BadRequestResponse(w, r, utils.APIError{
				Err:     errors.New("weak password"),
				Message: "Password must contain a lowercase letter, an uppercase letter, a number and a special character",
			}, h.logger)
			return
		}

		// Temporary email guard to restrict registration only to specific emails
		// to prevent abuse and protect domain reputation.
		if !slices.Contains(h.allowedEmails, payload.Email) {
			utils.UnprocessableEntityResponse(w, r, utils.APIError{
				Err:     errors.New("email not allowed"),
				Message: "This email is not permitted for registration",
				Code:    utils.ErrCodeMailGuard,
			}, h.logger)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		created, err := h.authService.RegisterUser(ctx, serviceauth.RegisterParam{
			FirstName: payload.FirstName,
			LastName:  payload.LastName,
			Email:     payload.Email,
			Password:  payload.Password,
		})

		if err != nil {
			switch {
			case errors.Is(err, utils.ErrDuplicateEmail):
				utils.BadRequestResponse(w, r, utils.APIError{
					Err:  err,
					Code: utils.ErrCodeDuplicateEmail,
				}, h.logger)
			default:
				utils.InternalServerError(w, r, utils.APIError{Err: err}, h.logger)
			}
			return
		}

		if err := utils.JSONResponse(w, http.StatusCreated, CreateUserResponse{
			PublicID: created.PublicID,
			LastName: created.LastName,
		}); err != nil {
			utils.InternalServerError(w, r, utils.APIError{Err: err}, h.logger)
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
			utils.BadRequestResponse(w, r, utils.APIError{
				Err:     err,
				Message: "malformed payload",
			}, h.logger)
			return
		}

		if err := h.validate.Struct(payload); err != nil {
			utils.BadRequestResponse(w, r, utils.APIError{
				Err:     err,
				Message: utils.FormatValidationErrors(err),
			}, h.logger)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		session, err := h.authService.SigninUser(ctx, serviceauth.SigninParam{
			Email:     payload.Email,
			Password:  payload.Password,
			IPAddress: r.RemoteAddr,
			UserAgent: r.UserAgent(),
		})
		if err != nil {
			switch {
			case errors.Is(err, utils.ErrInvalidCredentials):
				utils.BadRequestResponse(w, r, utils.APIError{
					Err:     utils.ErrInvalidCredentials,
					Message: "Invalid email or password",
					Code:    utils.ErrCodeInvalidCredentials,
				}, h.logger)

			case errors.Is(err, utils.ErrEmailNotVerified):
				err := h.authService.ResendVerification(ctx, payload.Email)
				if err != nil {
					utils.InternalServerError(w, r, utils.APIError{Err: err}, h.logger)
					return
				}
				utils.UnAuthorizedErrorResponse(w, r, utils.APIError{
					Err:  utils.ErrEmailNotVerified,
					Code: utils.ErrCodeEmailNotVerified,
				}, h.logger)
			default:
				utils.InternalServerError(w, r, utils.APIError{Err: err}, h.logger)
			}
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "session",
			Value:    session.Token,
			Path:     "/",
			HttpOnly: true,
			Secure:   h.secureCookie,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   3600 * 24 * 7,
		})

		w.WriteHeader(http.StatusNoContent)
	}
}

type VerifyEmailRequest struct {
	Token string `json:"token" validate:"required"`
}

func (h *Handler) VerifyEmail() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var payload VerifyEmailRequest
		if err := utils.ValidateJSONReq(w, r, &payload); err != nil {
			utils.BadRequestResponse(w, r, utils.APIError{
				Err:     err,
				Message: "malformed payload",
			}, h.logger)
			return
		}

		if err := h.validate.Struct(payload); err != nil {
			utils.BadRequestResponse(w, r, utils.APIError{
				Err:     err,
				Message: utils.FormatValidationErrors(err),
				Code:    utils.ErrCodeInvalidToken,
			}, h.logger)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		session, err := h.authService.VerifyEmail(ctx, serviceauth.VerifyEmailParam{
			Token:     payload.Token,
			IpAddress: r.RemoteAddr,
			UserAgent: r.UserAgent(),
		})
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

		http.SetCookie(w, &http.Cookie{
			Name:     "session",
			Value:    session.Token,
			Path:     "/",
			HttpOnly: true,
			Secure:   h.secureCookie,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   3600 * 24 * 7,
		})

		w.WriteHeader(http.StatusOK)
	}
}

func (h *Handler) LogoutUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		sessionToken, ok := middleware.GetSessionTokenFromContext(ctx)
		if !ok {
			utils.InternalServerError(w, r, utils.APIError{
				Err: errors.New("failed to retrieve session token from context"),
			}, h.logger)
			return
		}

		if err := h.sessionService.InvalidateSession(ctx, sessionToken); err != nil {
			utils.InternalServerError(w, r, utils.APIError{Err: err}, h.logger)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "session",
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			Secure:   h.secureCookie,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   0,
		})

		w.WriteHeader(http.StatusNoContent)
	}
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

func (h *Handler) ForgotPassword() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var payload ForgotPasswordRequest
		if err := utils.ValidateJSONReq(w, r, &payload); err != nil {
			utils.BadRequestResponse(w, r, utils.APIError{
				Err:     err,
				Message: "malformed payload",
			}, h.logger)
			return
		}

		if err := h.validate.Struct(payload); err != nil {
			utils.BadRequestResponse(w, r, utils.APIError{
				Err:     err,
				Message: utils.FormatValidationErrors(err),
			}, h.logger)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		err := h.authService.ForgotPassword(ctx, payload.Email)
		if err != nil {
			utils.InternalServerError(w, r, utils.APIError{Err: err}, h.logger)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

type VerifyResetPasswordRequest struct {
	Token string `json:"token" validate:"required"`
}

func (h *Handler) VerifyResetPassword() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var payload VerifyResetPasswordRequest
		if err := utils.ValidateJSONReq(w, r, &payload); err != nil {
			utils.BadRequestResponse(w, r, utils.APIError{
				Err:     err,
				Message: "malformed payload",
			}, h.logger)
			return
		}

		if err := h.validate.Struct(payload); err != nil {
			utils.BadRequestResponse(w, r, utils.APIError{
				Err:     err,
				Message: utils.FormatValidationErrors(err),
				Code:    utils.ErrCodeInvalidToken,
			}, h.logger)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		err := h.authService.VerifyResetPasswordToken(ctx, payload.Token)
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

type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"newPassword" validate:"required,min=8,max=32"`
}

func (h *Handler) ResetPassword() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var payload ResetPasswordRequest
		if err := utils.ValidateJSONReq(w, r, &payload); err != nil {
			utils.BadRequestResponse(w, r, utils.APIError{
				Err:     err,
				Message: "malformed payload",
			}, h.logger)
			return
		}

		if err := h.validate.Struct(payload); err != nil {
			utils.BadRequestResponse(w, r, utils.APIError{
				Err:     err,
				Message: utils.FormatValidationErrors(err),
				Code:    utils.ErrCodeInvalidToken,
			}, h.logger)
			return
		}

		if !utils.IsSecurePassword(payload.NewPassword) {
			utils.BadRequestResponse(w, r, utils.APIError{
				Err:     errors.New("weak password"),
				Message: "Password must contain a lowercase letter, an uppercase letter, a number and a special character",
			}, h.logger)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		err := h.authService.ResetPassword(ctx, payload.Token, payload.NewPassword)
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

		w.WriteHeader(http.StatusNoContent)
	}
}
