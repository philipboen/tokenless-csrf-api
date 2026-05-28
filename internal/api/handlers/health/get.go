package health

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/philipboen/tokenless-csrf-api/internal/utils"
	"go.uber.org/zap"
)

type Pool interface {
	Ping(ctx context.Context) error
}

type Handler struct {
	logger *zap.SugaredLogger
	env,
	version,
	tagVersion string
	db Pool
}

func NewHandler(logger *zap.SugaredLogger, version string, env string, tagVersion string, db Pool) *Handler {
	return &Handler{
		logger:     logger,
		version:    version,
		env:        env,
		tagVersion: tagVersion,
		db:         db,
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

func (h *Handler) Live() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}
}

func (h *Handler) Ready() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), utils.QueryTimeoutDuration)
		defer cancel()

		if err := h.db.Ping(ctx); err != nil {
			utils.ServiceUnavailableResponse(w, r, utils.APIError{
				Err: utils.ErrDBNotReady,
			}, h.logger)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}
}
