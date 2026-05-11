package shared

import (
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/philipboen/tokenless-csrf-api/internal/auth/hasher"
	"github.com/philipboen/tokenless-csrf-api/internal/mailer"
	"github.com/philipboen/tokenless-csrf-api/internal/ratelimiter"
	"github.com/philipboen/tokenless-csrf-api/internal/store"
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
