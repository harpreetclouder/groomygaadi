package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/bookings"
	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/platform/problem"
)

func toPriceBreakdown(p bookings.PriceBreakdown) api.PriceBreakdown {
	return api.PriceBreakdown{
		Currency:          api.PriceBreakdownCurrency(p.Currency),
		SubtotalPaise:     p.SubtotalPaise,
		TravelChargePaise: p.TravelChargePaise,
		DiscountPaise:     p.DiscountPaise,
		CgstPaise:         p.CgstPaise,
		SgstPaise:         p.SgstPaise,
		TotalPaise:        p.TotalPaise,
	}
}

func toBooking(b bookings.Booking) api.Booking {
	return api.Booking{
		Id:              b.ID,
		Ref:             b.Ref,
		Status:          api.BookingStatus(b.Status),
		Stage:           api.BookingStage(b.Stage),
		FulfilmentMode:  api.FulfilmentMode(b.FulfilmentMode),
		SlotStart:       b.SlotStart,
		SlotEnd:         b.SlotEnd,
		ScheduleVersion: b.ScheduleVersion,
		PriceBreakdown:  toPriceBreakdown(b.PriceBreakdown),
	}
}

func readRawJSON(w http.ResponseWriter, r *http.Request, dst any) ([]byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, problem.Validation(problem.Field("body", "Could not read request body."))
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return nil, problem.Validation(problem.Field("body", "Send a JSON body that matches the API contract."))
	}
	return raw, nil
}

