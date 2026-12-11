package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/platform/problem"
)

func (s *Server) OpsGetSettings(w http.ResponseWriter, r *http.Request) {
	if _, err := s.principal(r, "STAFF"); err != nil {
		problem.Write(w, r, err)
		return
	}
	rows, err := s.d.Pool.Query(r.Context(), `
		SELECT key, value, description, updated_at
		FROM app_settings
		ORDER BY key ASC
	`)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	defer rows.Close()

	type item struct {
		Key         string          `json:"key"`
		Value       json.RawMessage `json:"value"`
		Description *string         `json:"description,omitempty"`
		UpdatedAt   time.Time       `json:"updated_at"`
	}
	items := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.Key, &it.Value, &it.Description, &it.UpdatedAt); err != nil {
			problem.Write(w, r, err)
			return
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) OpsUpdateSettings(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "STAFF")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	var body struct {
		Key         string          `json:"key"`
		Value       json.RawMessage `json:"value"`
		Description *string         `json:"description"`
	}
	if err := s.decode(w, r, &body); err != nil {
		problem.Write(w, r, err)
		return
	}
	key := strings.TrimSpace(body.Key)
	if key == "" || len(body.Value) == 0 {
		problem.Write(w, r, problem.Validation(problem.Field("key", "key and value are required.")))
		return
	}

	var updatedAt time.Time
	err = s.d.Pool.QueryRow(r.Context(), `
		INSERT INTO app_settings (key, value, description, updated_by)
		VALUES ($1, $2::jsonb, $3, $4)
		ON CONFLICT (key) DO UPDATE
		SET value = EXCLUDED.value,
		    description = COALESCE(EXCLUDED.description, app_settings.description),
		    updated_by = EXCLUDED.updated_by,
		    updated_at = now(),
		    version = app_settings.version + 1
		RETURNING updated_at
	`, key, body.Value, body.Description, p.UserID).Scan(&updatedAt)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"key":        key,
		"value":      body.Value,
		"updated_at": updatedAt,
	})
}

func (s *Server) OpsListEscalations(w http.ResponseWriter, r *http.Request) {
	if _, err := s.principal(r, "STAFF"); err != nil {
		problem.Write(w, r, err)
		return
	}
	rows, err := s.d.Pool.Query(r.Context(), `
		SELECT id, type, status, booking_id, context, sla_due_at, created_at
		FROM escalations
		ORDER BY created_at DESC
		LIMIT 50
	`)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	defer rows.Close()

	type esc struct {
		ID        uuid.UUID       `json:"id"`
		Type      string          `json:"type"`
		Status    string          `json:"status"`
		BookingID *uuid.UUID      `json:"booking_id,omitempty"`
		Context   json.RawMessage `json:"context"`
		SLADueAt  *time.Time      `json:"sla_due_at,omitempty"`
		CreatedAt time.Time       `json:"created_at"`
	}
	items := []esc{}
	for rows.Next() {
		var e esc
		if err := rows.Scan(&e.ID, &e.Type, &e.Status, &e.BookingID, &e.Context, &e.SLADueAt, &e.CreatedAt); err != nil {
			problem.Write(w, r, err)
			return
		}
		items = append(items, e)
	}
	if err := rows.Err(); err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) OpsAckEscalation(w http.ResponseWriter, r *http.Request, escalationId api.Uuid) {
	p, err := s.principal(r, "STAFF")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	var status string
	err = s.d.Pool.QueryRow(r.Context(), `
		UPDATE escalations
		SET status = 'ACKNOWLEDGED', acknowledged_by = $2, updated_at = now()
		WHERE id = $1
		RETURNING status
	`, escalationId, p.UserID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		problem.Write(w, r, problem.NotFound("Escalation not found."))
		return
	}
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": escalationId, "status": status})
}

func (s *Server) OpsResolveEscalation(w http.ResponseWriter, r *http.Request, escalationId api.Uuid) {
	p, err := s.principal(r, "STAFF")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	var status string
	err = s.d.Pool.QueryRow(r.Context(), `
		UPDATE escalations
		SET status = 'RESOLVED', resolved_by = $2, updated_at = now()
		WHERE id = $1
		RETURNING status
	`, escalationId, p.UserID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		problem.Write(w, r, problem.NotFound("Escalation not found."))
		return
	}
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": escalationId, "status": status})
}
