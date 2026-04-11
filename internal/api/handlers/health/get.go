package health

import (
	"encoding/json"
	"net/http"

	"github.com/sandoxlabs99/api/internal/shared"
)

type Handler struct {
	deps    *shared.Dependencies
	version string
}

func NewHandler(deps *shared.Dependencies, version string) *Handler {
	return &Handler{
		deps:    deps,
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
			h.deps.Logger.Errorw(
				"internal server error: health.Get()",
				"method", r.Method,
				"path", r.URL.Path,
				"error", err.Error(),
			)
		}
	}
}
