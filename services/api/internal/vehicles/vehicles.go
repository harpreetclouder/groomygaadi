// Package vehicles implements customer vehicle CRUD. Every query is scoped to the caller's customer id, so
// another customer's vehicle returns NOT_FOUND rather than leaking existence (no IDOR).
package vehicles

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/customers"
	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/platform/audit"
	"github.com/groomygaadi/api/internal/platform/db"
	"github.com/groomygaadi/api/internal/platform/patch"
	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/platform/reqid"
)

var (
	fuelTypes     = map[string]bool{"PETROL": true, "DIESEL": true, "CNG": true, "EV": true, "HYBRID": true, "LPG": true}
	transmissions = map[string]bool{"MANUAL": true, "AUTOMATIC": true, "AMT": true, "CVT": true, "DCT": true, "IMT": true}
	nonAlnum      = regexp.MustCompile(`[^A-Za-z0-9]`)
)

type CreateInput struct {
	ModelID            uuid.UUID
	RegistrationNumber string
	Variant            *string
	ManufactureYear    *int
	FuelType           string
	Transmission       string
	OdometerKm         *int
	Colour             *string
	Nickname           *string
}

type UpdateInput struct {
	Version            int
	ModelID            patch.Opt[uuid.UUID]
	RegistrationNumber patch.Opt[string]
	Variant            patch.Opt[string]
	ManufactureYear    patch.Opt[int]
	FuelType           patch.Opt[string]
	Transmission       patch.Opt[string]
	OdometerKm         patch.Opt[int]
	Colour             patch.Opt[string]
	Nickname           patch.Opt[string]
}

// DecodeUpdate converts a raw PATCH body. version is required so stale edits are detected (VERSION_CONFLICT).
func DecodeUpdate(raw map[string]json.RawMessage) (UpdateInput, error) {
	var (
		in  UpdateInput
		err error
	)
	if in.ModelID, err = patch.Field[uuid.UUID](raw, "model_id"); err != nil {
		return in, err
	}
	if in.RegistrationNumber, err = patch.Field[string](raw, "registration_number"); err != nil {
		return in, err
	}
	if in.Variant, err = patch.Field[string](raw, "variant"); err != nil {
		return in, err
	}
	if in.ManufactureYear, err = patch.Field[int](raw, "manufacture_year"); err != nil {
		return in, err
	}
	if in.FuelType, err = patch.Field[string](raw, "fuel_type"); err != nil {
		return in, err
	}
	if in.Transmission, err = patch.Field[string](raw, "transmission"); err != nil {
		return in, err
	}
	if in.OdometerKm, err = patch.Field[int](raw, "odometer_km"); err != nil {
		return in, err
	}
	if in.Colour, err = patch.Field[string](raw, "colour"); err != nil {
		return in, err
	}
	if in.Nickname, err = patch.Field[string](raw, "nickname"); err != nil {
		return in, err
	}
	v, err := patch.Field[int](raw, "version")
	if err != nil {
		return in, err
	}
	if v.Val == nil {
		return in, problem.Validation(problem.Field("body.version", "Send the version you last read."))
	}
	in.Version = *v.Val
	return in, nil
}

// values is the complete, validated vehicle state written to the database.
type values struct {
	modelID uuid.UUID
	reg     string
	variant *string
	year    *int
	fuel    string
	trans   string
	odo     *int
	colour  *string
	nick    *string
}

func cleanOptional(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}

func (v *values) normalise() {
	v.reg = strings.TrimSpace(v.reg)
	v.variant = cleanOptional(v.variant)
	v.colour = cleanOptional(v.colour)
	v.nick = cleanOptional(v.nick)
}

func (v values) validate() error {
	var fields []api.FieldError
	norm := nonAlnum.ReplaceAllString(strings.ToUpper(v.reg), "")
	if len(norm) < 4 || len(norm) > 12 || len(v.reg) > 20 {
		fields = append(fields, problem.Field("body.registration_number", "Enter 4 to 12 letters and digits."))
	}
	if !fuelTypes[v.fuel] {
		fields = append(fields, problem.Field("body.fuel_type", "Choose a fuel type from the list."))
	}
	if !transmissions[v.trans] {
		fields = append(fields, problem.Field("body.transmission", "Choose a transmission from the list."))
	}
	if v.year != nil && (*v.year < 1980 || *v.year > 2100) {
		fields = append(fields, problem.Field("body.manufacture_year", "Enter a year between 1980 and 2100."))
	}
	if v.odo != nil && (*v.odo < 0 || *v.odo > 2000000) {
		fields = append(fields, problem.Field("body.odometer_km", "Enter a value between 0 and 2,000,000 km."))
	}
	if v.variant != nil && utf8.RuneCountInString(*v.variant) > 80 {
		fields = append(fields, problem.Field("body.variant", "Use at most 80 characters."))
	}
	if v.colour != nil && utf8.RuneCountInString(*v.colour) > 40 {
		fields = append(fields, problem.Field("body.colour", "Use at most 40 characters."))
	}
	if v.nick != nil && utf8.RuneCountInString(*v.nick) > 60 {
		fields = append(fields, problem.Field("body.nickname", "Use at most 60 characters."))
	}
	if len(fields) > 0 {
		return problem.Validation(fields...)
	}
	return nil
}

