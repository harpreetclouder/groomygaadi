// Package addresses implements customer saved addresses. Every query is scoped to the caller's customer id, so
// another customer's address returns NOT_FOUND (no IDOR). The pin is stored as a PostGIS geography point; it is
// authoritative for serviceability (Sprint 2). A customer has at most one active default, enforced by a partial
// unique index, so the default is always cleared before another row is promoted.
package addresses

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

// maxActive bounds how many saved addresses one customer can hold.
const maxActive = 10

var (
	pincodeRe = regexp.MustCompile(`^[1-9][0-9]{5}$`)
	sources   = map[string]bool{"PIN_DROP": true, "DEVICE_GPS": true}
)

// CreateInput is a validated-by-decoder create request.
type CreateInput struct {
	Label             string
	Line1             string
	Line2             *string
	Landmark          *string
	Pincode           string
	Location          api.GeoPoint
	GeocodeSource     string // empty means DEVICE_GPS
	LocationAccuracyM *int
	AccessNotes       *string
	IsDefault         bool
}

// UpdateInput is a PATCH body. Version is required so stale edits are rejected (VERSION_CONFLICT).
type UpdateInput struct {
	Version           int
	Label             patch.Opt[string]
	Line1             patch.Opt[string]
	Line2             patch.Opt[string]
	Landmark          patch.Opt[string]
	Pincode           patch.Opt[string]
	Location          patch.Opt[api.GeoPoint]
	GeocodeSource     patch.Opt[string]
	LocationAccuracyM patch.Opt[int]
	AccessNotes       patch.Opt[string]
	IsDefault         patch.Opt[bool]
}

