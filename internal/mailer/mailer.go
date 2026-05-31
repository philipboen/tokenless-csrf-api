package mailer

import (
	"context"
	"embed"
)

//go:embed "templates/*.html"
var FS embed.FS

type EmailTemplateData struct {
	UserName  string
	URL       string
	AppName   string
	ExpiresAt string
}

type Client interface {
	SendEmailVerification(ctx context.Context, email string, data EmailTemplateData) error
	SendResetPassword(ctx context.Context, email string, data EmailTemplateData) error
}

// Job is a unit of async mail work.
// Send receives a context (managed by the Worker) and the mailer Client.
type Job struct {
	To    string
	ReqID string
	Send  func(ctx context.Context, m Client) error
}