// vehicleSelect joins make and model so responses carry names and the pricing segment (derived from the model).
const vehicleSelect = `
	SELECT v.id, v.model_id, m.name::text, mk.name::text, m.segment, v.registration_number, v.variant,
	       v.manufacture_year::int, v.fuel_type, v.transmission, v.odometer_km, v.colour, v.nickname, v.version
	FROM vehicles v
	JOIN vehicle_models m ON m.id = v.model_id
	JOIN vehicle_makes mk ON mk.id = m.make_id`

type scanner interface {
	Scan(dest ...any) error
}

func scanVehicle(row scanner) (api.Vehicle, error) {
	var (
		v                    api.Vehicle
		modelName, makeName  string
		segment, fuel, trans string
		year, odo            *int32
		version              int32
	)
	err := row.Scan(&v.Id, &v.ModelId, &modelName, &makeName, &segment, &v.RegistrationNumber, &v.Variant,
		&year, &fuel, &trans, &odo, &v.Colour, &v.Nickname, &version)
	if err != nil {
		return api.Vehicle{}, err
	}
	v.ModelName = &modelName
	v.MakeName = &makeName
	v.Segment = api.VehicleSegment(segment)
	v.FuelType = api.FuelType(fuel)
	v.Transmission = api.Transmission(trans)
	if year != nil {
		y := int(*year)
		v.ManufactureYear = &y
	}
	if odo != nil {
		o := int(*odo)
		v.OdometerKm = &o
	}
	v.Version = int(version)
	return v, nil
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]api.Vehicle, error) {
	custID, err := customers.IDForUser(ctx, s.pool, userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx,
		vehicleSelect+` WHERE v.customer_id = $1 AND v.archived_at IS NULL ORDER BY v.created_at, v.id`, custID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []api.Vehicle{}
	for rows.Next() {
		v, err := scanVehicle(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, in CreateInput) (api.Vehicle, error) {
	v := values{
		modelID: in.ModelID, reg: in.RegistrationNumber, variant: in.Variant, year: in.ManufactureYear,
		fuel: in.FuelType, trans: in.Transmission, odo: in.OdometerKm, colour: in.Colour, nick: in.Nickname,
	}
	v.normalise()
	if err := v.validate(); err != nil {
		return api.Vehicle{}, err
	}

	vehicleID := uuid.Must(uuid.NewV7())
	err := db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		custID, err := customers.IDForUser(ctx, tx, userID)
		if err != nil {
			return err
		}
		if err := requireActiveModel(ctx, tx, v.modelID); err != nil {
			return err
		}
		now := time.Now()
		var odoAt *time.Time
		if v.odo != nil {
			odoAt = &now
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO vehicles (id, customer_id, model_id, registration_number, variant, manufacture_year, fuel_type,
			                      transmission, odometer_km, odometer_recorded_at, colour, nickname, created_at, updated_at, version)
			VALUES ($1, $2, $3, $4, $5, $6::smallint, $7, $8, $9::int, $10::timestamptz, $11, $12, $13, $13, 1)`,
			vehicleID, custID, v.modelID, v.reg, v.variant, v.year, v.fuel, v.trans, v.odo, odoAt, v.colour, v.nick, now)
		if db.IsUniqueViolation(err) {
			return duplicateRegistration()
		}
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &userID, Action: "vehicle.created", EntityType: "vehicle", EntityID: &vehicleID,
			RequestID: reqid.From(ctx),
		})
	})
	if err != nil {
		return api.Vehicle{}, err
	}
	return get(ctx, s.pool, vehicleID)
}

func (s *Service) Update(ctx context.Context, userID, vehicleID uuid.UUID, in UpdateInput) (api.Vehicle, error) {
	err := db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		custID, err := customers.IDForUser(ctx, tx, userID)
		if err != nil {
			return err
		}
		v, version, err := loadForUpdate(ctx, tx, custID, vehicleID)
		if err != nil {
			return err
		}
		if in.Version != version {
			return problem.Conflict(problem.CodeVersionConflict, "This vehicle was changed elsewhere. Reload and try again.")
		}
		if err := applyPatch(&v, in); err != nil {
			return err
		}
		v.normalise()
		if err := v.validate(); err != nil {
			return err
		}
		if in.ModelID.Set {
			if err := requireActiveModel(ctx, tx, v.modelID); err != nil {
				return err
			}
		}
		now := time.Now()
		var odoAt *time.Time
		if in.OdometerKm.Set && v.odo != nil {
			odoAt = &now
		}
		_, err = tx.Exec(ctx, `
			UPDATE vehicles SET model_id = $2, registration_number = $3, variant = $4, manufacture_year = $5::smallint,
			       fuel_type = $6, transmission = $7, odometer_km = $8::int,
			       odometer_recorded_at = CASE WHEN $9::bool THEN $10::timestamptz ELSE odometer_recorded_at END,
			       colour = $11, nickname = $12, updated_at = $13, version = version + 1
			WHERE id = $1`,
			vehicleID, v.modelID, v.reg, v.variant, v.year, v.fuel, v.trans, v.odo, in.OdometerKm.Set, odoAt,
			v.colour, v.nick, now)
		if db.IsUniqueViolation(err) {
			return duplicateRegistration()
		}
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &userID, Action: "vehicle.updated", EntityType: "vehicle", EntityID: &vehicleID,
			RequestID: reqid.From(ctx),
		})
	})
	if err != nil {
		return api.Vehicle{}, err
	}
	return get(ctx, s.pool, vehicleID)
}

func (s *Service) Archive(ctx context.Context, userID, vehicleID uuid.UUID) error {
	return db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		custID, err := customers.IDForUser(ctx, tx, userID)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE vehicles SET archived_at = now(), updated_at = now(), version = version + 1
			WHERE id = $1 AND customer_id = $2 AND archived_at IS NULL`, vehicleID, custID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return problem.NotFound("Vehicle not found.")
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &userID, Action: "vehicle.archived", EntityType: "vehicle", EntityID: &vehicleID,
			RequestID: reqid.From(ctx),
		})
	})
}

