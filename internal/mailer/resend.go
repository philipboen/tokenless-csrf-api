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
	fromEmail             string
	appName               string
	verificationTemplate  *template.Template
	resetPasswordTemplate *template.Template
	client                *resend.Client
	logger                *zap.SugaredLogger
}

func NewResendClient(
	fromEmail, apiKey,
	verificationTemplateFile,
	resetPasswordTemplateFile,
	appName string,
	logger *zap.SugaredLogger,
) (*ResendClient, error) {
	if apiKey == "" {
		return nil, errors.New("resend: api key is required")
	}
	if fromEmail == "" {
		return nil, errors.New("resend: from email is required")
	}

	verificationTmpl, err := template.ParseFS(FS, "templates/"+verificationTemplateFile)
	if err != nil {
		return nil, fmt.Errorf(
			"resend: failed to parse verification email template %q: %w",
			verificationTemplateFile, err,
		)
	}

	resetPasswordTmpl, err := template.ParseFS(FS, "templates/"+resetPasswordTemplateFile)
	if err != nil {
		return nil, fmt.Errorf(
			"resend: failed to parse reset password email template %q: %w",
			resetPasswordTemplateFile, err,
		)
	}

	return &ResendClient{
		fromEmail:             fromEmail,
		appName:               appName,
		verificationTemplate:  verificationTmpl,
		resetPasswordTemplate: resetPasswordTmpl,
		client:                resend.NewClient(apiKey),
		logger:                logger,
	}, nil
}

func (m *ResendClient) SendEmailVerification(ctx context.Context, email string, data EmailTemplateData) error {
	data.AppName = m.appName

	subject := new(bytes.Buffer)
	if err := m.verificationTemplate.ExecuteTemplate(subject, "subject", data); err != nil {
		return fmt.Errorf("resend: render subject template: %w", err)
	}

	body := new(bytes.Buffer)
	if err := m.verificationTemplate.ExecuteTemplate(body, "body", data); err != nil {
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

	m.logger.Infow("email verification sent", "id", resp.Id, "to", email)
	return nil
}

func (m *ResendClient) SendResetPassword(ctx context.Context, email string, data EmailTemplateData) error {
	data.AppName = m.appName

	subject := new(bytes.Buffer)
	if err := m.resetPasswordTemplate.ExecuteTemplate(subject, "subject", data); err != nil {
		return fmt.Errorf("resend: render subject template: %w", err)
	}

	body := new(bytes.Buffer)
	if err := m.resetPasswordTemplate.ExecuteTemplate(body, "body", data); err != nil {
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

	m.logger.Infow("email reset password sent", "id", resp.Id, "to", email)
	return nil
}
