package shared

import (
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sandoxlabs99/api/internal/auth/hasher"
	"github.com/sandoxlabs99/api/internal/mailer"
	"github.com/sandoxlabs99/api/internal/ratelimiter"
	"github.com/sandoxlabs99/api/internal/store"
	"go.uber.org/zap"
)

type Dependencies struct {
	Logger       *zap.SugaredLogger
	DB           *pgxpool.Pool
	Store        store.DBStore
	Validate     *validator.Validate
	Mailer       mailer.Client
	MailerWorker *mailer.Worker
	Hasher       hasher.Client
	RateLimiter  ratelimiter.RateLimiter
}
