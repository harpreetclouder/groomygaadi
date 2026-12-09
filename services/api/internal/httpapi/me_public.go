package httpapi

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/customers"
	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/identity"
	"github.com/groomygaadi/api/internal/platform/patch"
	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/vehicles"
)

// --- Customer (audience CUSTOMER) ---

func (s *Server) MeGetProfile(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, identity.AudienceCustomer)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	u, err := s.d.Customers.Profile(r.Context(), p.UserID)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toUser(u))
}

func (s *Server) MeUpdateProfile(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, identity.AudienceCustomer)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	raw, err := patch.Object(http.MaxBytesReader(w, r.Body, maxBodyBytes), "full_name", "email")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	in, err := customers.DecodeProfilePatch(raw)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	u, err := s.d.Customers.UpdateProfile(r.Context(), p.UserID, in)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toUser(u))
}

func (s *Server) MeListVehicles(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, identity.AudienceCustomer)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	items, err := s.d.Vehicles.List(r.Context(), p.UserID)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) MeCreateVehicle(w http.ResponseWriter, r *http.Request) {
	p, err := s.principal(r, identity.AudienceCustomer)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	var body api.MeCreateVehicleJSONBody
	if err := s.decode(w, r, &body); err != nil {
		problem.Write(w, r, err)
		return
	}
	v, err := s.d.Vehicles.Create(r.Context(), p.UserID, vehicles.CreateInput{
		ModelID:            body.ModelId,
		RegistrationNumber: body.RegistrationNumber,
		Variant:            body.Variant,
		ManufactureYear:    body.ManufactureYear,
		FuelType:           string(body.FuelType),
		Transmission:       string(body.Transmission),
		OdometerKm:         body.OdometerKm,
		Colour:             body.Colour,
		Nickname:           body.Nickname,
	})
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (s *Server) MeUpdateVehicle(w http.ResponseWriter, r *http.Request, vehicleId uuid.UUID) {
	p, err := s.principal(r, identity.AudienceCustomer)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	raw, err := patch.Object(http.MaxBytesReader(w, r.Body, maxBodyBytes),
		"version", "model_id", "registration_number", "variant", "manufacture_year", "fuel_type",
		"transmission", "odometer_km", "colour", "nickname")
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	in, err := vehicles.DecodeUpdate(raw)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	v, err := s.d.Vehicles.Update(r.Context(), p.UserID, vehicleId, in)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) MeArchiveVehicle(w http.ResponseWriter, r *http.Request, vehicleId uuid.UUID) {
	p, err := s.principal(r, identity.AudienceCustomer)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	if err := s.d.Vehicles.Archive(r.Context(), p.UserID, vehicleId); err != nil {
		problem.Write(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Public catalogue (no authentication) ---

func (s *Server) PublicListCategories(w http.ResponseWriter, r *http.Request) {
	items, err := s.d.Catalog.Categories(r.Context())
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) PublicListServices(w http.ResponseWriter, r *http.Request, params api.PublicListServicesParams) {
	if params.ZoneId != nil {
		// Zone filtering needs serviceability, which ships in Sprint 2. Refuse rather than return unfiltered data.
		problem.Write(w, r, problem.Validation(problem.Field("query.zone_id", "Zone filtering is not available yet.")))
		return
	}
	items, err := s.d.Catalog.Services(r.Context(), params.CategoryId)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) PublicGetService(w http.ResponseWriter, r *http.Request, serviceId uuid.UUID, params api.PublicGetServiceParams) {
	svc, err := s.d.Catalog.Service(r.Context(), serviceId, params.VehicleModelId)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, svc)
}

func (s *Server) PublicListVehicleMakes(w http.ResponseWriter, r *http.Request) {
	items, err := s.d.Catalog.Makes(r.Context())
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) PublicListVehicleModels(w http.ResponseWriter, r *http.Request, makeId uuid.UUID) {
	items, err := s.d.Catalog.Models(r.Context(), makeId)
	if err != nil {
		problem.Write(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
