package middleware

import (
	"fmt"
	"net/http"

	"github.com/philipboen/tokenless-csrf-api/internal/utils"
	"go.uber.org/zap"
)

func RequireCSRFHeader(logger *zap.SugaredLogger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			csrfHeader := r.Header.Get("X-CSRF-Protection")

			if csrfHeader != "1" {
				utils.ForbiddenErrorResponse(w, r, utils.APIError{
					Err:     fmt.Errorf("missing or invalid X-CSRF-Protection header"),
					Message: utils.ErrForbidden.Error(),
				}, logger)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
