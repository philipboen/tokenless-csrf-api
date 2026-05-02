package db

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sandoxlabs99/api/internal/vars"
	"go.uber.org/zap"
)

func DBConnect(ctx context.Context, url string, cfg vars.PoolCfg, appEnv string, migrations fs.FS, logger *zap.SugaredLogger) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}

	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MinConns = cfg.MinConns
	poolCfg.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolCfg.MaxConnLifetime = cfg.MaxConnLifetime

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("could not connect to database: %w", err)
	}

	if appEnv != "prod" {
		logger.Infow("Applying the DB migrations...")

		source, err := iofs.New(migrations, "migrations")
		if err != nil {
			return nil, fmt.Errorf("failed to create migration source: %w", err)
		}

		migrator, err := migrate.NewWithSourceInstance("iofs", source, url)
		if err != nil {
			return nil, fmt.Errorf("failed to create migration instance: %w", err)
		}

		if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return nil, fmt.Errorf("failed to apply migrations: %w", err)
		}
	}

	return pool, nil
}
