package httpapi

import (
	"net/http"

	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/serviceability"
)

func (s *Server) PublicCheckServiceability(w http.ResponseWriter, r *http.Request) {
	var body api.PublicCheckServiceabilityJSONRequestBody
	if err := s.decode(w, r, &body); err != nil {
		problem.Write(w, r, err)
		return
	}
	res, err := s.d.Serviceability.Check(r.Context(), body.Location.Lat, body.Location.Lng, body.Pincode)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	out := struct {
		Serviceable bool      `json:"serviceable"`
		Zone        *api.Zone `json:"zone,omitempty"`
		Reasons     []string  `json:"reasons,omitempty"`
	}{
		Serviceable: res.Serviceable,
		Reasons:     res.Reasons,
	}
	if res.Zone != nil {
		out.Zone = &api.Zone{
			Id:                res.Zone.ID,
			Code:              res.Zone.Code,
			Name:              res.Zone.Name,
			TravelChargePaise: res.Zone.TravelChargePaise,
			IsActive:          res.Zone.IsActive,
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) PublicCaptureLaunchLead(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PhoneE164          string        `json:"phone_e164"`
		Pincode            *string       `json:"pincode,omitempty"`
		Location           *api.GeoPoint `json:"location,omitempty"`
		ConsentGranted     bool          `json:"consent_granted"`
		ConsentTextVersion string        `json:"consent_text_version"`
	}
	if err := s.decode(w, r, &body); err != nil {
		problem.Write(w, r, err)
		return
	}
	in := serviceability.LeadInput{
		PhoneE164:          body.PhoneE164,
		Pincode:            body.Pincode,
		ConsentGranted:     body.ConsentGranted,
		ConsentTextVersion: body.ConsentTextVersion,
	}
	if body.Location != nil {
		lat, lng := body.Location.Lat, body.Location.Lng
		in.Lat, in.Lng = &lat, &lng
	}
	id, err := s.d.Serviceability.CaptureLaunchLead(r.Context(), in)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}
