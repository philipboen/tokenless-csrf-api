package middleware

import (
	"net/http"

	"github.com/philipboen/tokenless-csrf-api/internal/ratelimiter"
	"github.com/philipboen/tokenless-csrf-api/internal/utils"
	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

func AuthRateLimiter(limiter ratelimiter.RateLimiter, logger *zap.SugaredLogger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allowed, err := limiter.Allow(r.Context(), r.RemoteAddr)
			if err != nil {
				utils.InternalServerError(w, r, utils.APIError{
					Err: err,
				}, logger)
				return
			}

			if !allowed {
				utils.TooManyRequestsResponse(w, r, utils.APIError{
					Err:     utils.ErrTooManyRequests,
					Message: "Rate limit exceeded. Please try again later.",
					Code:    utils.ErrCodeTooManyRequests,
				}, 300, logger)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func AppRateLimiter(average rate.Limit, burst int, logger *zap.SugaredLogger) func(http.Handler) http.Handler {
	limiter := rate.NewLimiter(average, burst)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allowed := limiter.Allow()
			if !allowed {
				utils.TooManyRequestsResponse(w, r, utils.APIError{
					Err:     utils.ErrTooManyRequests,
					Message: "Rate limit exceeded. Please try again later.",
					Code:    utils.ErrCodeTooManyRequests,
				}, 5, logger)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