func get(ctx context.Context, q db.Querier, id uuid.UUID) (api.Vehicle, error) {
	return scanVehicle(q.QueryRow(ctx, vehicleSelect+` WHERE v.id = $1`, id))
}

func loadForUpdate(ctx context.Context, tx pgx.Tx, custID, vehicleID uuid.UUID) (values, int, error) {
	var (
		v                     values
		year, odo             *int32
		variant, colour, nick *string
		version               int32
	)
	err := tx.QueryRow(ctx, `
		SELECT model_id, registration_number, variant, manufacture_year::int, fuel_type, transmission,
		       odometer_km, colour, nickname, version
		FROM vehicles WHERE id = $1 AND customer_id = $2 AND archived_at IS NULL FOR UPDATE`,
		vehicleID, custID).
		Scan(&v.modelID, &v.reg, &variant, &year, &v.fuel, &v.trans, &odo, &colour, &nick, &version)
	if errors.Is(err, pgx.ErrNoRows) {
		return values{}, 0, problem.NotFound("Vehicle not found.")
	}
	if err != nil {
		return values{}, 0, fmt.Errorf("lock vehicle: %w", err)
	}
	v.variant, v.colour, v.nick = variant, colour, nick
	if year != nil {
		y := int(*year)
		v.year = &y
	}
	if odo != nil {
		o := int(*odo)
		v.odo = &o
	}
	return v, int(version), nil
}

func applyPatch(v *values, in UpdateInput) error {
	if err := setRequired(&v.modelID, in.ModelID, "body.model_id"); err != nil {
		return err
	}
	if err := setRequired(&v.reg, in.RegistrationNumber, "body.registration_number"); err != nil {
		return err
	}
	if err := setRequired(&v.fuel, in.FuelType, "body.fuel_type"); err != nil {
		return err
	}
	if err := setRequired(&v.trans, in.Transmission, "body.transmission"); err != nil {
		return err
	}
	setOptional(&v.variant, in.Variant)
	setOptional(&v.year, in.ManufactureYear)
	setOptional(&v.odo, in.OdometerKm)
	setOptional(&v.colour, in.Colour)
	setOptional(&v.nick, in.Nickname)
	return nil
}

func setRequired[T any](dst *T, p patch.Opt[T], field string) error {
	if !p.Set {
		return nil
	}
	if p.Val == nil {
		return problem.Validation(problem.Field(field, "This field cannot be empty."))
	}
	*dst = *p.Val
	return nil
}

func setOptional[T any](dst **T, p patch.Opt[T]) {
	if p.Set {
		*dst = p.Val
	}
}

func requireActiveModel(ctx context.Context, q db.Querier, modelID uuid.UUID) error {
	var ok bool
	if err := q.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM vehicle_models m JOIN vehicle_makes mk ON mk.id = m.make_id
		               WHERE m.id = $1 AND m.is_active AND mk.is_active)`, modelID).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return problem.Validation(problem.Field("body.model_id", "Choose a vehicle model from the catalogue."))
	}
	return nil
}

func duplicateRegistration() error {
	return problem.Conflict(problem.CodeAlreadyExists, "This registration number is already on your account.")
}
