package vars

import (
	"fmt"
	"time"

	"github.com/joho/godotenv"
	"github.com/sandoxlabs99/api/internal/vars/env"
)

type Config struct {
	Addr,
	DB_URL,
	ApiVersion,
	ApiAddress,
	AppName string
	PoolCfg       PoolCfg
	MailCfg       ResendMailCfg
	MailWorkerCfg MailWorkerCfg
	ScryptCfg     ScryptCfg
}

type PoolCfg struct {
	MaxConns,
	MinConns int32
	MaxConnIdleTime,
	MaxConnLifetime time.Duration
}

type ResendMailCfg struct {
	VerificationExp time.Duration
	VerificationExpFormatted,
	FromEmail,
	ApiKey,
	TemplateFile string
}

type MailWorkerCfg struct {
	MaxRetries,
	BufferSize,
	WorkerCount int
	PerAttemptTimeout time.Duration
}

type ScryptCfg struct {
	N,
	R,
	P,
	KeyLen,
	SaltLen int
}

func Load() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return &Config{}, err
	}

	SCRYPT_N, err := env.GetInt("SCRYPT_N", 32768)
	if err != nil {
		return &Config{}, err
	}

	SCRYPT_R, err := env.GetInt("SCRYPT_R", 8)
	if err != nil {
		return &Config{}, err
	}

	SCRYPT_P, err := env.GetInt("SCRYPT_P", 1)
	if err != nil {
		return &Config{}, err
	}

	SCRYPT_KEYLEN, err := env.GetInt("SCRYPT_KEYLEN", 32)
	if err != nil {
		return &Config{}, err
	}

	SCRYPT_SALTLEN, err := env.GetInt("SCRYPT_SALTLEN", 16)
	if err != nil {
		return &Config{}, err
	}

	SRV_ADDR := env.GetString("SRV_ADDR", "8080")
	ApiVersion := env.GetString("API_VERSION", "/api/v1")
	ApiAddress := fmt.Sprintf("http://localhost%s%s", SRV_ADDR, ApiVersion)

	cfg := &Config{
		Addr:       SRV_ADDR,
		DB_URL:     env.GetString("DB_URL", "postgres://admin:adm1npass@localhost/auth?sslmode=disable"),
		ApiVersion: ApiVersion,
		AppName:    env.GetString("APP_NAME", "MyApp"),
		ApiAddress: ApiAddress,
		PoolCfg: PoolCfg{
			MaxConns:        int32(25),
			MinConns:        int32(10),
			MaxConnIdleTime: 10 * time.Minute,
			MaxConnLifetime: 1 * time.Hour,
		},
		MailCfg: ResendMailCfg{
			VerificationExp:          time.Minute * 15,
			VerificationExpFormatted: "15 minutes",
			FromEmail:                env.GetString("FROM_EMAIL", "Acme <onboarding@resend.dev>"),
			ApiKey:                   env.GetString("RESEND_API_KEY", ""),
			TemplateFile:             env.GetString("TEMPLATE_FILE", "email_verification.html"),
		},
		MailWorkerCfg: MailWorkerCfg{
			MaxRetries:        3,
			BufferSize:        100,
			WorkerCount:       5,
			PerAttemptTimeout: 30 * time.Second,
		},
		ScryptCfg: ScryptCfg{
			N:       SCRYPT_N,
			R:       SCRYPT_R,
			P:       SCRYPT_P,
			KeyLen:  SCRYPT_KEYLEN,
			SaltLen: SCRYPT_SALTLEN,
		},
	}

	return cfg, nil
}
