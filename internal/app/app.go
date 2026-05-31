package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/philipboen/tokenless-csrf-api/internal/auth/hasher"
	"github.com/philipboen/tokenless-csrf-api/internal/db"
	"github.com/philipboen/tokenless-csrf-api/internal/mailer"
	"github.com/philipboen/tokenless-csrf-api/internal/ratelimiter"
	"github.com/philipboen/tokenless-csrf-api/internal/shared"
	"github.com/philipboen/tokenless-csrf-api/internal/store"
	"github.com/philipboen/tokenless-csrf-api/internal/vars"
	"go.uber.org/zap"
)

type App struct {
	Router     *chi.Mux
	Deps       *shared.Dependencies
	TagVersion string
	Config     *vars.Config
}

func New(tagVersion string) *App {
	logger := zap.Must(zap.NewProduction()).Sugar()

	cfg, err := vars.Load()
	if err != nil {
		logger.Fatalf("invalid configuration: %v", err)
	}

	validate := validator.New(validator.WithRequiredStructEnabled())

	resendClient, err := mailer.NewResendClient(
		cfg.MailCfg.FromEmail, cfg.MailCfg.ApiKey,
		cfg.MailCfg.VerificationTemplateFile,
		cfg.MailCfg.ResetPasswordTemplateFile,
		cfg.AppName, logger,
	)
	if err != nil {
		logger.Fatalf("invalid resend client config: %v", err)
	}

	scryptClient, err := hasher.NewScryptHasher(cfg.ScryptCfg.N, cfg.ScryptCfg.R, cfg.ScryptCfg.P, cfg.ScryptCfg.KeyLen, cfg.ScryptCfg.SaltLen)
	if err != nil {
		logger.Fatalf("invalid scrypt hashing config: %v", err)
	}

	mailWorker := mailer.NewWorker(cfg.MailWorkerCfg.BufferSize, cfg.MailWorkerCfg.WorkerCount, cfg.MailWorkerCfg.MaxRetries, cfg.MailWorkerCfg.PerAttemptTimeout, resendClient, logger)

	authRateLimiter := ratelimiter.NewXTimeRateLimiter(cfg.AuthRateLimiterCfg.Average, cfg.AuthRateLimiterCfg.Burst)

	deps := &shared.Dependencies{
		Logger:       logger,
		Validate:     validate,
		Mailer:       resendClient,
		MailerWorker: mailWorker,
		Hasher:       scryptClient,
		RateLimiter:  authRateLimiter,
	}

	r := chi.NewRouter()

	app := &App{
		Router:     r,
		Deps:       deps,
		TagVersion: tagVersion,
		Config:     cfg,
	}

	return app
}

func (a *App) Start(ctx context.Context) error {
	pool, err := db.DBConnect(ctx, a.Config.DB_URL, a.Config.PoolCfg, a.Config.AppEnv, a.Deps.Logger)
	if err != nil {
		a.Deps.Logger.Fatalf("failed to connect to DB: %v", err)
	}

	a.Deps.DB = pool

	a.Deps.Store = store.NewStore(pool)

	a.registerRoutes()

	srv := &http.Server{
		Addr:    a.Config.LISTEN_ADDR,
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

		a.Deps.MailerWorker.Shutdown()
		pool.Close()
	}

	return nil
}
