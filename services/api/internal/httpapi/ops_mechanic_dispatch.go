package httpapi

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/platform/problem"
)

func (s *Server) OpsListBookings(w http.ResponseWriter, r *http.Request, params api.OpsListBookingsParams) {
	if _, err := s.principal(r, "STAFF"); err != nil {
		problem.Write(w, r, err)
		return
	}
	limit := 30
	if params.Limit != nil {
		limit = int(*params.Limit)
	}
	items, err := s.d.Dispatch.OpsListBookings(r.Context(), limit)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	out := make([]api.Booking, 0, len(items))
	for _, b := range items {
		out = append(out, toBooking(b))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) OpsAssignMechanic(w http.ResponseWriter, r *http.Request, bookingID api.Uuid, params api.OpsAssignMechanicParams) {
	p, err := s.principal(r, "STAFF")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	var body struct {
		MechanicID uuid.UUID `json:"mechanic_id"`
	}
	raw, err := readRawJSON(w, r, &body)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	op := "POST /v1/ops/bookings/" + bookingID.String() + "/assign"
	if cached, err := s.d.Idempotency.Begin(r.Context(), p.UserID, params.IdempotencyKey, op, raw); err != nil {
		problem.Write(w, r, err)
		return
	} else if cached != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(cached.Status)
		_, _ = w.Write(cached.Body)
		return
	}

	a, err := s.d.Dispatch.AssignMechanic(r.Context(), bookingID, body.MechanicID)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	resType := "assignment"
	_ = s.d.Idempotency.Complete(r.Context(), p.UserID, params.IdempotencyKey, http.StatusCreated, a, &resType, &a.ID)
	if s.d.Notifications != nil {
		var mechUserID uuid.UUID
		if err := s.d.Pool.QueryRow(r.Context(), `SELECT user_id FROM mechanics WHERE id = $1`, body.MechanicID).Scan(&mechUserID); err == nil {
			_ = s.d.Notifications.Dispatch(
				r.Context(),
				"assignment.share_location:"+a.ID.String(),
				mechUserID,
				&a.BookingID,
				"MECHANIC_ASSIGNED_SHARE_LOCATION",
				map[string]any{
					"assignment_id": a.ID.String(),
					"booking_ref":   a.BookingRef,
					"message":       "New job assigned. Accept and check in to share your live location with the customer.",
				},
			)
		}
	}
	writeJSON(w, http.StatusCreated, a)
}

func (s *Server) MechanicListJobs(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "MECHANIC")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	items, err := s.d.Dispatch.MechanicListJobs(r.Context(), p.UserID)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) MechanicAcceptJob(w http.ResponseWriter, r *http.Request, assignmentID api.Uuid, params api.MechanicAcceptJobParams) {
	p, err := s.principal(r, "MECHANIC")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	op := "POST /v1/mechanic/jobs/" + assignmentID.String() + "/accept"
	if cached, err := s.d.Idempotency.Begin(r.Context(), p.UserID, params.IdempotencyKey, op, []byte("{}")); err != nil {
		problem.Write(w, r, err)
		return
	} else if cached != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(cached.Status)
		_, _ = w.Write(cached.Body)
		return
	}

	a, err := s.d.Dispatch.MechanicAcceptJob(r.Context(), p.UserID, assignmentID)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	resType := "assignment"
	_ = s.d.Idempotency.Complete(r.Context(), p.UserID, params.IdempotencyKey, http.StatusOK, a, &resType, &a.ID)
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) MechanicRejectJob(w http.ResponseWriter, r *http.Request, assignmentID api.Uuid, params api.MechanicRejectJobParams) {
	p, err := s.principal(r, "MECHANIC")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	raw, err := readRawJSON(w, r, &body)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	op := "POST /v1/mechanic/jobs/" + assignmentID.String() + "/reject"
	if cached, err := s.d.Idempotency.Begin(r.Context(), p.UserID, params.IdempotencyKey, op, raw); err != nil {
		problem.Write(w, r, err)
		return
	} else if cached != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(cached.Status)
		_, _ = w.Write(cached.Body)
		return
	}

	a, err := s.d.Dispatch.MechanicRejectJob(r.Context(), p.UserID, assignmentID, body.Reason)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	resType := "assignment"
	_ = s.d.Idempotency.Complete(r.Context(), p.UserID, params.IdempotencyKey, http.StatusOK, a, &resType, &a.ID)
	writeJSON(w, http.StatusOK, a)
}
