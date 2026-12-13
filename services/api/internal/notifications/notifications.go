// Package notifications implements S2-05: notification dispatch (deduped), in-app inbox,
// realtime email delivery, sandbox mailbox records, and the DPDP consent ledger.
package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/providers/email"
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
	pool      *pgxpool.Pool
	mailer    email.Sender
	formInbox string
}

func NewService(pool *pgxpool.Pool) *Service {
	s := &Service{pool: pool}
	if mailer, err := email.NewSandboxSender("test", pool); err == nil {
		s.mailer = mailer
	}
	return s
}

func (s *Service) UseMailer(mailer email.Sender) {
	s.mailer = mailer
}

// UseFormInbox sends every form-fill email to this mailbox for now.
func (s *Service) UseFormInbox(addr string) {
	s.formInbox = strings.TrimSpace(addr)
}

// FormInbox is the mailbox that receives form submissions.
func (s *Service) FormInbox() string {
	return s.formInbox
}

// SendFormEmail delivers a form submission to the temporary form inbox.
func (s *Service) SendFormEmail(ctx context.Context, originalTo, templateKey, subject, body string) (string, error) {
	to := originalTo
	if s.formInbox != "" {
		to = s.formInbox
		body = "Form email: " + originalTo + "\n\n" + body
	}
	return s.SendEmail(ctx, to, templateKey, subject, body)
}

// Dispatch records a deduplicated notification, writes an IN_APP delivery, and sends email immediately.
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
	if _, err = s.pool.Exec(ctx, `
		INSERT INTO notification_deliveries (id, notification_id, channel, provider, status)
		VALUES ($1, $2, 'IN_APP', 'internal', 'DELIVERED')
	`, delivID, id); err != nil {
		return err
	}

	s.deliverUserEmail(ctx, id, recipientUserID, templateKey, payload)
	return nil
}

func (s *Service) deliverUserEmail(ctx context.Context, notificationID, userID uuid.UUID, templateKey string, payload map[string]any) {
	var to *string
	if err := s.pool.QueryRow(ctx, `SELECT email::text FROM users WHERE id = $1`, userID).Scan(&to); err != nil {
		return
	}
	delivID, err := uuid.NewV7()
	if err != nil {
		return
	}
	original := ""
	if to != nil {
		original = strings.TrimSpace(*to)
	}
	if original == "" && !(templateKey == "BOOKING_CONFIRMED" && s.formInbox != "") {
		_, _ = s.pool.Exec(ctx, `
			INSERT INTO notification_deliveries (id, notification_id, channel, provider, status)
			VALUES ($1, $2, 'EMAIL', 'internal', 'SKIPPED')
		`, delivID, notificationID)
		return
	}
	if original == "" {
		original = "booking-form"
	}
	subject, body := renderTemplate(templateKey, payload)
	send := s.SendEmail
	if templateKey == "BOOKING_CONFIRMED" {
		send = s.SendFormEmail
	}
	providerID, sendErr := send(ctx, original, templateKey, subject, body)
	status := "SENT"
	provider := "email"
	if s.mailer != nil {
		provider = s.mailer.Name()
	}
	var lastErr *string
	if sendErr != nil {
		status = "FAILED_PERMANENT"
		msg := sendErr.Error()
		lastErr = &msg
	}
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO notification_deliveries (id, notification_id, channel, provider, provider_message_id, status, last_error)
		VALUES ($1, $2, 'EMAIL', $3, $4, $5, $6)
	`, delivID, notificationID, provider, nullable(providerID), status, lastErr)
}

// SendEmail delivers one message now and records outbound evidence. Guest coupon mail uses this path.
func (s *Service) SendEmail(ctx context.Context, to, templateKey, subject, body string) (string, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	provider := "unconfigured"
	if s.mailer != nil {
		provider = s.mailer.Name()
	}
	var providerID string
	var sendErr error
	if s.mailer == nil {
		sendErr = email.ErrNotConfigured
	} else {
		providerID, sendErr = s.mailer.Send(ctx, email.Message{To: to, Subject: subject, Text: body})
	}
	status := "SENT"
	var lastErr *string
	if sendErr != nil {
		status = "FAILED_PERMANENT"
		msg := sendErr.Error()
		lastErr = &msg
	}
	_, recErr := s.pool.Exec(ctx, `
		INSERT INTO outbound_emails (id, to_email, template_key, subject, body, provider, provider_message_id, status, last_error)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, id, to, templateKey, subject, body, provider, nullable(providerID), status, lastErr)
	if recErr != nil && sendErr == nil {
		return providerID, recErr
	}
	return providerID, sendErr
}

func renderTemplate(templateKey string, payload map[string]any) (string, string) {
	ref, _ := payload["ref"].(string)
	if ref == "" {
		ref, _ = payload["booking_ref"].(string)
	}
	switch templateKey {
	case "BOOKING_CONFIRMED":
		total := payload["total_paise"]
		discount := payload["discount_paise"]
		body := fmt.Sprintf("Booking form\nReference: %s\nYour GroomyGaadi booking is confirmed.\n", ref)
		if discount != nil {
			body += fmt.Sprintf("Coupon discount: %v paise.\n", discount)
		}
		if total != nil {
			body += fmt.Sprintf("Estimated total: %v paise.\n", total)
		}
		body += "Open My bookings to follow assignment and tracking."
		return "Booking confirmed · " + ref, body
	case "BOOKING_CANCELLED":
		return "Booking cancelled · " + ref, fmt.Sprintf("Your GroomyGaadi booking %s was cancelled.", ref)
	case "MECHANIC_ON_THE_WAY":
		return "Mechanic on the way · " + ref, fmt.Sprintf("Your mechanic has checked in for booking %s and live location sharing has started.", ref)
	case "SERVICE_COMPLETED":
		return "Service completed · " + ref, fmt.Sprintf("The doorstep visit for booking %s is complete. A review opens after the visit is paid.", ref)
	default:
		return "GroomyGaadi update", fmt.Sprintf("There is an update for your GroomyGaadi account (%s).", templateKey)
	}
}

func nullable(v string) *string {
	if v == "" {
		return nil
	}
	return &v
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
