package httpapi

import (
	"net/http"

	"github.com/groomygaadi/api/internal/notifications"
	"github.com/groomygaadi/api/internal/platform/problem"
)

func (s *Server) MeListNotifications(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "CUSTOMER")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	items, err := s.d.Notifications.ListForUser(r.Context(), p.UserID, 20)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) MeGetConsents(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "CUSTOMER")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	items, err := s.d.Notifications.ListConsents(r.Context(), p.UserID)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) MeUpdateConsents(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "CUSTOMER")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	var body notifications.ConsentInput
	if err := s.decode(w, r, &body); err != nil {
		problem.Write(w, r, err)
		return
	}
	c, err := s.d.Notifications.RecordConsent(r.Context(), p.UserID, body)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}
