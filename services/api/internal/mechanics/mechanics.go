// Package mechanics implements S3-01/S3-02: mechanic self profile, availability, and ops roster management.
package mechanics

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/platform/problem"
)

var (
	validAvailability = []string{"OFFLINE", "AVAILABLE", "ON_JOB", "ON_BREAK"}
	validVerifyStatus = []string{"VERIFIED", "REJECTED", "SUSPENDED", "UNDER_REVIEW"}
)

type Mechanic struct {
	ID                 uuid.UUID  `json:"id"`
	UserID             uuid.UUID  `json:"user_id"`
	EmployeeCode       *string    `json:"employee_code,omitempty"`
	VerificationStatus string     `json:"verification_status"`
	Availability       string     `json:"availability"`
	VerifiedAt         *time.Time `json:"verified_at,omitempty"`
	LastSeenAt         *time.Time `json:"last_seen_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) GetByUserID(ctx context.Context, userID uuid.UUID) (Mechanic, error) {
	var m Mechanic
	err := s.pool.QueryRow(ctx, `
		SELECT id, user_id, employee_code, verification_status, availability, verified_at, last_seen_at, created_at
		FROM mechanics WHERE user_id = $1
	`, userID).Scan(
		&m.ID, &m.UserID, &m.EmployeeCode, &m.VerificationStatus, &m.Availability,
		&m.VerifiedAt, &m.LastSeenAt, &m.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Mechanic{}, problem.NotFound("Mechanic profile not found.")
	}
	return m, err
}

func (s *Service) SetAvailability(ctx context.Context, userID uuid.UUID, availability string) (Mechanic, error) {
	avail := strings.ToUpper(strings.TrimSpace(availability))
	if !slices.Contains(validAvailability, avail) {
		return Mechanic{}, problem.Validation(problem.Field("availability", "Availability must be OFFLINE, AVAILABLE, ON_JOB, or ON_BREAK."))
	}
	var m Mechanic
	err := s.pool.QueryRow(ctx, `
		UPDATE mechanics
		SET availability = $2, last_seen_at = now(), updated_at = now(), version = version + 1
		WHERE user_id = $1
		RETURNING id, user_id, employee_code, verification_status, availability, verified_at, last_seen_at, created_at
	`, userID, avail).Scan(
		&m.ID, &m.UserID, &m.EmployeeCode, &m.VerificationStatus, &m.Availability,
		&m.VerifiedAt, &m.LastSeenAt, &m.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Mechanic{}, problem.NotFound("Mechanic profile not found.")
	}
	return m, err
}

func (s *Service) List(ctx context.Context, limit int) ([]Mechanic, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id, employee_code, verification_status, availability, verified_at, last_seen_at, created_at
		FROM mechanics
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Mechanic{}
	for rows.Next() {
		var m Mechanic
		if err := rows.Scan(
			&m.ID, &m.UserID, &m.EmployeeCode, &m.VerificationStatus, &m.Availability,
			&m.VerifiedAt, &m.LastSeenAt, &m.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, employeeCode *string) (Mechanic, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return Mechanic{}, err
	}
	var m Mechanic
	err = s.pool.QueryRow(ctx, `
		INSERT INTO mechanics (id, user_id, employee_code, verification_status, availability)
		VALUES ($1, $2, $3, 'PENDING_DOCUMENTS', 'OFFLINE')
		RETURNING id, user_id, employee_code, verification_status, availability, verified_at, last_seen_at, created_at
	`, id, userID, employeeCode).Scan(
		&m.ID, &m.UserID, &m.EmployeeCode, &m.VerificationStatus, &m.Availability,
		&m.VerifiedAt, &m.LastSeenAt, &m.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Mechanic{}, problem.Conflict("conflict", "Mechanic already exists for this user or employee code.")
		}
		return Mechanic{}, err
	}
	return m, nil
}

func (s *Service) Verify(ctx context.Context, mechanicID, staffUserID uuid.UUID, status string) (Mechanic, error) {
	st := strings.ToUpper(strings.TrimSpace(status))
	if st == "" {
		st = "VERIFIED"
	}
	if !slices.Contains(validVerifyStatus, st) {
		return Mechanic{}, problem.Validation(problem.Field("status", "Status must be VERIFIED, REJECTED, SUSPENDED, or UNDER_REVIEW."))
	}
	var m Mechanic
	err := s.pool.QueryRow(ctx, `
		UPDATE mechanics
		SET verification_status = $2,
		    verified_at = CASE WHEN $2 = 'VERIFIED' THEN now() ELSE verified_at END,
		    verified_by = CASE WHEN $2 = 'VERIFIED' THEN $3 ELSE verified_by END,
		    updated_at = now(),
		    version = version + 1
		WHERE id = $1
		RETURNING id, user_id, employee_code, verification_status, availability, verified_at, last_seen_at, created_at
	`, mechanicID, st, staffUserID).Scan(
		&m.ID, &m.UserID, &m.EmployeeCode, &m.VerificationStatus, &m.Availability,
		&m.VerifiedAt, &m.LastSeenAt, &m.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Mechanic{}, problem.NotFound("Mechanic not found.")
	}
	return m, err
}
