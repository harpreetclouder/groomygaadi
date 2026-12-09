// Package audit appends rows to audit_log (append-only at the database level, see SCHEMA.sql).
package audit

import (
	"context"

	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/platform/db"
)

type Entry struct {
	ActorUserID *uuid.UUID
	ActorRole   string
	SessionID   *uuid.UUID
	IP          string
	UserAgent   string
	RequestID   string
	Action      string
	Outcome     string // SUCCESS (default), DENIED or FAILURE
	EntityType  string
	EntityID    *uuid.UUID
	Reason      string
}

func Record(ctx context.Context, q db.Querier, e Entry) error {
	if e.Outcome == "" {
		e.Outcome = "SUCCESS"
	}
	_, err := q.Exec(ctx, `
		INSERT INTO audit_log (id, actor_user_id, actor_role, session_id, ip, user_agent, request_id,
		                       action, outcome, entity_type, entity_id, reason)
		VALUES ($1, $2, NULLIF($3, ''), $4, NULLIF($5, '')::inet, NULLIF($6, ''), NULLIF($7, ''),
		        $8, $9, NULLIF($10, ''), $11, NULLIF($12, ''))`,
		uuid.Must(uuid.NewV7()), e.ActorUserID, e.ActorRole, e.SessionID, e.IP, e.UserAgent, e.RequestID,
		e.Action, e.Outcome, e.EntityType, e.EntityID, e.Reason)
	return err
}
