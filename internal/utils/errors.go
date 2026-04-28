package utils

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

func BadRequestResponse(w http.ResponseWriter, r *http.Request, err string, customMsg *string, logger *zap.SugaredLogger) {
	logger.Warnw(
		"bad request error",
		"method", r.Method,
		"path", r.URL.Path,
		"error", err,
	)
	message := err
	if customMsg != nil {
		message = *customMsg
	}

	writeJSONError(w, http.StatusBadRequest, message)
}

func InternalServerError(w http.ResponseWriter, r *http.Request, err string, logger *zap.SugaredLogger) {
	logger.Errorw(
		"internal server error",
		"method", r.Method,
		"path", r.URL.Path,
		"error", err,
	)
	writeJSONError(w, http.StatusInternalServerError, "something went wrong")
}

func UnAuthorizedErrorResponse(w http.ResponseWriter, r *http.Request, err error, logger *zap.SugaredLogger) {
	logger.Warnw(
		"unauthorized error",
		"method", r.Method,
		"path", r.URL.Path,
		"error", err.Error(),
	)

	writeJSONError(w, http.StatusUnauthorized, err.Error())
}

func FormatValidationErrors(err error) string {
	var errors []string
	for _, err := range err.(validator.ValidationErrors) {
		errors = append(errors, fmt.Sprintf("%s: %s", err.Field(), err.Tag()))
	}

	return "validation failed: " + strings.Join(errors, "; ")
}
