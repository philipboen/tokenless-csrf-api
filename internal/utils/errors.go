package utils

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

func BadRequestResponse(w http.ResponseWriter, r *http.Request, err string, logger *zap.SugaredLogger) {
	logger.Warnw(
		"bad request error",
		"method", r.Method,
		"path", r.URL.Path,
		"error", err,
	)
	writeJSONError(w, http.StatusBadRequest, err)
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

func FormatValidationErrors(err error) string {
	var errors []string
	for _, err := range err.(validator.ValidationErrors) {
		errors = append(errors, fmt.Sprintf("%s: %s", err.Field(), err.Tag()))
	}

	return "validation failed: " + strings.Join(errors, "; ")
}