// DecodeUpdate converts a raw PATCH body into UpdateInput.
func DecodeUpdate(raw map[string]json.RawMessage) (UpdateInput, error) {
	var (
		in  UpdateInput
		err error
	)
	if in.Label, err = patch.Field[string](raw, "label"); err != nil {
		return in, err
	}
	if in.Line1, err = patch.Field[string](raw, "line1"); err != nil {
		return in, err
	}
	if in.Line2, err = patch.Field[string](raw, "line2"); err != nil {
		return in, err
	}
	if in.Landmark, err = patch.Field[string](raw, "landmark"); err != nil {
		return in, err
	}
	if in.Pincode, err = patch.Field[string](raw, "pincode"); err != nil {
		return in, err
	}
	if in.Location, err = patch.Field[api.GeoPoint](raw, "location"); err != nil {
		return in, err
	}
	if in.GeocodeSource, err = patch.Field[string](raw, "geocode_source"); err != nil {
		return in, err
	}
	if in.LocationAccuracyM, err = patch.Field[int](raw, "location_accuracy_m"); err != nil {
		return in, err
	}
	if in.AccessNotes, err = patch.Field[string](raw, "access_notes"); err != nil {
		return in, err
	}
	if in.IsDefault, err = patch.Field[bool](raw, "is_default"); err != nil {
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

// values is the complete, validated address state written to the database.
type values struct {
	label, line1, pincode  string
	line2, landmark, notes *string
	loc                    api.GeoPoint
	source                 string
	accuracy               *int
	isDefault              bool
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
	v.label = strings.TrimSpace(v.label)
	v.line1 = strings.TrimSpace(v.line1)
	v.pincode = strings.TrimSpace(v.pincode)
	v.line2 = cleanOptional(v.line2)
	v.landmark = cleanOptional(v.landmark)
	v.notes = cleanOptional(v.notes)
	if v.source == "" {
		v.source = "DEVICE_GPS"
	}
}

func (v values) validate() error {
	var fields []api.FieldError
	if n := utf8.RuneCountInString(v.label); n < 1 || n > 40 {
		fields = append(fields, problem.Field("body.label", "Use 1 to 40 characters, for example Home or Office."))
	}
	if n := utf8.RuneCountInString(v.line1); n < 1 || n > 200 {
		fields = append(fields, problem.Field("body.line1", "Enter the house or building and street."))
	}
	if !pincodeRe.MatchString(v.pincode) {
		fields = append(fields, problem.Field("body.pincode", "Enter a valid 6-digit pincode."))
	}
	if v.line2 != nil && utf8.RuneCountInString(*v.line2) > 200 {
		fields = append(fields, problem.Field("body.line2", "Use at most 200 characters."))
	}
	if v.landmark != nil && utf8.RuneCountInString(*v.landmark) > 120 {
		fields = append(fields, problem.Field("body.landmark", "Use at most 120 characters."))
	}
	if v.notes != nil && utf8.RuneCountInString(*v.notes) > 500 {
		fields = append(fields, problem.Field("body.access_notes", "Use at most 500 characters."))
	}
	if v.loc.Lat < -90 || v.loc.Lat > 90 || v.loc.Lng < -180 || v.loc.Lng > 180 ||
		(v.loc.Lat == 0 && v.loc.Lng == 0) {
		fields = append(fields, problem.Field("body.location", "Pin the address on the map or use your current location."))
	}
	if !sources[v.source] {
		fields = append(fields, problem.Field("body.geocode_source", "Choose PIN_DROP or DEVICE_GPS."))
	}
	if v.accuracy != nil && *v.accuracy < 0 {
		fields = append(fields, problem.Field("body.location_accuracy_m", "Accuracy cannot be negative."))
	}
	if len(fields) > 0 {
		return problem.Validation(fields...)
	}
	return nil
}

// applyPatch merges a PATCH into the current state. Required fields reject null; optional fields accept null.
func applyPatch(v *values, in UpdateInput) error {
	if err := setRequired(&v.label, in.Label, "body.label"); err != nil {
		return err
	}
	if err := setRequired(&v.line1, in.Line1, "body.line1"); err != nil {
		return err
	}
	if err := setRequired(&v.pincode, in.Pincode, "body.pincode"); err != nil {
		return err
	}
	if err := setRequired(&v.loc, in.Location, "body.location"); err != nil {
		return err
	}
	if err := setRequired(&v.isDefault, in.IsDefault, "body.is_default"); err != nil {
		return err
	}
	if in.Location.Set && !in.GeocodeSource.Set {
		v.source = "DEVICE_GPS" // a new pin defaults to device GPS unless the client says otherwise
	}
	if err := setRequired(&v.source, in.GeocodeSource, "body.geocode_source"); err != nil {
		return err
	}
	if in.Location.Set && !in.LocationAccuracyM.Set {
		v.accuracy = nil // accuracy belonged to the previous pin
	}
	setOptional(&v.line2, in.Line2)
	setOptional(&v.landmark, in.Landmark)
	setOptional(&v.notes, in.AccessNotes)
	setOptional(&v.accuracy, in.LocationAccuracyM)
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

// addressSelect returns the columns in API shape. The pin is read back from PostGIS so the stored value is what clients see.
const addressSelect = `
	SELECT id, label, line1, line2, landmark, pincode,
	       ST_Y(location::geometry), ST_X(location::geometry),
	       geocode_source, location_accuracy_m, access_notes, is_default, version
	FROM customer_addresses`

type scanner interface {
	Scan(dest ...any) error
}

func scanAddress(row scanner) (api.Address, error) {
	var (
		a       api.Address
		source  string
		acc     *int32
		version int32
	)
	err := row.Scan(&a.Id, &a.Label, &a.Line1, &a.Line2, &a.Landmark, &a.Pincode,
		&a.Location.Lat, &a.Location.Lng, &source, &acc, &a.AccessNotes, &a.IsDefault, &version)
	if err != nil {
		return api.Address{}, err
	}
	a.GeocodeSource = api.AddressGeocodeSource(source)
	if acc != nil {
		n := int(*acc)
		a.LocationAccuracyM = &n
	}
	a.Version = int(version)
	return a, nil
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]api.Address, error) {
	custID, err := customers.IDForUser(ctx, s.pool, userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx,
		addressSelect+` WHERE customer_id = $1 AND archived_at IS NULL ORDER BY is_default DESC, created_at, id`, custID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []api.Address{}
	for rows.Next() {
		a, err := scanAddress(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, in CreateInput) (api.Address, error) {
	v := values{
		label: in.Label, line1: in.Line1, pincode: in.Pincode, line2: in.Line2, landmark: in.Landmark,
		notes: in.AccessNotes, loc: in.Location, source: in.GeocodeSource, accuracy: in.LocationAccuracyM,
		isDefault: in.IsDefault,
	}
	v.normalise()
	if err := v.validate(); err != nil {
		return api.Address{}, err
	}

	addrID := uuid.Must(uuid.NewV7())
	err := db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		custID, err := customers.IDForUser(ctx, tx, userID)
		if err != nil {
			return err
		}
		var active int
		if err := tx.QueryRow(ctx,
			`SELECT count(*) FROM customer_addresses WHERE customer_id = $1 AND archived_at IS NULL`, custID).
			Scan(&active); err != nil {
			return err
		}
		if active >= maxActive {
			return problem.Validation(problem.Field("body",
				fmt.Sprintf("You can save up to %d addresses. Remove one to add another.", maxActive)))
		}
		makeDefault := v.isDefault || active == 0
		if makeDefault {
			if err := clearDefault(ctx, tx, custID, uuid.Nil); err != nil {
				return err
			}
		}
		now := time.Now()
		_, err = tx.Exec(ctx, `
			INSERT INTO customer_addresses (id, customer_id, label, line1, line2, landmark, pincode, location,
			                                geocode_source, location_accuracy_m, access_notes, is_default,
			                                created_at, updated_at, version)
			VALUES ($1, $2, $3, $4, $5, $6, $7, ST_SetSRID(ST_MakePoint($8, $9), 4326)::geography,
			        $10, $11::int, $12, $13, $14, $14, 1)`,
			addrID, custID, v.label, v.line1, v.line2, v.landmark, v.pincode, v.loc.Lng, v.loc.Lat,
			v.source, v.accuracy, v.notes, makeDefault, now)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &userID, Action: "address.created", EntityType: "customer_address", EntityID: &addrID,
			RequestID: reqid.From(ctx),
		})
	})
	if err != nil {
		return api.Address{}, err
	}
	return get(ctx, s.pool, addrID)
}

func (s *Service) Update(ctx context.Context, userID, addrID uuid.UUID, in UpdateInput) (api.Address, error) {
	err := db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		custID, err := customers.IDForUser(ctx, tx, userID)
		if err != nil {
			return err
		}
		v, version, err := loadForUpdate(ctx, tx, custID, addrID)
		if err != nil {
			return err
		}
		if in.Version != version {
			return problem.Conflict(problem.CodeVersionConflict, "This address was changed elsewhere. Reload and try again.")
		}
		wasDefault := v.isDefault
		if err := applyPatch(&v, in); err != nil {
			return err
		}
		v.normalise()
		if err := v.validate(); err != nil {
			return err
		}
		// The default changes only by promoting another address; clearing it directly would leave none.
		if wasDefault && in.IsDefault.Set && !v.isDefault {
			return problem.Validation(problem.Field("body.is_default", "Choose another address as your default instead."))
		}
		if v.isDefault && !wasDefault {
			if err := clearDefault(ctx, tx, custID, addrID); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `
			UPDATE customer_addresses
			SET label = $2, line1 = $3, line2 = $4, landmark = $5, pincode = $6,
			    location = ST_SetSRID(ST_MakePoint($7, $8), 4326)::geography,
			    geocode_source = $9, location_accuracy_m = $10::int, access_notes = $11, is_default = $12,
			    updated_at = now(), version = version + 1
			WHERE id = $1`,
			addrID, v.label, v.line1, v.line2, v.landmark, v.pincode, v.loc.Lng, v.loc.Lat,
			v.source, v.accuracy, v.notes, v.isDefault)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &userID, Action: "address.updated", EntityType: "customer_address", EntityID: &addrID,
			RequestID: reqid.From(ctx),
		})
	})
	if err != nil {
		return api.Address{}, err
	}
	return get(ctx, s.pool, addrID)
}

