// Package customers owns customer profiles (customers table) and the customer self-service profile endpoints.
package customers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/platform/audit"
	"github.com/groomygaadi/api/internal/platform/db"
	"github.com/groomygaadi/api/internal/platform/patch"
	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/platform/reqid"
	"github.com/groomygaadi/api/internal/users"
)

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// Ensure creates the customer row for a user if missing and returns its id. Idempotent.
func Ensure(ctx context.Context, q db.Querier, userID uuid.UUID) (uuid.UUID, error) {
	if _, err := q.Exec(ctx,
		`INSERT INTO customers (id, user_id) VALUES ($1, $2) ON CONFLICT (user_id) DO NOTHING`,
		uuid.Must(uuid.NewV7()), userID); err != nil {
		return uuid.Nil, fmt.Errorf("ensure customer: %w", err)
	}
	return IDForUser(ctx, q, userID)
}

// IDForUser returns the customer id, or FORBIDDEN when the account has no customer profile.
func IDForUser(ctx context.Context, q db.Querier, userID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := q.QueryRow(ctx, `SELECT id FROM customers WHERE user_id = $1`, userID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, problem.Forbidden("This account has no customer profile.")
	}
	return id, err
}

type ProfilePatch struct {
	FullName patch.Opt[string]
	Email    patch.Opt[string]
}

func DecodeProfilePatch(raw map[string]json.RawMessage) (ProfilePatch, error) {
	var (
		p   ProfilePatch
		err error
	)
	if p.FullName, err = patch.Field[string](raw, "full_name"); err != nil {
		return p, err
	}
	if p.Email, err = patch.Field[string](raw, "email"); err != nil {
		return p, err
	}
	return p, nil
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) Profile(ctx context.Context, userID uuid.UUID) (users.Summary, error) {
	return users.Summarize(ctx, s.pool, userID)
}

func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, in ProfilePatch) (users.Summary, error) {
	err := db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := IDForUser(ctx, tx, userID); err != nil {
			return err
		}
		var name, email *string
		if err := tx.QueryRow(ctx,
			`SELECT full_name, email::text FROM users WHERE id = $1 FOR UPDATE`, userID,
		).Scan(&name, &email); err != nil {
			return fmt.Errorf("lock user: %w", err)
		}
		if in.FullName.Set {
			name = nil
			if in.FullName.Val != nil {
				v := strings.TrimSpace(*in.FullName.Val)
				if v == "" || utf8.RuneCountInString(v) > 120 {
					return problem.Validation(problem.Field("body.full_name", "Use 1 to 120 characters."))
				}
				name = &v
			}
		}
		if in.Email.Set {
			email = nil
			if in.Email.Val != nil {
				v := strings.TrimSpace(*in.Email.Val)
				if !emailRe.MatchString(v) || len(v) > 254 {
					return problem.Validation(problem.Field("body.email", "Enter a valid email address."))
				}
				email = &v
			}
		}
		if _, err := tx.Exec(ctx,
			`UPDATE users SET full_name = $2, email = $3, updated_at = now(), version = version + 1 WHERE id = $1`,
			userID, name, email); err != nil {
			if db.IsUniqueViolation(err) {
				return problem.Conflict(problem.CodeAlreadyExists, "That email is already used by another account.")
			}
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &userID, Action: "customer.profile_updated", EntityType: "user", EntityID: &userID,
			RequestID: reqid.From(ctx),
		})
	})
	if err != nil {
		return users.Summary{}, err
	}
	return users.Summarize(ctx, s.pool, userID)
}
