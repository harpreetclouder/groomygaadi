package httpapi

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/identity"
	"github.com/groomygaadi/api/internal/platform/problem"
)

func (s *Server) SystemHealthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) SystemReadyz(w http.ResponseWriter, r *http.Request) {
	if err := s.d.Pool.Ping(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) AuthRequestOtp(w http.ResponseWriter, r *http.Request) {
	var body api.AuthRequestOtpJSONBody
	if err := s.decode(w, r, &body); err != nil {
		problem.Write(w, r, err)
		return
	}
	if err := s.d.Identity.RequestOTP(r.Context(), body.PhoneE164, string(body.Audience), clientIP(r), r.UserAgent()); err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]int{"resend_after_seconds": identity.ResendCooldownSeconds})
}

func (s *Server) AuthVerifyOtp(w http.ResponseWriter, r *http.Request) {
	var body api.AuthVerifyOtpJSONBody
	if err := s.decode(w, r, &body); err != nil {
		problem.Write(w, r, err)
		return
	}
	deviceLabel := ""
	if body.DeviceLabel != nil {
		deviceLabel = *body.DeviceLabel
	}
	var link *identity.OAuthIdentity
	if string(body.Audience) == identity.AudienceCustomer {
		if c, cookieErr := r.Cookie(identity.OAuthPendingCookie); cookieErr == nil {
			if id, openErr := s.d.Identity.OpenOAuthPending(c.Value, time.Now()); openErr == nil {
				link = &id
			}
		}
	}
	login, err := s.d.Identity.VerifyOTP(r.Context(), body.PhoneE164, string(body.Audience), body.Code,
		deviceLabel, clientIP(r), r.UserAgent(), link)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	s.clearPendingCookie(w)
	s.setSessionCookie(w, login.Token, login.ExpiresAt)
	writeJSON(w, http.StatusOK, toUser(login.User))
}

func (s *Server) AuthLogout(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	if err := s.d.Identity.Logout(r.Context(), p); err != nil {
		problem.Write(w, r, err)
		return
	}
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) AuthListSessions(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	views, err := s.d.Identity.ListSessions(r.Context(), p)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	items := make([]api.Session, 0, len(views))
	for _, v := range views {
		items = append(items, api.Session{
			Id: v.ID, Audience: api.SessionAudience(v.Audience), DeviceLabel: v.DeviceLabel, Ip: v.IP,
			CreatedAt: v.CreatedAt, LastSeenAt: v.LastSeenAt, ExpiresAt: v.ExpiresAt, IsCurrent: v.IsCurrent,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) AuthRevokeOtherSessions(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	if err := s.d.Identity.RevokeOthers(r.Context(), p); err != nil {
		problem.Write(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) AuthRevokeSession(w http.ResponseWriter, r *http.Request, sessionId uuid.UUID) {
	p, err := s.principal(r, "")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	if sessionId == p.SessionID {
		// Revoking the current session is a logout: clear the cookie as well.
		if err := s.d.Identity.Logout(r.Context(), p); err != nil {
			problem.Write(w, r, err)
			return
		}
		s.clearSessionCookie(w)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err := s.d.Identity.RevokeSession(r.Context(), p, sessionId); err != nil {
		problem.Write(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
