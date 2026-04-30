package mailer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"

	"github.com/resend/resend-go/v3"
	"go.uber.org/zap"
)

type ResendClient struct {
	fromEmail    string
	appName      string
	formattedExp string
	tmpl         *template.Template
	client       *resend.Client
	logger       *zap.SugaredLogger
}

func NewResendClient(
	fromEmail, apiKey, templateFile, appName, formattedExp string,
	logger *zap.SugaredLogger,
) (*ResendClient, error) {
	if apiKey == "" {
		return nil, errors.New("resend: api key is required")
	}
	if fromEmail == "" {
		return nil, errors.New("resend: from email is required")
	}

	tmpl, err := template.ParseFS(FS, "templates/"+templateFile)
	if err != nil {
		return nil, fmt.Errorf("resend: failed to parse email template %q: %w", templateFile, err)
	}

	return &ResendClient{
		fromEmail:    fromEmail,
		appName:      appName,
		formattedExp: formattedExp,
		tmpl:         tmpl,
		client:       resend.NewClient(apiKey),
		logger:       logger,
	}, nil
}

func (m *ResendClient) SendEmailVerification(ctx context.Context, email string, data EmailVerificationData) error {
	data.AppName = m.appName
	data.ExpiresAt = m.formattedExp

	subject := new(bytes.Buffer)
	if err := m.tmpl.ExecuteTemplate(subject, "subject", data); err != nil {
		return fmt.Errorf("resend: render subject template: %w", err)
	}

	body := new(bytes.Buffer)
	if err := m.tmpl.ExecuteTemplate(body, "body", data); err != nil {
		return fmt.Errorf("resend: render body template: %w", err)
	}

	params := &resend.SendEmailRequest{
		From:    m.fromEmail,
		To:      []string{email},
		Html:    body.String(),
		Subject: subject.String(),
	}

	resp, err := m.client.Emails.SendWithContext(ctx, params)
	if err != nil {
		return fmt.Errorf("resend: send email to %s: %w", email, err)
	}

	m.logger.Infow("email sent", "id", resp.Id, "to", email)
	return nil
}
