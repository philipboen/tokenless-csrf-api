package middleware

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/philipboen/tokenless-csrf-api/internal/utils"
	"go.uber.org/zap"
)

func FetchMetadataPolicy(logger *zap.SugaredLogger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			site := r.Header.Get("Sec-Fetch-Site")

			switch site {
			case "same-origin", "same-site":
				next.ServeHTTP(w, r)
				return
			case "cross-site":
				utils.ForbiddenErrorResponse(w, r, utils.APIError{
					Err:     fmt.Errorf("cross-site requests not allowed"),
					Message: utils.ErrForbidden.Error(),
				}, logger)
				return

			default:
				utils.ForbiddenErrorResponse(w, r, utils.APIError{
					Err:     fmt.Errorf("missing or invalid Sec-Fetch-Site header"),
					Message: utils.ErrForbidden.Error(),
				}, logger)
				return
			}
		})
	}
}

func OriginRefererPolicy(
	allowedOrigin string,
	logger *zap.SugaredLogger,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			origin := r.Header.Get("Origin")
			referer := r.Header.Get("Referer")

			if origin != "" {
				if origin != allowedOrigin {
					utils.ForbiddenErrorResponse(w, r, utils.APIError{
						Err:     fmt.Errorf("origin %s not allowed", origin),
						Message: utils.ErrForbidden.Error(),
					}, logger)
					return
				}
			} else if referer != "" {
				parsed, err := url.Parse(referer)
				if err != nil || parsed.Host == "" {
					utils.ForbiddenErrorResponse(w, r, utils.APIError{
						Err:     fmt.Errorf("invalid referer"),
						Message: utils.ErrForbidden.Error(),
					}, logger)
					return
				}
				refererOrigin := parsed.Scheme + "://" + parsed.Host
				if refererOrigin != allowedOrigin {
					utils.ForbiddenErrorResponse(w, r, utils.APIError{
						Err:     fmt.Errorf("referer origin %s not allowed", refererOrigin),
						Message: utils.ErrForbidden.Error(),
					}, logger)
					return
				}
			} else {
				utils.ForbiddenErrorResponse(w, r, utils.APIError{
					Err:     fmt.Errorf("missing origin and referer headers"),
					Message: utils.ErrForbidden.Error(),
				}, logger)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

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
