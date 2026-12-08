package vars

import (
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/philipboen/tokenless-csrf-api/internal/vars/env"
	"golang.org/x/time/rate"
)

type Config struct {
	AppEnv,
	LISTEN_ADDR,
	DB_URL,
	ApiVersion,
	WEB_URL,
	AppName string
	SecureCookie       bool
	AllowedEmails      []string
	PoolCfg            PoolCfg
	MailCfg            ResendMailCfg
	MailWorkerCfg      MailWorkerCfg
	ScryptCfg          ScryptCfg
	AppRateLimiterCfg  AppRateLimiterCfg
	AuthRateLimiterCfg AuthRateLimiterCfg
}

type PoolCfg struct {
	MaxConns,
	MinConns int32
	MaxConnIdleTime,
	MaxConnLifetime time.Duration
}

type ResendMailCfg struct {
	ApiKey,
	FromEmail,
	VerificationTemplateFile,
	Verification_URL,
	VerificationExpFormatted,
	ResetPasswordTemplateFile,
	ResetPasswordURL,
	ResetPasswordExpFormatted string
	VerificationExp,
	ResetPasswordExp time.Duration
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

type AppRateLimiterCfg struct {
	Average rate.Limit
	Burst   int
}

type AuthRateLimiterCfg struct {
	Average rate.Limit
	Burst   int
}

func Load() (*Config, error) {
	_ = godotenv.Load()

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

	MailWorker_MaxRetries, err := env.GetInt("MailWorker_MaxRetries", 3)
	if err != nil {
		return &Config{}, err
	}
	MailWorker_BufferSize, err := env.GetInt("MailWorker_BufferSize", 100)
	if err != nil {
		return &Config{}, err
	}
	MailWorker_WorkerCount, err := env.GetInt("MailWorker_WorkerCount", 5)
	if err != nil {
		return &Config{}, err
	}
	MailWorker_PerAttemptTimeout, err := env.GetDuration(
		"MailWorker_PerAttemptTimeout", 30*time.Second,
	)
	if err != nil {
		return &Config{}, err
	}

	AppEnv := env.GetString("APP_ENV", "dev")
	LISTEN_ADDR := env.GetString("LISTEN_ADDR", ":8080")
	DB_URL := env.GetString("DB_URL", "postgres://admin:adm1npass@localhost/auth?sslmode=disable")
	ApiVersion := env.GetString("API_VERSION", "v1")
	AppName := env.GetString("APP_NAME", "MyApp")
	AllowedEmails := strings.Split(env.GetString("ALLOWED_EMAILS", ""), ",")

	WEB_URL := env.GetString("WEB_URL", "")
	Mail_Verification_Path := env.GetString("MAIL_VERIFICATION_PATH", "")
	Mail_Verification_URL := WEB_URL + Mail_Verification_Path

	Mail_Reset_Password_Path := env.GetString("MAIL_RESET_PASSWORD_PATH", "")
	Mail_Reset_Password_URL := WEB_URL + Mail_Reset_Password_Path

	MaxConns, err := env.GetInt("PoolCfg_MaxConns", 25)
	if err != nil {
		return &Config{}, err
	}
	MinConns, err := env.GetInt("PoolCfg_MinConns", 10)
	if err != nil {
		return &Config{}, err
	}
	MaxConnIdleTime, err := env.GetDuration(
		"PoolCfg_MaxConnIdleTime", 10*time.Minute,
	)
	if err != nil {
		return &Config{}, err
	}
	MaxConnLifetime, err := env.GetDuration(
		"PoolCfg_MaxConnLifetime", 1*time.Hour,
	)
	if err != nil {
		return &Config{}, err
	}

	MailCfg_FromEmail := env.GetString("FROM_EMAIL", "Acme <onboarding@resend.dev>")
	MailCfg_ApiKey := env.GetString("RESEND_API_KEY", "")
	MailCfg_VerificationTemplateFile := env.GetString("VERIFICATION_TEMPLATE_FILE", "email_verification.html")
	MailCfg_ResetPasswordTemplateFile := env.GetString("RESET_PASSWORD_TEMPLATE_FILE", "email_reset_password.html")

	cfg := &Config{
		AppEnv:        AppEnv,
		LISTEN_ADDR:   LISTEN_ADDR,
		WEB_URL:       WEB_URL,
		DB_URL:        DB_URL,
		ApiVersion:    ApiVersion,
		AppName:       AppName,
		AllowedEmails: AllowedEmails,
		SecureCookie:  true,
		PoolCfg: PoolCfg{
			MaxConns:        int32(MaxConns),
			MinConns:        int32(MinConns),
			MaxConnIdleTime: MaxConnIdleTime,
			MaxConnLifetime: MaxConnLifetime,
		},
		MailCfg: ResendMailCfg{
			ApiKey:                    MailCfg_ApiKey,
			FromEmail:                 MailCfg_FromEmail,
			VerificationTemplateFile:  MailCfg_VerificationTemplateFile,
			ResetPasswordTemplateFile: MailCfg_ResetPasswordTemplateFile,
			Verification_URL:          Mail_Verification_URL,
			VerificationExp:           time.Minute * 15,
			VerificationExpFormatted:  "15 minutes",
			ResetPasswordURL:          Mail_Reset_Password_URL,
			ResetPasswordExp:          time.Minute * 5,
			ResetPasswordExpFormatted: "5 minutes",
		},
		MailWorkerCfg: MailWorkerCfg{
			MaxRetries:        MailWorker_MaxRetries,
			BufferSize:        MailWorker_BufferSize,
			WorkerCount:       MailWorker_WorkerCount,
			PerAttemptTimeout: MailWorker_PerAttemptTimeout,
		},
		ScryptCfg: ScryptCfg{
			N:       SCRYPT_N,
			R:       SCRYPT_R,
			P:       SCRYPT_P,
			KeyLen:  SCRYPT_KEYLEN,
			SaltLen: SCRYPT_SALTLEN,
		},
		// recommended is 100req/s and burst of 200 for general API endpoints,
		// but we can adjust based on expected traffic and server capacity
		AppRateLimiterCfg: AppRateLimiterCfg{
			Average: rate.Limit(5),
			Burst:   10,
		},
		// stricter limits for auth endpoints to prevent abuse
		AuthRateLimiterCfg: AuthRateLimiterCfg{
			Average: rate.Limit(2),
			Burst:   5,
		},
	}

	return cfg, nil
}
