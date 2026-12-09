// Package users owns the users and user_roles tables.
package users

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/platform/db"
)

// Summary is the account view returned to clients (contract: UserSummary).
type Summary struct {
	ID        uuid.UUID
	PhoneE164 string
	FullName  *string
	Email     *string
	Roles     []string
}

func Summarize(ctx context.Context, q db.Querier, userID uuid.UUID) (Summary, error) {
	var s Summary
	if err := q.QueryRow(ctx,
		`SELECT id, phone_e164, full_name, email::text FROM users WHERE id = $1`, userID,
	).Scan(&s.ID, &s.PhoneE164, &s.FullName, &s.Email); err != nil {
		return Summary{}, fmt.Errorf("load user: %w", err)
	}
	roles, err := Roles(ctx, q, userID)
	if err != nil {
		return Summary{}, err
	}
	s.Roles = roles
	return s, nil
}

// Roles returns the active role codes for a user, sorted.
func Roles(ctx context.Context, q db.Querier, userID uuid.UUID) ([]string, error) {
	rows, err := q.Query(ctx,
		`SELECT role FROM user_roles WHERE user_id = $1 AND revoked_at IS NULL ORDER BY role`, userID)
	if err != nil {
		return nil, fmt.Errorf("load roles: %w", err)
	}
	defer rows.Close()
	roles := []string{}
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return nil, err
		}
		roles = append(roles, r)
	}
	return roles, rows.Err()
}

// Create inserts an ACTIVE user for a phone number. Callers must have checked eligibility first.
func Create(ctx context.Context, q db.Querier, phone string) (uuid.UUID, error) {
	id := uuid.Must(uuid.NewV7())
	if _, err := q.Exec(ctx,
		`INSERT INTO users (id, phone_e164, status, created_at, updated_at) VALUES ($1, $2, 'ACTIVE', now(), now())`,
		id, phone); err != nil {
		return uuid.Nil, fmt.Errorf("create user: %w", err)
	}
	return id, nil
}

// Grant makes a role active for a user, re-activating a previously revoked grant.
func Grant(ctx context.Context, q db.Querier, userID uuid.UUID, role string, grantedBy *uuid.UUID) error {
	_, err := q.Exec(ctx, `
		INSERT INTO user_roles (user_id, role, granted_by) VALUES ($1, $2, $3)
		ON CONFLICT (user_id, role) DO UPDATE SET revoked_at = NULL, revoked_by = NULL
		WHERE user_roles.revoked_at IS NOT NULL`, userID, role, grantedBy)
	return err
}

func TouchLogin(ctx context.Context, q db.Querier, userID uuid.UUID, at time.Time) error {
	_, err := q.Exec(ctx, `UPDATE users SET last_login_at = $2, updated_at = $2 WHERE id = $1`, userID, at)
	return err
}
