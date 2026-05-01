package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/sandoxlabs99/api/internal/auth/hasher"
	"github.com/sandoxlabs99/api/internal/db"
	"github.com/sandoxlabs99/api/internal/mailer"
	"github.com/sandoxlabs99/api/internal/shared"
	"github.com/sandoxlabs99/api/internal/store"
	"github.com/sandoxlabs99/api/internal/vars"
	"go.uber.org/zap"
)

type App struct {
	Router     *chi.Mux
	Deps       *shared.Dependencies
	Version    string
	Config     *vars.Config
	migrations fs.FS
}

func New(version string, migrations fs.FS) *App {
	logger := zap.Must(zap.NewProduction()).Sugar()

	cfg, err := vars.Load()
	if err != nil {
		logger.Fatalf("invalid configuration: %v", err)
	}

	validate := validator.New(validator.WithRequiredStructEnabled())

	resendClient, err := mailer.NewResendClient(cfg.MailCfg.FromEmail, cfg.MailCfg.ApiKey, cfg.MailCfg.TemplateFile, cfg.AppName, cfg.MailCfg.VerificationExpFormatted, logger)
	if err != nil {
		logger.Fatalf("invalid resend client config: %v", err)
	}

	scryptClient, err := hasher.NewScryptHasher(cfg.ScryptCfg.N, cfg.ScryptCfg.R, cfg.ScryptCfg.P, cfg.ScryptCfg.KeyLen, cfg.ScryptCfg.SaltLen)
	if err != nil {
		logger.Fatalf("invalid scrypt hashing config: %v", err)
	}

	mailWorker := mailer.NewWorker(cfg.MailWorkerCfg.BufferSize, cfg.MailWorkerCfg.WorkerCount, cfg.MailWorkerCfg.MaxRetries, cfg.MailWorkerCfg.PerAttemptTimeout, resendClient, logger)

	deps := &shared.Dependencies{
		Logger:       logger,
		Validate:     validate,
		Mailer:       resendClient,
		MailerWorker: mailWorker,
		Hasher:       scryptClient,
	}

	r := chi.NewRouter()

	app := &App{
		Router:     r,
		Deps:       deps,
		Version:    version,
		Config:     cfg,
		migrations: migrations,
	}

	return app
}

func (a *App) Start(ctx context.Context) error {
	pool, err := db.DBConnect(ctx, a.Config.DB_URL, a.Config.PoolCfg, a.migrations, a.Deps.Logger)
	if err != nil {
		a.Deps.Logger.Fatalf("failed to connect to DB: %v", err)
	}

	a.Deps.DB = pool

	a.Deps.Store = store.NewStore(pool)

	a.registerRoutes()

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
			pool.Close()
			return err
		}
	case <-ctx.Done():
		a.Deps.Logger.Info("Shutting down server...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			return err
		}

		a.Deps.Logger.Info("Shutting down mail worker...")
		a.Deps.MailerWorker.Shutdown()

		pool.Close()
	}

	return nil
}
