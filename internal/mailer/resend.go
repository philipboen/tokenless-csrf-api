package mailer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"time"

	"github.com/resend/resend-go/v3"
	"github.com/sandoxlabs99/api/internal/utils"
	"go.uber.org/zap"
)

type ResendClient struct {
	fromEmail,
	apiKey,
	templateFile,
	appName,
	formattedExp string
	maxRetries int
	client     *resend.Client
	logger     *zap.SugaredLogger
}

func NewResendClient(fromEmail, apiKey, templateFile, appName, formattedExp string, maxRetries int, logger *zap.SugaredLogger) (*ResendClient, error) {
	if apiKey == "" {
		return &ResendClient{}, errors.New("api key is required")
	}

	client := resend.NewClient(apiKey)

	return &ResendClient{
		fromEmail:    fromEmail,
		apiKey:       apiKey,
		templateFile: templateFile,
		appName:      appName,
		formattedExp: formattedExp,
		maxRetries:   maxRetries,
		client:       client,
		logger:       logger,
	}, nil
}

func (m *ResendClient) SendEmailVerification(email string, data EmailVerificationData) error {
	data.AppName = m.appName
	data.ExpiresAt = m.formattedExp

	tmpl, err := template.ParseFS(FS, "templates/"+m.templateFile)
	if err != nil {
		return err
	}

	subject := new(bytes.Buffer)
	err = tmpl.ExecuteTemplate(subject, "subject", data)
	if err != nil {
		return err
	}

	body := new(bytes.Buffer)
	err = tmpl.ExecuteTemplate(body, "body", data)
	if err != nil {
		return err
	}

	params := &resend.SendEmailRequest{
		From:    m.fromEmail,
		To:      []string{email},
		Html:    body.String(),
		Subject: subject.String(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), utils.QueryTimeoutDuration)
	// ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond) // use to test for email failure
	defer cancel()

	for i := range maxRetries {
		response, err := m.client.Emails.SendWithContext(ctx, params)
		if err != nil {
			errMsg := fmt.Sprintf("failed to send an email, attempt %d of %d", i+1, maxRetries)
			m.logger.Warnw(
				errMsg,
				"error", err.Error(),
			)

			// exponential backoff
			time.Sleep(time.Second * time.Duration(i+1))
			continue
		}

		m.logger.Infof("Email sent with response id %v", response.Id)
		return nil
	}

	return fmt.Errorf("failed to send email after %d attempts, error: %v", maxRetries, err)
}
