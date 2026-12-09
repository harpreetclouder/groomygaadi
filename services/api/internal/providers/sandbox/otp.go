// Package sandbox is the non-delivering OTP adapter. It records each code in sandbox_outbox so local development
// and tests can read it. It is refused when APP_ENV=production (config and constructor both enforce this).
package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/platform/db"
	"github.com/groomygaadi/api/internal/providers"
)

var ErrProductionRefused = errors.New("sandbox OTP provider is refused when APP_ENV=production")

type OTPSender struct {
	q db.Querier
}

func NewOTPSender(env string, q db.Querier) (*OTPSender, error) {
	if env == "production" {
		return nil, ErrProductionRefused
	}
	return &OTPSender{q: q}, nil
}

func (s *OTPSender) SendOTP(ctx context.Context, msg providers.OTPMessage) (string, error) {
	id := uuid.Must(uuid.NewV7())
	payload, err := json.Marshal(map[string]any{
		"code":       msg.Code,
		"audience":   msg.Audience,
		"expires_at": msg.ExpiresAt,
	})
	if err != nil {
		return "", fmt.Errorf("encode sandbox payload: %w", err)
	}
	if _, err := s.q.Exec(ctx,
		`INSERT INTO sandbox_outbox (id, capability, recipient, payload) VALUES ($1, 'OTP', $2, $3::jsonb)`,
		id, msg.PhoneE164, string(payload)); err != nil {
		return "", fmt.Errorf("record sandbox otp: %w", err)
	}
	return "sandbox:" + id.String(), nil
}
