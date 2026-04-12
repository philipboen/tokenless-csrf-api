package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/sandoxlabs99/api/internal/api/routes"
	"github.com/sandoxlabs99/api/internal/shared"
	"github.com/sandoxlabs99/api/internal/vars"
	"go.uber.org/zap"
)

type App struct {
	Router  *chi.Mux
	Deps    *shared.Dependencies
	Version string
	Config  *vars.Config
}

func New(version string) *App {
	logger := zap.Must(zap.NewProduction()).Sugar()
	defer logger.Sync()

	cfg, err := vars.Load()
	if err != nil {
		logger.Fatalf("invalid configuration: %v", err)
	}

	deps := &shared.Dependencies{
		Logger: logger,
	}

	r := chi.NewRouter()

	app := &App{
		Router:  r,
		Deps:    deps,
		Version: version,
		Config:  cfg,
	}

	app.registerRoutes()

	return app
}

func (a *App) registerRoutes() {
	// A good base middleware stack
	a.Router.Use(middleware.RequestID)
	a.Router.Use(middleware.RealIP)
	a.Router.Use(middleware.Logger)
	a.Router.Use(middleware.Recoverer)

	a.Router.Route("/api/v1", func(r chi.Router) {
		routes.RegisterHealthRoutes(r, a.Deps, a.Version)
	})
}

func (a *App) Start(ctx context.Context) error {
	srv := &http.Server{
		Addr:    a.Config.Addr,
		Handler: a.Router,
	}

	srvErr := make(chan error, 1)
	go func() {
		srvErr <- srv.ListenAndServe()
	}()

	startupMessage := fmt.Sprintf("Server is listening at %v", srv.Addr)
	a.Deps.Logger.Info(startupMessage)

	select {
	case err := <-srvErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		a.Deps.Logger.Info("Shutting down server...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			return err
		}
	}

	return nil
}
