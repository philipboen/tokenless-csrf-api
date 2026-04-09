package app

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi"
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

	app.Router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			app.Logger.Printf("%s %s", r.Method, r.URL.Path)
			next.ServeHTTP(w, r)
		})
	})

	app.Router.Route("/", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Health Check: OK\n"))
		})
	})

	return app
}

func (a *App) Start() error {
	a.Logger.Println("Server is running at :8080")
	return http.ListenAndServe(":8080", a.Router)
}
