// Package idempotency implements Postgres-backed Idempotency-Key handling (ADR-014 / SCHEMA idempotency_keys).
package idempotency

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/platform/problem"
)

const (
	defaultLease = 30 * time.Second
	defaultTTL   = 24 * time.Hour
)

type CachedResponse struct {
	Status int
	Body   json.RawMessage
}

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func HashBody(raw []byte) []byte {
	sum := sha256.Sum256(raw)
	return sum[:]
}

// Begin claims (principalID, key) for an operation.
// Returns (cached, nil) if the exact same request already completed.
// Returns (nil, nil) if the caller owns the lease and should execute the mutation.
// Returns an error if the key was reused with a different payload/operation or is currently in flight.
func (s *Store) Begin(ctx context.Context, principalID, key uuid.UUID, operation string, rawBody []byte) (*CachedResponse, error) {
	hash := HashBody(rawBody)
	now := time.Now().UTC()
	leaseUntil := now.Add(defaultLease)
	expiresAt := now.Add(defaultTTL)

	tag, err := s.pool.Exec(ctx, `
		INSERT INTO idempotency_keys (principal_id, key, operation, request_hash, status, locked_until, expires_at)
		VALUES ($1, $2, $3, $4, 'IN_PROGRESS', $5, $6)
		ON CONFLICT (principal_id, key) DO NOTHING
	`, principalID, key, operation, hash, leaseUntil, expiresAt)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 1 {
		return nil, nil
	}

	var (
		existingOp   string
		existingHash []byte
		status       string
		respStatus   *int16
		respBody     []byte
		lockedUntil  *time.Time
	)
	err = s.pool.QueryRow(ctx, `
		SELECT operation, request_hash, status, response_status, response_body, locked_until
		FROM idempotency_keys
		WHERE principal_id = $1 AND key = $2
	`, principalID, key).Scan(&existingOp, &existingHash, &status, &respStatus, &respBody, &lockedUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, problem.Conflict(problem.CodeVersionConflict, "Idempotency key state changed; retry the request.")
	}
	if err != nil {
		return nil, err
	}

	if existingOp != operation || !bytes.Equal(existingHash, hash) {
		return nil, problem.Conflict(problem.CodeAlreadyExists, "Idempotency-Key was already used with a different request.")
	}
	if status == "COMPLETED" && respStatus != nil {
		return &CachedResponse{Status: int(*respStatus), Body: json.RawMessage(respBody)}, nil
	}
	if lockedUntil != nil && lockedUntil.After(now) {
		return nil, problem.Conflict(problem.CodeVersionConflict, "A request with this Idempotency-Key is already in progress.")
	}

	// Lease expired (previous worker crashed): reclaim the lease.
	_, err = s.pool.Exec(ctx, `
		UPDATE idempotency_keys
		SET locked_until = $3
		WHERE principal_id = $1 AND key = $2 AND status = 'IN_PROGRESS'
	`, principalID, key, leaseUntil)
	if err != nil {
		return nil, err
	}
	return nil, nil
}

// Complete stores the final response for a claimed idempotency key.
func (s *Store) Complete(ctx context.Context, principalID, key uuid.UUID, status int, body any, resourceType *string, resourceID *uuid.UUID) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE idempotency_keys
		SET status = 'COMPLETED',
		    response_status = $3,
		    response_body = $4::jsonb,
		    resource_type = $5,
		    resource_id = $6,
		    completed_at = now(),
		    locked_until = NULL
		WHERE principal_id = $1 AND key = $2
	`, principalID, key, status, raw, resourceType, resourceID)
	return err
}
