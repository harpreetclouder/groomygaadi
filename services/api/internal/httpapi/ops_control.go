package httpapi

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/platform/problem"
)

func (s *Server) OpsGetDashboard(w http.ResponseWriter, r *http.Request) {
	if _, err := s.principal(r, "STAFF"); err != nil {
		problem.Write(w, r, err)
		return
	}
	var out struct {
		BookingsTotal      int `json:"bookings_total"`
		BookingsConfirmed  int `json:"bookings_confirmed"`
		BookingsAssigned   int `json:"bookings_assigned"`
		MechanicsVerified  int `json:"mechanics_verified"`
		MechanicsAvailable int `json:"mechanics_available"`
		ZonesActive        int `json:"zones_active"`
	}
	err := s.d.Pool.QueryRow(r.Context(), `
		SELECT
			(SELECT count(*) FROM bookings),
			(SELECT count(*) FROM bookings WHERE stage = 'CONFIRMED'),
			(SELECT count(*) FROM bookings WHERE stage = 'MECHANIC_ASSIGNED'),
			(SELECT count(*) FROM mechanics WHERE verification_status = 'VERIFIED'),
			(SELECT count(*) FROM mechanics WHERE availability = 'AVAILABLE'),
			(SELECT count(*) FROM zones WHERE is_active = true)
	`).Scan(
		&out.BookingsTotal, &out.BookingsConfirmed, &out.BookingsAssigned,
		&out.MechanicsVerified, &out.MechanicsAvailable, &out.ZonesActive,
	)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) OpsListZones(w http.ResponseWriter, r *http.Request) {
	if _, err := s.principal(r, "STAFF"); err != nil {
		problem.Write(w, r, err)
		return
	}
	rows, err := s.d.Pool.Query(r.Context(), `
		SELECT id, code, name, priority, travel_charge_paise, is_active, created_at
		FROM zones
		ORDER BY priority ASC, code ASC
	`)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	defer rows.Close()

	type zoneItem struct {
		ID                uuid.UUID `json:"id"`
		Code              string    `json:"code"`
		Name              string    `json:"name"`
		Priority          int       `json:"priority"`
		TravelChargePaise int64     `json:"travel_charge_paise"`
		IsActive          bool      `json:"is_active"`
		CreatedAt         time.Time `json:"created_at"`
	}
	items := []zoneItem{}
	for rows.Next() {
		var z zoneItem
		if err := rows.Scan(&z.ID, &z.Code, &z.Name, &z.Priority, &z.TravelChargePaise, &z.IsActive, &z.CreatedAt); err != nil {
			problem.Write(w, r, err)
			return
		}
		items = append(items, z)
	}
	if err := rows.Err(); err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) OpsListAuditLog(w http.ResponseWriter, r *http.Request) {
	if _, err := s.principal(r, "STAFF"); err != nil {
		problem.Write(w, r, err)
		return
	}
	rows, err := s.d.Pool.Query(r.Context(), `
		SELECT id, occurred_at, actor_user_id, actor_role, action, outcome, entity_type, entity_id
		FROM audit_log
		ORDER BY occurred_at DESC
		LIMIT 50
	`)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	defer rows.Close()

	type auditItem struct {
		ID          uuid.UUID  `json:"id"`
		OccurredAt  time.Time  `json:"occurred_at"`
		ActorUserID *uuid.UUID `json:"actor_user_id,omitempty"`
		ActorRole   *string    `json:"actor_role,omitempty"`
		Action      string     `json:"action"`
		Outcome     string     `json:"outcome"`
		EntityType  *string    `json:"entity_type,omitempty"`
		EntityID    *uuid.UUID `json:"entity_id,omitempty"`
	}
	items := []auditItem{}
	for rows.Next() {
		var a auditItem
		if err := rows.Scan(&a.ID, &a.OccurredAt, &a.ActorUserID, &a.ActorRole, &a.Action, &a.Outcome, &a.EntityType, &a.EntityID); err != nil {
			problem.Write(w, r, err)
			return
		}
		items = append(items, a)
	}
	if err := rows.Err(); err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) MeGetBookingTimeline(w http.ResponseWriter, r *http.Request, bookingId api.Uuid) {
	p, err := s.principal(r, "CUSTOMER")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	// Ownership check (IDOR-safe 404).
	var exists bool
	if err := s.d.Pool.QueryRow(r.Context(), `
		SELECT EXISTS(
			SELECT 1 FROM bookings b
			JOIN customers c ON c.id = b.customer_id
			WHERE b.id = $1 AND c.user_id = $2
		)
	`, bookingId, p.UserID).Scan(&exists); err != nil {
		problem.Write(w, r, err)
		return
	}
	if !exists {
		problem.Write(w, r, problem.NotFound("Booking not found."))
		return
	}

	rows, err := s.d.Pool.Query(r.Context(), `
		SELECT id, from_stage, to_stage, actor_role, note, occurred_at
		FROM booking_stage_history
		WHERE booking_id = $1
		ORDER BY occurred_at ASC
	`, bookingId)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	defer rows.Close()

	type stageEvent struct {
		ID         uuid.UUID `json:"id"`
		FromStage  *string   `json:"from_stage,omitempty"`
		ToStage    string    `json:"to_stage"`
		ActorRole  string    `json:"actor_role"`
		Note       *string   `json:"note,omitempty"`
		OccurredAt time.Time `json:"occurred_at"`
	}
	items := []stageEvent{}
	for rows.Next() {
		var ev stageEvent
		if err := rows.Scan(&ev.ID, &ev.FromStage, &ev.ToStage, &ev.ActorRole, &ev.Note, &ev.OccurredAt); err != nil {
			problem.Write(w, r, err)
			return
		}
		items = append(items, ev)
	}
	if err := rows.Err(); err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
