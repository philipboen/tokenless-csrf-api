package middleware

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/sandoxlabs99/api/internal/utils"
	"go.uber.org/zap"
)

func FetchMetadataPolicy(logger *zap.SugaredLogger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			site := r.Header.Get("Sec-Fetch-Site")
			mode := r.Header.Get("Sec-Fetch-Mode")
			dest := r.Header.Get("Sec-Fetch-Dest")

			if site == "" {
				if strings.HasPrefix(r.URL.Path, "/api/") {
					utils.ForbiddenErrorResponse(w, r, utils.APIError{
						Err:     fmt.Errorf("missing Sec-Fetch-Site header"),
						Message: utils.ErrForbidden.Error(),
					}, logger)
					return
				}
				next.ServeHTTP(w, r)
				return
			}

			if site == "same-origin" || site == "same-site" || site == "none" {
				next.ServeHTTP(w, r)
				return
			}

			if site == "cross-site" {
				if strings.HasPrefix(r.URL.Path, "/api/") {
					utils.ForbiddenErrorResponse(w, r, utils.APIError{
						Err:     fmt.Errorf("cross-site requests not allowed"),
						Message: utils.ErrForbidden.Error(),
					}, logger)
					return
				}

				if mode == "navigate" && dest == "document" && r.Method == http.MethodGet {
					next.ServeHTTP(w, r)
					return
				}

				utils.ForbiddenErrorResponse(w, r, utils.APIError{
					Err:     fmt.Errorf("cross-site requests not allowed"),
					Message: utils.ErrForbidden.Error(),
				}, logger)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func OriginRefererPolicy(allowedOrigin string, logger *zap.SugaredLogger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
				if err != nil {
					utils.ForbiddenErrorResponse(w, r, utils.APIError{
						Err:     fmt.Errorf("invalid referer"),
						Message: utils.ErrForbidden.Error(),
					}, logger)
					return
				}
				base := parsed.Scheme + "://" + parsed.Host
				if base != allowedOrigin {
					utils.ForbiddenErrorResponse(w, r, utils.APIError{
						Err:     fmt.Errorf("referer %s not allowed", referer),
						Message: utils.ErrForbidden.Error(),
					}, logger)
					return
				}
			}
			if origin == "" && referer == "" {
				if strings.HasPrefix(r.URL.Path, "/api/") {
					utils.ForbiddenErrorResponse(w, r, utils.APIError{
						Err:     fmt.Errorf("missing origin or referer"),
						Message: utils.ErrForbidden.Error(),
					}, logger)
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

func ForcePreflight(logger *zap.SugaredLogger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost ||
				r.Method == http.MethodPut ||
				r.Method == http.MethodDelete {
				ct := r.Header.Get("Content-Type")
				if !strings.HasPrefix(ct, "application/json") {
					utils.ForbiddenErrorResponse(w, r, utils.APIError{
						Err:     fmt.Errorf("unsupported media type"),
						Message: utils.ErrForbidden.Error(),
					}, logger)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
