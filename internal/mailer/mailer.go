package mailer

import (
	"embed"
)

const (
	maxRetries = 3
)

//go:embed "templates/*.html"
var FS embed.FS

type EmailVerificationData struct {
	UserName        string
	VerificationURL string
	AppName         string
	ExpiresAt       string
}

type Client interface {
	SendEmailVerification(email string, data EmailVerificationData) error
}
