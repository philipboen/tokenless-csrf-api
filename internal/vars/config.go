package vars

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/sandoxlabs99/api/internal/vars/env"
)

type Config struct {
	Addr string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Panicf("An error occurred: %v", err)
	}

	cfg := &Config{
		Addr: env.GetString("SRV_ADDR", ":8080"),
	}

	return cfg
}
