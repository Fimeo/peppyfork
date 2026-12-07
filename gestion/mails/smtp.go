package mails

import (
	"context"
	"fmt"
	"net"
	"net/smtp"
	"strconv"

	"go.laravel.com/mail"
)

// SMTP delivers email through any SMTP server, such as Mailpit in development or a provider's relay...
type SMTP struct {
	Host     string
	Port     int
	Username string
	Password string
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	var recipients []string
	for _, group := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, address := range group {
			recipients = append(recipients, address.Email)
		}
	}

	var auth smtp.Auth
	if s.Username != "" {
		auth = smtp.PlainAuth("", s.Username, s.Password, s.Host)
	}

	addr := net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	if err := smtp.SendMail(addr, auth, email.From.Email, recipients, message); err != nil {
		return fmt.Errorf("smtp %s: %w", addr, err)
	}

	return nil
}
