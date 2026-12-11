// Package serviceability implements S2-01: zone lookup (PostGIS polygon/radius + pincode) and launch lead capture.
package serviceability

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/platform/problem"
)

var (
	pincodeRe = regexp.MustCompile(`^[0-9]{6}$`)
	phoneRe   = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
)

type Zone struct {
	ID                uuid.UUID
	Code              string
	Name              string
	TravelChargePaise int64
	IsActive          bool
}

type CheckResult struct {
	Serviceable bool
	Zone        *Zone
	Reasons     []string
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) Check(ctx context.Context, lat, lng float64, pincode *string) (CheckResult, error) {
	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return CheckResult{}, problem.Validation(problem.Field("location", "Latitude must be between -90 and 90 and longitude between -180 and 180."))
	}
	var pin string
	if pincode != nil {
		pin = strings.TrimSpace(*pincode)
		if pin != "" && !pincodeRe.MatchString(pin) {
			return CheckResult{}, problem.Validation(problem.Field("pincode", "Pincode must be a 6-digit Indian postal code."))
		}
	}

	var z Zone
	err := s.pool.QueryRow(ctx, `
		SELECT id, code, name, travel_charge_paise, is_active
		FROM zones
		WHERE is_active = true
		  AND (
		    (boundary IS NOT NULL AND ST_Covers(boundary, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography))
		    OR (radius_m IS NOT NULL AND ST_DWithin(center, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, radius_m))
		  )
		ORDER BY priority ASC, id ASC
		LIMIT 1
	`, lng, lat).Scan(&z.ID, &z.Code, &z.Name, &z.TravelChargePaise, &z.IsActive)

	if errors.Is(err, pgx.ErrNoRows) && pin != "" {
		err = s.pool.QueryRow(ctx, `
			SELECT z.id, z.code, z.name, z.travel_charge_paise, z.is_active
			FROM zones z
			JOIN zone_pincodes zp ON zp.zone_id = z.id
			WHERE z.is_active = true AND zp.pincode = $1
			ORDER BY z.priority ASC, z.id ASC
			LIMIT 1
		`, pin).Scan(&z.ID, &z.Code, &z.Name, &z.TravelChargePaise, &z.IsActive)
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return CheckResult{
			Serviceable: false,
			Reasons:     []string{"OUT_OF_SERVICE_AREA"},
		}, nil
	}
	if err != nil {
		return CheckResult{}, err
	}

	return CheckResult{
		Serviceable: true,
		Zone:        &z,
	}, nil
}

type LeadInput struct {
	PhoneE164          string
	Pincode            *string
	Lat                *float64
	Lng                *float64
	ConsentGranted     bool
	ConsentTextVersion string
}

func (s *Service) CaptureLaunchLead(ctx context.Context, in LeadInput) (uuid.UUID, error) {
	phone := strings.TrimSpace(in.PhoneE164)
	if !phoneRe.MatchString(phone) {
		return uuid.Nil, problem.Validation(problem.Field("phone_e164", "Send a valid E.164 phone number (e.g. +919876543210)."))
	}
	if !in.ConsentGranted {
		return uuid.Nil, problem.Validation(problem.Field("consent_granted", "Explicit consent is required."))
	}
	ver := strings.TrimSpace(in.ConsentTextVersion)
	if ver == "" {
		ver = "v1"
	}
	var pin *string
	if in.Pincode != nil && strings.TrimSpace(*in.Pincode) != "" {
		p := strings.TrimSpace(*in.Pincode)
		if !pincodeRe.MatchString(p) {
			return uuid.Nil, problem.Validation(problem.Field("pincode", "Pincode must be 6 digits."))
		}
		pin = &p
	}

	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, err
	}

	if in.Lat != nil && in.Lng != nil {
		_, err = s.pool.Exec(ctx, `
			INSERT INTO launch_leads (id, phone_e164, pincode, location, consent_granted, consent_text_version)
			VALUES ($1, $2, $3, ST_SetSRID(ST_MakePoint($4, $5), 4326)::geography, true, $6)
		`, id, phone, pin, *in.Lng, *in.Lat, ver)
	} else {
		_, err = s.pool.Exec(ctx, `
			INSERT INTO launch_leads (id, phone_e164, pincode, consent_granted, consent_text_version)
			VALUES ($1, $2, $3, true, $4)
		`, id, phone, pin, ver)
	}
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}
