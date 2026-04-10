package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sandoxlabs99/api/internal/api/routes"
)

type App struct {
	Router *chi.Mux
	Logger *log.Logger
}

func New() *App {
	r := chi.NewRouter()
	logger := log.New(os.Stdout, "api: ", log.Ldate|log.Ltime)

	app := &App{
		Router: r,
		Logger: logger,
	}

	app.registerRoutes()

	return app
}

func (a *App) registerRoutes() {
	a.Router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			a.Logger.Printf("%s %s", r.Method, r.URL.Path)
			next.ServeHTTP(w, r)
		})
	})

	a.Router.Route("/api/v1", func(r chi.Router) {
		routes.RegisterHealthRoutes(r)
	})
}

func (a *App) Start(ctx context.Context) error {
	srv := &http.Server{
		Addr:    ":8080",
		Handler: a.Router,
	}

	srvErr := make(chan error, 1)
	go func() {
		srvErr <- srv.ListenAndServe()
	}()

	startupMessage := fmt.Sprintf("Server is listening at %v", srv.Addr)
	a.Logger.Println(startupMessage)

	select {
	case err := <-srvErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		a.Logger.Println("Shutting down server...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			return err
		}
	}

	return nil
}
