package httpapi

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/platform/problem"
)

func (s *Server) MechanicGetMe(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "MECHANIC")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	m, err := s.d.Mechanics.GetByUserID(r.Context(), p.UserID)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) MechanicSetAvailability(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, "MECHANIC")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	var body struct {
		Availability string `json:"availability"`
	}
	if err := s.decode(w, r, &body); err != nil {
		problem.Write(w, r, err)
		return
	}
	m, err := s.d.Mechanics.SetAvailability(r.Context(), p.UserID, body.Availability)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) MechanicGetJob(w http.ResponseWriter, r *http.Request, assignmentId api.Uuid) {
	p, err := s.principal(r, "MECHANIC")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	j, err := s.d.Dispatch.GetMechanicJob(r.Context(), p.UserID, assignmentId)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, j)
}

func (s *Server) OpsListMechanics(w http.ResponseWriter, r *http.Request) {
	if _, err := s.principal(r, "STAFF"); err != nil {
		problem.Write(w, r, err)
		return
	}
	items, err := s.d.Mechanics.List(r.Context(), 50)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) OpsCreateMechanic(w http.ResponseWriter, r *http.Request) {
	if _, err := s.principal(r, "STAFF"); err != nil {
		problem.Write(w, r, err)
		return
	}
	var body struct {
		UserID       uuid.UUID `json:"user_id"`
		EmployeeCode *string   `json:"employee_code"`
	}
	if err := s.decode(w, r, &body); err != nil {
		problem.Write(w, r, err)
		return
	}
	if body.UserID == uuid.Nil {
		problem.Write(w, r, problem.Validation(problem.Field("user_id", "user_id is required.")))
		return
	}
	m, err := s.d.Mechanics.Create(r.Context(), body.UserID, body.EmployeeCode)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (s *Server) OpsVerifyMechanic(w http.ResponseWriter, r *http.Request, mechanicId api.Uuid) {
	p, err := s.principal(r, "STAFF")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	_ = s.decode(w, r, &body)
	m, err := s.d.Mechanics.Verify(r.Context(), mechanicId, p.UserID, body.Status)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}
