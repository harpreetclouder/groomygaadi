package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/groomygaadi/api/internal/platform/audit"
	"github.com/groomygaadi/api/internal/platform/db"
	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/platform/reqid"
	"github.com/groomygaadi/api/internal/users"
)

type newSession struct {
	id        uuid.UUID
	token     string
	expiresAt time.Time
}

// createSession stores only the SHA-256 of a fresh 256-bit opaque token (ADR-011).
func createSession(ctx context.Context, q db.Querier, userID uuid.UUID, audience, deviceLabel, ip, userAgent string, now time.Time) (newSession, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return newSession{}, fmt.Errorf("session token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))
	sess := newSession{id: uuid.Must(uuid.NewV7()), token: token, expiresAt: now.Add(sessionTTL[audience])}
	if _, err := q.Exec(ctx, `
		INSERT INTO sessions (id, user_id, token_hash, audience, device_label, ip, user_agent,
		                      created_at, last_seen_at, expires_at)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, '')::inet, NULLIF($7, ''), $8, $8, $9)`,
		sess.id, userID, hash[:], audience, truncate(deviceLabel, 100), ip, truncate(userAgent, 300), now, sess.expiresAt,
	); err != nil {
		return newSession{}, fmt.Errorf("create session: %w", err)
	}
	return sess, nil
}

// Authenticate resolves a session token. An empty audience accepts any audience (used by logout and session
// management). Otherwise the session audience must match exactly, so a staff session cannot call customer routes.
func (s *Service) Authenticate(ctx context.Context, token, audience string) (Principal, error) {
	if token == "" {
		return Principal{}, errUnauthenticated
	}
	hash := sha256.Sum256([]byte(token))
	var p Principal
	err := s.pool.QueryRow(ctx, `
		SELECT s.id, s.user_id, s.audience FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.revoked_at IS NULL AND s.expires_at > now() AND u.status = 'ACTIVE'`,
		hash[:]).Scan(&p.SessionID, &p.UserID, &p.Audience)
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, errUnauthenticated
	}
	if err != nil {
		return Principal{}, err
	}
	if audience != "" && p.Audience != audience {
		return Principal{}, errUnauthenticated
	}
	if p.Roles, err = users.Roles(ctx, s.pool, p.UserID); err != nil {
		return Principal{}, err
	}
	// Sliding expiry, written at most once per 5 minutes per session.
	if _, err := s.pool.Exec(ctx, `
		UPDATE sessions SET last_seen_at = now(), expires_at = now() + make_interval(secs => $2)
		WHERE id = $1 AND last_seen_at < now() - interval '5 minutes'`,
		p.SessionID, sessionTTL[p.Audience].Seconds()); err != nil {
		return Principal{}, err
	}
	return p, nil
}

func (s *Service) Logout(ctx context.Context, p Principal) error {
	if _, err := s.pool.Exec(ctx,
		`UPDATE sessions SET revoked_at = now(), revoked_reason = 'LOGOUT' WHERE id = $1 AND revoked_at IS NULL`,
		p.SessionID); err != nil {
		return err
	}
	return audit.Record(ctx, s.pool, audit.Entry{
		ActorUserID: &p.UserID, SessionID: &p.SessionID, Action: "auth.logout", EntityType: "session",
		EntityID: &p.SessionID, RequestID: reqid.From(ctx),
	})
}

type SessionView struct {
	ID          uuid.UUID
	Audience    string
	DeviceLabel *string
	IP          *string
	CreatedAt   time.Time
	LastSeenAt  time.Time
	ExpiresAt   time.Time
	IsCurrent   bool
}

func (s *Service) ListSessions(ctx context.Context, p Principal) ([]SessionView, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, audience, device_label, host(ip), created_at, last_seen_at, expires_at FROM sessions
		WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > now()
		ORDER BY last_seen_at DESC`, p.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SessionView{}
	for rows.Next() {
		var v SessionView
		if err := rows.Scan(&v.ID, &v.Audience, &v.DeviceLabel, &v.IP, &v.CreatedAt, &v.LastSeenAt, &v.ExpiresAt); err != nil {
			return nil, err
		}
		v.IsCurrent = v.ID == p.SessionID
		out = append(out, v)
	}
	return out, rows.Err()
}

// RevokeSession revokes one of the caller's own sessions. Sessions owned by others return NOT_FOUND,
// so ids cannot be probed across accounts.
func (s *Service) RevokeSession(ctx context.Context, p Principal, sessionID uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE sessions SET revoked_at = now(), revoked_reason = 'USER_REVOKED'
		WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`, sessionID, p.UserID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return problem.NotFound("Session not found.")
	}
	return audit.Record(ctx, s.pool, audit.Entry{
		ActorUserID: &p.UserID, SessionID: &p.SessionID, Action: "auth.session_revoked", EntityType: "session",
		EntityID: &sessionID, RequestID: reqid.From(ctx),
	})
}

func (s *Service) RevokeOthers(ctx context.Context, p Principal) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE sessions SET revoked_at = now(), revoked_reason = 'USER_REVOKED'
		WHERE user_id = $1 AND id <> $2 AND revoked_at IS NULL`, p.UserID, p.SessionID)
	if err != nil {
		return err
	}
	return audit.Record(ctx, s.pool, audit.Entry{
		ActorUserID: &p.UserID, SessionID: &p.SessionID, Action: "auth.sessions_revoked_others", EntityType: "user",
		EntityID: &p.UserID, RequestID: reqid.From(ctx),
	})
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
