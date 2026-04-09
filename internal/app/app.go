package app

import (
	"fmt"
	"log"
	"net/http"
	"os"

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

	routes.RegisterHealthRoutes(a.Router)
}

func (a *App) Start() error {
	srv := &http.Server{
		Addr:    ":8080",
		Handler: a.Router,
	}

	startupMessage := fmt.Sprintf("Server is listening at %v", srv.Addr)
	a.Logger.Println(startupMessage)

	return srv.ListenAndServe()
}
