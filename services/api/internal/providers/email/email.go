// Package email delivers transactional mail. SMTP is used when configured.
// Local and test environments may record messages in sandbox_outbox. Production never fakes delivery.
package email

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strings"

	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/platform/config"
	"github.com/groomygaadi/api/internal/platform/db"
)

var (
	ErrProductionSandbox = errors.New("sandbox email provider is refused when APP_ENV=production")
	ErrNotConfigured     = errors.New("email provider is not configured")
)

type Message struct {
	To      string
	Subject string
	Text    string
}

type Sender interface {
	Name() string
	Send(ctx context.Context, msg Message) (providerMessageID string, err error)
}

type SandboxSender struct {
	q db.Querier
}

func NewSandboxSender(env string, q db.Querier) (*SandboxSender, error) {
	if env == "production" {
		return nil, ErrProductionSandbox
	}
	return &SandboxSender{q: q}, nil
}

func (s *SandboxSender) Name() string { return "sandbox" }

func (s *SandboxSender) Send(ctx context.Context, msg Message) (string, error) {
	id := uuid.Must(uuid.NewV7())
	payload, err := json.Marshal(map[string]any{
		"subject": msg.Subject,
		"text":    msg.Text,
	})
	if err != nil {
		return "", fmt.Errorf("encode sandbox email: %w", err)
	}
	if _, err := s.q.Exec(ctx,
		`INSERT INTO sandbox_outbox (id, capability, recipient, payload) VALUES ($1, 'EMAIL', $2, $3::jsonb)`,
		id, msg.To, string(payload)); err != nil {
		return "", fmt.Errorf("record sandbox email: %w", err)
	}
	return "sandbox:" + id.String(), nil
}

type SMTPSender struct {
	host, port, user, password, from string
}

func (s *SMTPSender) Name() string { return "smtp" }

func (s *SMTPSender) Send(ctx context.Context, msg Message) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	addr := net.JoinHostPort(s.host, s.port)
	from := s.from
	headers := strings.Join([]string{
		"From: " + from,
		"To: " + msg.To,
		"Subject: " + msg.Subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		msg.Text,
	}, "\r\n")
	var auth smtp.Auth
	if s.user != "" {
		auth = smtp.PlainAuth("", s.user, s.password, s.host)
	}
	if s.port == "465" {
		return "", sendSMTPS(addr, s.host, auth, from, msg.To, []byte(headers))
	}
	if err := smtp.SendMail(addr, auth, from, []string{msg.To}, []byte(headers)); err != nil {
		return "", err
	}
	return "", nil
}

func sendSMTPS(addr, host string, auth smtp.Auth, from, to string, body []byte) error {
	conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	if err != nil {
		return err
	}
	defer conn.Close()
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer c.Close()
	if auth != nil {
		if err := c.Auth(auth); err != nil {
			return err
		}
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(body); err != nil {
		_ = w.Close()
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

type UnconfiguredSender struct{}

func (UnconfiguredSender) Name() string { return "unconfigured" }

func (UnconfiguredSender) Send(context.Context, Message) (string, error) {
	return "", ErrNotConfigured
}

// NewFromConfig builds the configured sender. Local/test default to sandbox when SMTP is unset.
func NewFromConfig(cfg config.Config, q db.Querier) (Sender, error) {
	switch cfg.NotifyEmailProvider {
	case "sandbox":
		return NewSandboxSender(cfg.Env, q)
	case "smtp":
		port := cfg.SMTPPort
		if port == "" {
			port = "587"
		}
		return &SMTPSender{
			host: cfg.SMTPHost, port: port, user: cfg.SMTPUser,
			password: cfg.SMTPPassword, from: cfg.SMTPFrom,
		}, nil
	default:
		return UnconfiguredSender{}, nil
	}
}
