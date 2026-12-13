package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/tracking"
)

func (s *Server) MechanicCheckInJob(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "MECHANIC")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	assignmentID, err := uuid.Parse(chi.URLParam(r, "assignment_id"))
	if err != nil {
		problem.Write(w, r, problem.Validation(problem.Field("assignment_id", "Invalid assignment_id.")))
		return
	}

	var body struct {
		Lat        *float64 `json:"lat"`
		Lng        *float64 `json:"lng"`
		AccuracyM  *float64 `json:"accuracy_m"`
		HeadingDeg *float64 `json:"heading_deg"`
		SpeedMps   *float64 `json:"speed_mps"`
	}
	if r.Body != nil && r.ContentLength != 0 {
		if err := s.decode(w, r, &body); err != nil {
			problem.Write(w, r, err)
			return
		}
	}

	var ping *tracking.LocationPing
	if body.Lat != nil && body.Lng != nil {
		ping = &tracking.LocationPing{
			Lat:        *body.Lat,
			Lng:        *body.Lng,
			AccuracyM:  body.AccuracyM,
			HeadingDeg: body.HeadingDeg,
			SpeedMps:   body.SpeedMps,
		}
	}

	res, err := s.d.Tracking.CheckIn(r.Context(), p.UserID, assignmentID, ping)
	if err != nil {
		problem.Write(w, r, err)
		return
	}

	if s.d.Notifications != nil {
		_ = s.d.Notifications.Dispatch(
			r.Context(),
			"booking.mechanic_on_the_way:"+res.BookingID.String(),
			res.CustomerUserID,
			&res.BookingID,
			"MECHANIC_ON_THE_WAY",
			map[string]any{"ref": res.BookingRef, "location_shared": res.LocationShared},
		)
	}

	writeJSON(w, http.StatusOK, res)
}

func (s *Server) MechanicCompleteJob(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "MECHANIC")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	assignmentID, err := uuid.Parse(chi.URLParam(r, "assignment_id"))
	if err != nil {
		problem.Write(w, r, problem.Validation(problem.Field("assignment_id", "Invalid assignment_id.")))
		return
	}
	res, err := s.d.Tracking.Complete(r.Context(), p.UserID, assignmentID)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	if s.d.Notifications != nil {
		_ = s.d.Notifications.Dispatch(
			r.Context(),
			"booking.service_completed:"+res.BookingID.String(),
			res.CustomerUserID,
			&res.BookingID,
			"SERVICE_COMPLETED",
			map[string]any{"ref": res.BookingRef},
		)
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) MechanicPingLocation(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "MECHANIC")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	assignmentID, err := uuid.Parse(chi.URLParam(r, "assignment_id"))
	if err != nil {
		problem.Write(w, r, problem.Validation(problem.Field("assignment_id", "Invalid assignment_id.")))
		return
	}

	var ping tracking.LocationPing
	if err := s.decode(w, r, &ping); err != nil {
		problem.Write(w, r, err)
		return
	}

	res, err := s.d.Tracking.UpdateLocation(r.Context(), p.UserID, assignmentID, ping)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) MeGetBookingTracking(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "CUSTOMER")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	bookingID, err := uuid.Parse(chi.URLParam(r, "booking_id"))
	if err != nil {
		problem.Write(w, r, problem.Validation(problem.Field("booking_id", "Invalid booking_id.")))
		return
	}

	view, err := s.d.Tracking.GetCustomerTracking(r.Context(), p.UserID, bookingID)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}
