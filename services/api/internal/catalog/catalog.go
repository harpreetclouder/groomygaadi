// Package catalog serves the public, read-only service catalogue and vehicle makes/models.
package catalog

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/platform/problem"
)

type Make struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

type Model struct {
	ID      uuid.UUID `json:"id"`
	MakeID  uuid.UUID `json:"make_id"`
	Name    string    `json:"name"`
	Slug    string    `json:"slug"`
	Segment string    `json:"segment"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) Categories(ctx context.Context) ([]api.ServiceCategory, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, slug, name, description, sort_order, is_active FROM service_categories
		WHERE is_active ORDER BY sort_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []api.ServiceCategory{}
	for rows.Next() {
		var c api.ServiceCategory
		if err := rows.Scan(&c.Id, &c.Slug, &c.Name, &c.Description, &c.SortOrder, &c.IsActive); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

const serviceSelect = `
	SELECT s.id, s.category_id, s.slug, s.name, s.short_description, s.duration_minutes,
	       s.doorstep_available, s.workshop_required, s.starting_price_paise, s.is_draft_business_data,
	       s.inclusions, s.faqs, w.duration_days
	FROM services s
	JOIN service_categories c ON c.id = s.category_id
	LEFT JOIN warranty_policies w ON w.id = s.warranty_policy_id`

type scanner interface {
	Scan(dest ...any) error
}

func scanService(row scanner) (api.ServiceSummary, error) {
	var (
		ss                  api.ServiceSummary
		inclusions, faqsRaw []byte
		warranty            *int
	)
	if err := row.Scan(&ss.Id, &ss.CategoryId, &ss.Slug, &ss.Name, &ss.Description, &ss.DurationMinutes,
		&ss.DoorstepAvailable, &ss.WorkshopRequired, &ss.StartingPricePaise, &ss.IsDraftBusinessData,
		&inclusions, &faqsRaw, &warranty); err != nil {
		return api.ServiceSummary{}, err
	}
	if len(inclusions) > 0 {
		if err := json.Unmarshal(inclusions, &ss.Inclusions); err != nil {
			return api.ServiceSummary{}, err
		}
	}
	if len(faqsRaw) > 0 {
		if err := json.Unmarshal(faqsRaw, &ss.Faqs); err != nil {
			return api.ServiceSummary{}, err
		}
	}
	ss.WarrantyDays = warranty
	return ss, nil
}

func (s *Service) Services(ctx context.Context, categoryID *uuid.UUID) ([]api.ServiceSummary, error) {
	rows, err := s.pool.Query(ctx, serviceSelect+`
		WHERE s.is_active AND c.is_active AND ($1::uuid IS NULL OR s.category_id = $1)
		ORDER BY s.sort_order, s.name`, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []api.ServiceSummary{}
	for rows.Next() {
		ss, err := scanService(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ss)
	}
	return out, rows.Err()
}

// Service returns one active service. When modelID is given, the starting price is replaced by the labour rate for
// that model's segment (segment-specific rule first, then the generic rule). Fuel-specific rules are not applied yet.
func (s *Service) Service(ctx context.Context, serviceID uuid.UUID, modelID *uuid.UUID) (api.ServiceSummary, error) {
	ss, err := scanService(s.pool.QueryRow(ctx,
		serviceSelect+` WHERE s.id = $1 AND s.is_active AND c.is_active`, serviceID))
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ServiceSummary{}, problem.NotFound("Service not found.")
	}
	if err != nil {
		return api.ServiceSummary{}, err
	}
	if modelID == nil {
		return ss, nil
	}

	var segment string
	err = s.pool.QueryRow(ctx, `SELECT segment FROM vehicle_models WHERE id = $1 AND is_active`, *modelID).Scan(&segment)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ServiceSummary{}, problem.NotFound("Vehicle model not found.")
	}
	if err != nil {
		return api.ServiceSummary{}, err
	}

	var amount int64
	err = s.pool.QueryRow(ctx, `
		SELECT amount_paise FROM price_rules
		WHERE service_id = $1 AND line_kind = 'LABOUR' AND is_active
		  AND (segment IS NULL OR segment = $2)
		  AND effective_from <= CURRENT_DATE AND (effective_to IS NULL OR effective_to > CURRENT_DATE)
		ORDER BY (segment IS NULL) LIMIT 1`, serviceID, segment).Scan(&amount)
	if errors.Is(err, pgx.ErrNoRows) {
		return ss, nil
	}
	if err != nil {
		return api.ServiceSummary{}, err
	}
	ss.StartingPricePaise = &amount
	return ss, nil
}

func (s *Service) Makes(ctx context.Context) ([]Make, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name::text, slug FROM vehicle_makes WHERE is_active ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Make{}
	for rows.Next() {
		var m Make
		if err := rows.Scan(&m.ID, &m.Name, &m.Slug); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Service) Models(ctx context.Context, makeID uuid.UUID) ([]Model, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT m.id, m.make_id, m.name::text, m.slug, m.segment FROM vehicle_models m
		JOIN vehicle_makes mk ON mk.id = m.make_id
		WHERE m.make_id = $1 AND m.is_active AND mk.is_active ORDER BY m.name`, makeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Model{}
	for rows.Next() {
		var m Model
		if err := rows.Scan(&m.ID, &m.MakeID, &m.Name, &m.Slug, &m.Segment); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
