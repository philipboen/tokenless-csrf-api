package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/philipboen/tokenless-csrf-api/internal/utils"
	"go.uber.org/zap"
)

// ZapRecoverer is a custom middleware that recovers from panics,
// logs the stack trace cleanly as a single structured JSON entry,
// and returns a standard HTTP 500 JSON response.
func ZapRecoverer(logger *zap.SugaredLogger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rcv := recover(); rcv != nil {
					reqID := chiMiddleware.GetReqID(r.Context())

					// Capture the stack trace
					stack := debug.Stack()

					logger.Errorw("panic recovered",
						"request_id", reqID,
						"method", r.Method,
						"path", r.URL.Path,
						"error", fmt.Sprintf("%v", rcv),
						"stack_trace", string(stack),
					)

					utils.JSONResponse(w, http.StatusInternalServerError, map[string]string{
						"error": "something went wrong",
					})
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