// Archive soft-deletes an address. If it was the default, the newest remaining active address is promoted.
func (s *Service) Archive(ctx context.Context, userID, addrID uuid.UUID) error {
	return db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		custID, err := customers.IDForUser(ctx, tx, userID)
		if err != nil {
			return err
		}
		v, _, err := loadForUpdate(ctx, tx, custID, addrID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE customer_addresses
			SET archived_at = now(), is_default = false, updated_at = now(), version = version + 1
			WHERE id = $1`, addrID); err != nil {
			return err
		}
		if v.isDefault {
			if _, err := tx.Exec(ctx, `
				UPDATE customer_addresses SET is_default = true, updated_at = now(), version = version + 1
				WHERE id = (SELECT id FROM customer_addresses
				            WHERE customer_id = $1 AND archived_at IS NULL
				            ORDER BY created_at DESC, id DESC LIMIT 1)`, custID); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &userID, Action: "address.archived", EntityType: "customer_address", EntityID: &addrID,
			RequestID: reqid.From(ctx),
		})
	})
}

func get(ctx context.Context, q db.Querier, id uuid.UUID) (api.Address, error) {
	return scanAddress(q.QueryRow(ctx, addressSelect+` WHERE id = $1`, id))
}

// clearDefault unsets the current default for a customer, except the given row, before another row is promoted.
func clearDefault(ctx context.Context, tx pgx.Tx, custID, except uuid.UUID) error {
	_, err := tx.Exec(ctx, `
		UPDATE customer_addresses SET is_default = false, updated_at = now(), version = version + 1
		WHERE customer_id = $1 AND is_default AND archived_at IS NULL AND id <> $2`, custID, except)
	return err
}

// loadForUpdate locks the caller's active address row and returns its state and version.
func loadForUpdate(ctx context.Context, tx pgx.Tx, custID, addrID uuid.UUID) (values, int, error) {
	var (
		v       values
		lat     float64
		lng     float64
		acc     *int32
		version int32
	)
	err := tx.QueryRow(ctx, `
		SELECT label, line1, line2, landmark, pincode, ST_Y(location::geometry), ST_X(location::geometry),
		       geocode_source, location_accuracy_m, access_notes, is_default, version
		FROM customer_addresses
		WHERE id = $1 AND customer_id = $2 AND archived_at IS NULL
		FOR UPDATE`, addrID, custID).
		Scan(&v.label, &v.line1, &v.line2, &v.landmark, &v.pincode, &lat, &lng,
			&v.source, &acc, &v.notes, &v.isDefault, &version)
	if errors.Is(err, pgx.ErrNoRows) {
		return values{}, 0, problem.NotFound("Address not found.")
	}
	if err != nil {
		return values{}, 0, fmt.Errorf("lock address: %w", err)
	}
	v.loc = api.GeoPoint{Lat: lat, Lng: lng}
	if acc != nil {
		n := int(*acc)
		v.accuracy = &n
	}
	return v, int(version), nil
}
