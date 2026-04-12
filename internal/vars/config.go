package vars

import (
	"github.com/joho/godotenv"
	"github.com/sandoxlabs99/api/internal/vars/env"
)

type Config struct {
	Addr string
}

func Load() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return &Config{}, err
	}

	cfg := &Config{
		Addr: env.GetString("SRV_ADDR", ":8080"),
	}

	return cfg, nil
}
