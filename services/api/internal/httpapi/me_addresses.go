package httpapi

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/addresses"
	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/identity"
	"github.com/groomygaadi/api/internal/platform/patch"
	"github.com/groomygaadi/api/internal/platform/problem"
)

// --- Customer saved addresses (audience CUSTOMER) ---

func (s *Server) MeListAddresses(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, identity.AudienceCustomer)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	items, err := s.d.Addresses.List(r.Context(), p.UserID)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) MeCreateAddress(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, identity.AudienceCustomer)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	var body api.MeCreateAddressJSONBody
	if err := s.decode(w, r, &body); err != nil {
		problem.Write(w, r, err)
		return
	}
	in := addresses.CreateInput{
		Label:             body.Label,
		Line1:             body.Line1,
		Line2:             body.Line2,
		Landmark:          body.Landmark,
		Pincode:           body.Pincode,
		Location:          body.Location,
		LocationAccuracyM: body.LocationAccuracyM,
		AccessNotes:       body.AccessNotes,
	}
	if body.GeocodeSource != nil {
		in.GeocodeSource = string(*body.GeocodeSource)
	}
	if body.IsDefault != nil {
		in.IsDefault = *body.IsDefault
	}
	a, err := s.d.Addresses.Create(r.Context(), p.UserID, in)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (s *Server) MeUpdateAddress(w http.ResponseWriter, r *http.Request, addressId uuid.UUID) {
	p, err := s.principal(r, identity.AudienceCustomer)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	raw, err := patch.Object(http.MaxBytesReader(w, r.Body, maxBodyBytes),
		"version", "label", "line1", "line2", "landmark", "pincode", "location", "geocode_source",
		"location_accuracy_m", "access_notes", "is_default")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	in, err := addresses.DecodeUpdate(raw)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	a, err := s.d.Addresses.Update(r.Context(), p.UserID, addressId, in)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) MeDeleteAddress(w http.ResponseWriter, r *http.Request, addressId uuid.UUID) {
	p, err := s.principal(r, identity.AudienceCustomer)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	if err := s.d.Addresses.Archive(r.Context(), p.UserID, addressId); err != nil {
		problem.Write(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
