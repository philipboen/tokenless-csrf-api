package vars

import (
	"time"

	"github.com/joho/godotenv"
	"github.com/sandoxlabs99/api/internal/vars/env"
)

type Config struct {
	Addr,
	DB_URL string
	PoolCfg PoolCfg
}

type PoolCfg struct {
	MaxConns,
	MinConns int32
	MaxConnIdleTime,
	MaxConnLifetime time.Duration
}

func Load() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return &Config{}, err
	}

	cfg := &Config{
		Addr:   env.GetString("SRV_ADDR", ":8080"),
		DB_URL: env.GetString("DB_URL", "postgres://admin:adm1npass@localhost/auth?sslmode=disable"),
		PoolCfg: PoolCfg{
			MaxConns:        int32(25),
			MinConns:        int32(10),
			MaxConnIdleTime: 10 * time.Minute,
			MaxConnLifetime: 1 * time.Hour,
		},
	}

	return cfg, nil
}