func (s *Server) MeCreateBookingHold(w http.ResponseWriter, r *http.Request, params api.MeCreateBookingHoldParams) {
	p, err := s.principal(r, "CUSTOMER")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	var body struct {
		VehicleID  uuid.UUID   `json:"vehicle_id"`
		AddressID  uuid.UUID   `json:"address_id"`
		ZoneID     uuid.UUID   `json:"zone_id"`
		ServiceIDs []uuid.UUID `json:"service_ids"`
		SlotStart  time.Time   `json:"slot_start"`
		SlotEnd    time.Time   `json:"slot_end"`
	}
	raw, err := readRawJSON(w, r, &body)
	if err != nil {
		problem.Write(w, r, err)
		return
	}

	if cached, err := s.d.Idempotency.Begin(r.Context(), p.UserID, params.IdempotencyKey, "POST /v1/me/booking-holds", raw); err != nil {
		problem.Write(w, r, err)
		return
	} else if cached != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(cached.Status)
		_, _ = w.Write(cached.Body)
		return
	}

	h, err := s.d.Bookings.CreateHold(r.Context(), p.UserID, bookings.CreateHoldInput{
		VehicleID:  body.VehicleID,
		AddressID:  body.AddressID,
		ZoneID:     body.ZoneID,
		ServiceIDs: body.ServiceIDs,
		SlotStart:  body.SlotStart,
		SlotEnd:    body.SlotEnd,
	})
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	out := api.BookingHold{
		Id:             h.ID,
		ZoneId:         h.ZoneID,
		SlotStart:      h.SlotStart,
		SlotEnd:        h.SlotEnd,
		ExpiresAt:      h.ExpiresAt,
		PriceBreakdown: toPriceBreakdown(h.PriceBreakdown),
	}
	resType := "booking_hold"
	_ = s.d.Idempotency.Complete(r.Context(), p.UserID, params.IdempotencyKey, http.StatusCreated, out, &resType, &h.ID)
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) MeReleaseBookingHold(w http.ResponseWriter, r *http.Request, holdID api.Uuid) {
	p, err := s.principal(r, "CUSTOMER")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	if err := s.d.Bookings.ReleaseHold(r.Context(), p.UserID, holdID); err != nil {
		problem.Write(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) MeConfirmBooking(w http.ResponseWriter, r *http.Request, params api.MeConfirmBookingParams) {
	p, err := s.principal(r, "CUSTOMER")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	var body struct {
		HoldID             uuid.UUID `json:"hold_id"`
		ProblemDescription *string   `json:"problem_description,omitempty"`
		CouponCode         *string   `json:"coupon_code,omitempty"`
	}
	raw, err := readRawJSON(w, r, &body)
	if err != nil {
		problem.Write(w, r, err)
		return
	}

	if cached, err := s.d.Idempotency.Begin(r.Context(), p.UserID, params.IdempotencyKey, "POST /v1/me/bookings", raw); err != nil {
		problem.Write(w, r, err)
		return
	} else if cached != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(cached.Status)
		_, _ = w.Write(cached.Body)
		return
	}

	b, err := s.d.Bookings.Confirm(r.Context(), p.UserID, body.HoldID, body.ProblemDescription, body.CouponCode)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	out := toBooking(b)
	resType := "booking"
	_ = s.d.Idempotency.Complete(r.Context(), p.UserID, params.IdempotencyKey, http.StatusCreated, out, &resType, &b.ID)
	if evID, err := uuid.NewV7(); err == nil {
		_, _ = s.d.Pool.Exec(r.Context(), `
			INSERT INTO booking_stage_history (id, booking_id, to_stage, actor_id, actor_role, note)
			VALUES ($1, $2, 'CONFIRMED', $3, 'CUSTOMER', 'Booking confirmed')
		`, evID, b.ID, p.UserID)
	}
	if s.d.Notifications != nil {
		_ = s.d.Notifications.Dispatch(r.Context(), "booking.confirmed:"+b.ID.String(), p.UserID, &b.ID, "BOOKING_CONFIRMED", map[string]any{
			"ref": b.Ref, "total_paise": b.PriceBreakdown.TotalPaise, "discount_paise": b.PriceBreakdown.DiscountPaise,
		})
	}
	if s.d.Dispatch != nil {
		if assigned, err := s.d.Dispatch.OfferAvailableMechanic(r.Context(), b.ID); err == nil && assigned != nil && s.d.Notifications != nil {
			var mechUserID uuid.UUID
			if err := s.d.Pool.QueryRow(r.Context(), `SELECT user_id FROM mechanics WHERE id = $1`, assigned.MechanicID).Scan(&mechUserID); err == nil {
				_ = s.d.Notifications.Dispatch(
					r.Context(),
					"assignment.share_location:"+assigned.ID.String(),
					mechUserID,
					&assigned.BookingID,
					"MECHANIC_ASSIGNED_SHARE_LOCATION",
					map[string]any{
						"assignment_id": assigned.ID.String(),
						"booking_ref":   assigned.BookingRef,
						"slot_start":    assigned.ReservedFrom,
						"slot_end":      assigned.ReservedTo,
						"message":       "New job assigned. Accept and check in to share your live location with the customer.",
					},
				)
			}
		}
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) MeListBookings(w http.ResponseWriter, r *http.Request, params api.MeListBookingsParams) {
	p, err := s.principal(r, "CUSTOMER")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	limit := 20
	if params.Limit != nil {
		limit = int(*params.Limit)
	}
	items, err := s.d.Bookings.List(r.Context(), p.UserID, limit)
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

func (s *Server) MeGetBooking(w http.ResponseWriter, r *http.Request, bookingID api.Uuid) {
	p, err := s.principal(r, "CUSTOMER")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	b, err := s.d.Bookings.Get(r.Context(), p.UserID, bookingID)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toBooking(b))
}

func (s *Server) MeCancelBooking(w http.ResponseWriter, r *http.Request, bookingID api.Uuid, params api.MeCancelBookingParams) {
	p, err := s.principal(r, "CUSTOMER")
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
	op := "POST /v1/me/bookings/" + bookingID.String() + "/cancel"
	if cached, err := s.d.Idempotency.Begin(r.Context(), p.UserID, params.IdempotencyKey, op, raw); err != nil {
		problem.Write(w, r, err)
		return
	} else if cached != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(cached.Status)
		_, _ = w.Write(cached.Body)
		return
	}

	b, err := s.d.Bookings.Cancel(r.Context(), p.UserID, bookingID, body.Reason)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	out := toBooking(b)
	resType := "booking"
	_ = s.d.Idempotency.Complete(r.Context(), p.UserID, params.IdempotencyKey, http.StatusOK, out, &resType, &b.ID)
	if s.d.Notifications != nil {
		_ = s.d.Notifications.Dispatch(r.Context(), "booking.cancelled:"+b.ID.String(), p.UserID, &b.ID, "BOOKING_CANCELLED", map[string]any{"ref": b.Ref})
	}
	writeJSON(w, http.StatusOK, out)
}
