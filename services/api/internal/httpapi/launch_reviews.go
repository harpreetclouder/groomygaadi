package httpapi

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/launch"
	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/reviews"
)

func (s *Server) PublicSubmitLaunchBooking(w http.ResponseWriter, r *http.Request) {
	if s.d.Launch == nil {
		problem.Write(w, r, problem.NotFound("Launch booking is unavailable."))
		return
	}
	var body struct {
		FullName           string     `json:"full_name"`
		Email              string     `json:"email"`
		PhoneE164          string     `json:"phone_e164"`
		Pincode            *string    `json:"pincode,omitempty"`
		ServiceID          *uuid.UUID `json:"service_id,omitempty"`
		ZoneID             *uuid.UUID `json:"zone_id,omitempty"`
		SlotStart          *time.Time `json:"slot_start,omitempty"`
		SlotEnd            *time.Time `json:"slot_end,omitempty"`
		ConsentGranted     bool       `json:"consent_granted"`
		ConsentTextVersion string     `json:"consent_text_version"`
	}
	if err := s.decode(w, r, &body); err != nil {
		problem.Write(w, r, err)
		return
	}
	in := launch.SubmitInput{
		FullName:           body.FullName,
		Email:              body.Email,
		PhoneE164:          body.PhoneE164,
		Pincode:            body.Pincode,
		ServiceID:          body.ServiceID,
		ConsentGranted:     body.ConsentGranted,
		ConsentTextVersion: body.ConsentTextVersion,
	}
	if body.ZoneID != nil {
		in.ZoneID = *body.ZoneID
	}
	if body.SlotStart != nil {
		in.SlotStart = *body.SlotStart
	}
	if body.SlotEnd != nil {
		in.SlotEnd = *body.SlotEnd
	}
	res, err := s.d.Launch.Submit(r.Context(), in)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (s *Server) PublicListReviews(w http.ResponseWriter, r *http.Request) {
	if s.d.Reviews == nil {
		writeJSON(w, http.StatusOK, map[string]any{"items": []reviews.PublicReview{}, "published_count": 0})
		return
	}
	items, err := s.d.Reviews.ListPublic(r.Context(), 20)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "published_count": len(items)})
}

func (s *Server) MeListReviewableBookings(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "CUSTOMER")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	if s.d.Reviews == nil {
		writeJSON(w, http.StatusOK, map[string]any{"items": []reviews.ReviewableBooking{}})
		return
	}
	items, err := s.d.Reviews.ListReviewable(r.Context(), p.UserID)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) MeSubmitFeedback(w http.ResponseWriter, r *http.Request) {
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
	var body struct {
		Rating  int     `json:"rating"`
		Comment *string `json:"comment,omitempty"`
	}
	if err := s.decode(w, r, &body); err != nil {
		problem.Write(w, r, err)
		return
	}
	if s.d.Reviews == nil {
		problem.Write(w, r, problem.NotFound("Reviews are unavailable."))
		return
	}
	item, err := s.d.Reviews.Submit(r.Context(), p.UserID, bookingID, reviews.SubmitInput{Rating: body.Rating, Comment: body.Comment})
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	if s.d.Notifications != nil {
		comment := ""
		if body.Comment != nil {
			comment = *body.Comment
		}
		_, _ = s.d.Notifications.SendFormEmail(r.Context(), item.DisplayName, "REVIEW_SUBMITTED", "Review form · "+item.DisplayName, fmt.Sprintf(
			"Review form\nBooking: %s\nName: %s\nArea: %s\nRating: %d/5\nComment: %s\n",
			bookingID, item.DisplayName, item.Area, item.Rating, comment,
		))
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) MePreviewHoldCoupon(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "CUSTOMER")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	holdID, err := uuid.Parse(chi.URLParam(r, "hold_id"))
	if err != nil {
		problem.Write(w, r, problem.Validation(problem.Field("hold_id", "Invalid hold_id.")))
		return
	}
	var body struct {
		CouponCode string `json:"coupon_code"`
	}
	if err := s.decode(w, r, &body); err != nil {
		problem.Write(w, r, err)
		return
	}
	breakdown, err := s.d.Bookings.PreviewCoupon(r.Context(), p.UserID, holdID, body.CouponCode)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"price_breakdown": toPriceBreakdown(breakdown)})
}
