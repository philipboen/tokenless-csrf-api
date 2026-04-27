package health

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"
)

type Handler struct {
	logger  *zap.SugaredLogger
	version string
}

func NewHandler(logger *zap.SugaredLogger, version string) *Handler {
	return &Handler{
		logger:  logger,
		version: version,
	}
}

type healthGetResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

func (h *Handler) Get() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		res := healthGetResponse{
			Status:  "ok",
			Version: h.version,
		}

		if err := json.NewEncoder(w).Encode(res); err != nil {
			h.logger.Errorw(
				"internal server error: health.Get()",
				"method", r.Method,
				"path", r.URL.Path,
				"error", err.Error(),
			)
		}
	}
}
