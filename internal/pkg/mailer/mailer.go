package mailer

import (
	"context"
	"errors"
	"fmt"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config/mailer"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/template"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log"
	"net/smtp"
	"strings"
	"time"
)

type MailSender interface {
	SendEmail(ctx context.Context, message EmailMessage) error
	SendRecoveryPasswordEmail(ctx context.Context, email string, recoveryLink string) error
}

type Mailer struct {
	cfg  *mailer.Config
	auth smtp.Auth
}

func NewMailer() (*Mailer, error) {
	cfg := config.MustLoad().Mailer

	username := cfg.Username
	password := cfg.Password
	host := cfg.Host

	if username == "" || password == "" || host == "" {
		log.Println("NewMailer(): empty username or from or password")
		return nil, status.Error(codes.InvalidArgument, "invalid mailer config")
	}

	auth := smtp.PlainAuth("", username, password, host)

	return &Mailer{
		cfg:  cfg,
		auth: auth,
	}, nil
}

type EmailMessage struct {
	To      []string
	Subject string
	Body    string
}

func (m *Mailer) SendEmail(ctx context.Context, message EmailMessage) error {
	addr := fmt.Sprintf("%s:%s", m.cfg.Host, m.cfg.Port)

	msg := []byte(fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-version: 1.0\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n\r\n%s",
		m.cfg.From,
		strings.Join(message.To, ", "),
		message.Subject,
		message.Body,
	))

	errCn := make(chan error, 1)

	go func() {
		err := smtp.SendMail(addr, m.auth, m.cfg.From, message.To, msg)
		errCn <- err
	}()

	select {
	case err := <-errCn:
		if err != nil {
			log.Printf("SendEmail: %v", err)
		}
		return err
	case <-ctx.Done():
		log.Printf("SendEmail canceled: %v", ctx.Err())
		return ctx.Err()
	}
}

func (m *Mailer) SendRecoveryPasswordEmail(
	ctx context.Context,
	email string,
	recoveryLink string,
) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	m, err := NewMailer()
	if err != nil {
		return errors.New(fmt.Sprintf("SendRecoveryPasswordEmail: %v", err))
	}

	body, err := template.RenderHTMLTemplate("web/templates/recovery.html", map[string]string{
		"Email":        email,
		"RecoveryLink": recoveryLink,
	})
	if err != nil {
		return errors.New(fmt.Sprintf("SendRecoveryPasswordEmail: %v", err))
	}

	if err = m.SendEmail(ctx, EmailMessage{
		To:      []string{email},
		Subject: "Восстановление пароля",
		Body:    body,
	}); err != nil {
		return errors.New(fmt.Sprintf("SendRecoveryPasswordEmail: %v", err))
	}

	return nil
}
