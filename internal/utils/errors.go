package utils

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

type APIError struct {
	Err     error
	Message string
	Code    string
}

func FormatValidationErrors(err error) string {
	var errors []string
	for _, err := range err.(validator.ValidationErrors) {
		errors = append(errors, fmt.Sprintf("%s: %s", err.Field(), err.Tag()))
	}

	return "validation failed: " + strings.Join(errors, "; ")
}

func BadRequestResponse(w http.ResponseWriter, r *http.Request, apiErr APIError, logger *zap.SugaredLogger) {
	reqID := middleware.GetReqID(r.Context())
	logger.Warnw(
		"bad request error",
		"method", r.Method,
		"path", r.URL.Path,
		"request_id", reqID,
		"error", apiErr.Err.Error(),
	)

	message := apiErr.Err.Error()
	if apiErr.Message != "" {
		message = apiErr.Message
	}

	code := ErrCodeBadRequest
	if apiErr.Code != "" {
		code = apiErr.Code
	}

	writeJSONError(w, http.StatusBadRequest, code, message)
}

func InternalServerError(w http.ResponseWriter, r *http.Request, apiErr APIError, logger *zap.SugaredLogger) {
	reqID := middleware.GetReqID(r.Context())
	logger.Errorw(
		"internal server error",
		"method", r.Method,
		"path", r.URL.Path,
		"request_id", reqID,
		"error", apiErr.Err.Error(),
	)
	writeJSONError(w, http.StatusInternalServerError, ErrCodeInternalServerError, "something went wrong")
}

func UnAuthorizedErrorResponse(w http.ResponseWriter, r *http.Request, apiErr APIError, logger *zap.SugaredLogger) {
	reqID := middleware.GetReqID(r.Context())
	logger.Warnw(
		"unauthorized error",
		"method", r.Method,
		"path", r.URL.Path,
		"request_id", reqID,
		"error", apiErr.Err.Error(),
	)

	message := apiErr.Err.Error()
	if apiErr.Message != "" {
		message = apiErr.Message
	}

	code := ErrCodeUnauthorized
	if apiErr.Code != "" {
		code = apiErr.Code
	}

	writeJSONError(w, http.StatusUnauthorized, code, message)
}

func ForbiddenErrorResponse(w http.ResponseWriter, r *http.Request, apiErr APIError, logger *zap.SugaredLogger) {
	reqID := middleware.GetReqID(r.Context())
	logger.Warnw(
		"forbidden error",
		"method", r.Method,
		"path", r.URL.Path,
		"request_id", reqID,
		"error", apiErr.Err.Error(),
	)

	message := apiErr.Err.Error()
	if apiErr.Message != "" {
		message = apiErr.Message
	}

	code := ErrCodeForbidden
	if apiErr.Code != "" {
		code = apiErr.Code
	}

	writeJSONError(w, http.StatusForbidden, code, message)
}

func TooManyRequestsResponse(w http.ResponseWriter, r *http.Request, apiErr APIError, retryAfter int, logger *zap.SugaredLogger) {
	reqID := middleware.GetReqID(r.Context())
	logger.Warnw(
		"too many requests error",
		"method", r.Method,
		"path", r.URL.Path,
		"request_id", reqID,
		"error", apiErr.Err.Error(),
	)

	message := apiErr.Err.Error()
	if apiErr.Message != "" {
		message = apiErr.Message
	}

	code := ErrCodeTooManyRequests
	if apiErr.Code != "" {
		code = apiErr.Code
	}

	w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfter))
	writeJSONError(w, http.StatusTooManyRequests, code, message)
}

func ServiceUnavailableResponse(w http.ResponseWriter, r *http.Request, apiErr APIError, logger *zap.SugaredLogger) {
	reqID := middleware.GetReqID(r.Context())
	logger.Errorw(
		"service unavailable error",
		"method", r.Method,
		"path", r.URL.Path,
		"request_id", reqID,
		"error", apiErr.Err.Error(),
	)

	message := apiErr.Err.Error()
	if apiErr.Message != "" {
		message = apiErr.Message
	}

	code := ErrCodeServiceUnavailable
	if apiErr.Code != "" {
		code = apiErr.Code
	}

	writeJSONError(w, http.StatusServiceUnavailable, code, message)
}

func UnprocessableEntityResponse(w http.ResponseWriter, r *http.Request, apiErr APIError, logger *zap.SugaredLogger) {
	reqID := middleware.GetReqID(r.Context())
	logger.Warnw(
		"unprocessable entity error",
		"method", r.Method,
		"path", r.URL.Path,
		"request_id", reqID,
		"error", apiErr.Err.Error(),
	)

	message := apiErr.Err.Error()
	if apiErr.Message != "" {
		message = apiErr.Message
	}

	code := ErrCodeUnprocessableEntity
	if apiErr.Code != "" {
		code = apiErr.Code
	}

	writeJSONError(w, http.StatusUnprocessableEntity, code, message)
}
