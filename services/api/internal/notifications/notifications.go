// Package notifications implements S2-05: notification dispatch (deduped), in-app inbox, sandbox delivery, and DPDP consent ledger.
package notifications

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/platform/problem"
)

var (
	validChannels = []string{"WHATSAPP", "SMS", "VOICE", "EMAIL"}
	validPurposes = []string{"TRANSACTIONAL", "MARKETING"}
)

type Item struct {
	ID          uuid.UUID       `json:"id"`
	BookingID   *uuid.UUID      `json:"booking_id,omitempty"`
	TemplateKey string          `json:"template_key"`
	Payload     json.RawMessage `json:"payload"`
	Status      string          `json:"status"`
	ReadAt      *time.Time      `json:"read_at,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

type Consent struct {
	Channel     string    `json:"channel"`
	Purpose     string    `json:"purpose"`
	Granted     bool      `json:"granted"`
	Source      string    `json:"source"`
	TextVersion string    `json:"text_version"`
	RecordedAt  time.Time `json:"recorded_at"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// Dispatch records a deduplicated notification and writes an IN_APP + sandbox delivery.
func (s *Service) Dispatch(ctx context.Context, dedupeKey string, recipientUserID uuid.UUID, bookingID *uuid.UUID, templateKey string, payload map[string]any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx, `
		INSERT INTO notifications (id, dedupe_key, recipient_user_id, booking_id, template_key, payload, status)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb, 'DISPATCHED')
		ON CONFLICT (dedupe_key) DO NOTHING
	`, id, dedupeKey, recipientUserID, bookingID, templateKey, raw)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}

	delivID, err := uuid.NewV7()
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO notification_deliveries (id, notification_id, channel, provider, status)
		VALUES ($1, $2, 'IN_APP', 'internal', 'DELIVERED')
	`, delivID, id)
	return err
}

func (s *Service) ListForUser(ctx context.Context, userID uuid.UUID, limit int) ([]Item, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, booking_id, template_key, payload, status, read_at, created_at
		FROM notifications
		WHERE recipient_user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Item{}
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.BookingID, &it.TemplateKey, &it.Payload, &it.Status, &it.ReadAt, &it.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Service) ListConsents(ctx context.Context, userID uuid.UUID) ([]Consent, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT ON (channel, purpose) channel, purpose, granted, source, text_version, recorded_at
		FROM communication_consents
		WHERE user_id = $1
		ORDER BY channel, purpose, recorded_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Consent{}
	for rows.Next() {
		var c Consent
		if err := rows.Scan(&c.Channel, &c.Purpose, &c.Granted, &c.Source, &c.TextVersion, &c.RecordedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type ConsentInput struct {
	Channel     string `json:"channel"`
	Purpose     string `json:"purpose"`
	Granted     bool   `json:"granted"`
	TextVersion string `json:"text_version"`
}

func (s *Service) RecordConsent(ctx context.Context, userID uuid.UUID, in ConsentInput) (Consent, error) {
	ch := strings.ToUpper(strings.TrimSpace(in.Channel))
	if !slices.Contains(validChannels, ch) {
		return Consent{}, problem.Validation(problem.Field("channel", "Channel must be WHATSAPP, SMS, VOICE, or EMAIL."))
	}
	pur := strings.ToUpper(strings.TrimSpace(in.Purpose))
	if !slices.Contains(validPurposes, pur) {
		return Consent{}, problem.Validation(problem.Field("purpose", "Purpose must be TRANSACTIONAL or MARKETING."))
	}
	ver := strings.TrimSpace(in.TextVersion)
	if ver == "" {
		ver = "v1"
	}

	id, err := uuid.NewV7()
	if err != nil {
		return Consent{}, err
	}
	var recordedAt time.Time
	err = s.pool.QueryRow(ctx, `
		INSERT INTO communication_consents (id, user_id, channel, purpose, granted, source, text_version)
		VALUES ($1, $2, $3, $4, $5, 'customer_web', $6)
		RETURNING recorded_at
	`, id, userID, ch, pur, in.Granted, ver).Scan(&recordedAt)
	if err != nil {
		return Consent{}, err
	}
	return Consent{
		Channel:     ch,
		Purpose:     pur,
		Granted:     in.Granted,
		Source:      "customer_web",
		TextVersion: ver,
		RecordedAt:  recordedAt,
	}, nil
}
