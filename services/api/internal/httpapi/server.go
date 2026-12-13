// Package httpapi implements the generated contract interface (internal/gen/api) on top of the module services.
// Handlers stay thin: decode, call a service, render. Business rules live in the module packages.
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/groomygaadi/api/internal/addresses"
	"github.com/groomygaadi/api/internal/bookings"
	"github.com/groomygaadi/api/internal/catalog"
	"github.com/groomygaadi/api/internal/customers"
	"github.com/groomygaadi/api/internal/dispatch"
	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/identity"
	"github.com/groomygaadi/api/internal/launch"
	"github.com/groomygaadi/api/internal/mechanics"
	"github.com/groomygaadi/api/internal/notifications"
	"github.com/groomygaadi/api/internal/platform/httpmw"
	"github.com/groomygaadi/api/internal/platform/idempotency"
	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/reviews"
	"github.com/groomygaadi/api/internal/serviceability"
	"github.com/groomygaadi/api/internal/slots"
	"github.com/groomygaadi/api/internal/tracking"
	"github.com/groomygaadi/api/internal/users"
	"github.com/groomygaadi/api/internal/vehicles"
)

const maxBodyBytes = 64 << 10

type Deps struct {
	Pool           *pgxpool.Pool
	Identity       *identity.Service
	Customers      *customers.Service
	Vehicles       *vehicles.Service
	Addresses      *addresses.Service
	Catalog        *catalog.Service
	Serviceability *serviceability.Service
	Slots          *slots.Service
	Bookings       *bookings.Service
	Dispatch       *dispatch.Service
	Mechanics      *mechanics.Service
	Notifications  *notifications.Service
	Launch         *launch.Service
	Reviews        *reviews.Service
	Tracking       *tracking.Service
	Idempotency    *idempotency.Store
	CookieSecure   bool
}

// Server embeds api.Unimplemented, so operations that are not built in this sprint answer 501.
type Server struct {
	api.Unimplemented
	d Deps
}

// NewRouter wires middleware, the generated routes and the problem+json error handlers.
func NewRouter(d Deps, origins []string, logger *slog.Logger) http.Handler {
	allowed := make(map[string]struct{}, len(origins))
	for _, o := range origins {
		allowed[o] = struct{}{}
	}
	r := chi.NewRouter()
	r.Use(httpmw.RequestID, httpmw.AccessLog(logger), httpmw.Recover(logger), httpmw.OriginCheck(allowed))
	notFound := func(w http.ResponseWriter, req *http.Request) {
		problem.Write(w, req, problem.NotFound("No such endpoint."))
	}
	r.NotFound(notFound)
	r.MethodNotAllowed(notFound)

	srv := &Server{d: d}
	r.Get("/v1/auth/oauth/{provider}/start", srv.OAuthStart)
	r.Get("/v1/auth/oauth/{provider}/callback", srv.OAuthCallback)
	r.Post("/v1/auth/oauth/{provider}/callback", srv.OAuthCallback)
	r.Post("/v1/mechanic/jobs/{assignment_id}/checkin", srv.MechanicCheckInJob)
	r.Post("/v1/mechanic/jobs/{assignment_id}/location", srv.MechanicPingLocation)
	r.Post("/v1/mechanic/jobs/{assignment_id}/complete", srv.MechanicCompleteJob)
	r.Get("/v1/me/bookings/{booking_id}/tracking", srv.MeGetBookingTracking)
	r.Post("/v1/public/launch-bookings", srv.PublicSubmitLaunchBooking)
	r.Get("/v1/public/reviews", srv.PublicListReviews)
	r.Get("/v1/me/reviewable-bookings", srv.MeListReviewableBookings)
	r.Post("/v1/me/bookings/{booking_id}/feedback", srv.MeSubmitFeedback)
	r.Post("/v1/me/booking-holds/{hold_id}/coupon-preview", srv.MePreviewHoldCoupon)

	return api.HandlerWithOptions(srv, api.ChiServerOptions{
		BaseRouter: r,
		ErrorHandlerFunc: func(w http.ResponseWriter, req *http.Request, _ error) {
			problem.Write(w, req, problem.Validation(problem.Field("request", "Path or query parameters are invalid.")))
		},
	})
}

func (s *Server) decode(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return problem.Validation(problem.Field("body", "Send a JSON body that matches the API contract."))
	}
	return nil
}

// principal resolves the session cookie. An empty audience accepts any audience.
func (s *Server) principal(r *http.Request, audience string) (identity.Principal, error) {
	c, err := r.Cookie(identity.SessionCookie)
	if err != nil {
		return identity.Principal{}, problem.Unauthenticated()
	}
	return s.d.Identity.Authenticate(r.Context(), c.Value, audience)
}

func (s *Server) setSessionCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name: identity.SessionCookie, Value: token, Path: "/", Expires: expires,
		HttpOnly: true, Secure: s.d.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: identity.SessionCookie, Value: "", Path: "/", Expires: time.Unix(0, 0), MaxAge: -1,
		HttpOnly: true, Secure: s.d.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func toUser(u users.Summary) api.UserSummary {
	roles := make([]api.Role, 0, len(u.Roles))
	for _, r := range u.Roles {
		roles = append(roles, api.Role(r))
	}
	var email *openapi_types.Email
	if u.Email != nil {
		e := openapi_types.Email(*u.Email)
		email = &e
	}
	return api.UserSummary{Id: u.ID, PhoneE164: u.PhoneE164, FullName: u.FullName, Email: email, Roles: roles}
}
