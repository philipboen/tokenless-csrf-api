package health

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

type Handler struct {
	logger *zap.SugaredLogger
	env,
	version,
	tagVersion string
}

func NewHandler(logger *zap.SugaredLogger, version string, env string, tagVersion string) *Handler {
	return &Handler{
		logger:     logger,
		version:    version,
		env:        env,
		tagVersion: tagVersion,
	}
}

type healthGetResponse struct {
	Status     string `json:"status"`
	Version    string `json:"version"`
	AppEnv     string `json:"env"`
	TagVersion string `json:"tag_version"`
}

func (h *Handler) Get() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		res := healthGetResponse{
			Status:     "ok",
			AppEnv:     h.env,
			Version:    h.version,
			TagVersion: h.tagVersion,
		}

		reqID := middleware.GetReqID(r.Context())

		if err := json.NewEncoder(w).Encode(res); err != nil {
			h.logger.Errorw(
				"internal server error: health.Get()",
				"method", r.Method,
				"path", r.URL.Path,
				"request_id", reqID,
				"error", err.Error(),
			)
		}
	}
}
