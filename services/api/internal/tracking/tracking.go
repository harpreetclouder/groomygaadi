// Package tracking implements mechanic check-in, live GPS ping storage (PostGIS), and customer live tracking.
package tracking

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/platform/problem"
)

type Point struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type LocationPing struct {
	Lat        float64    `json:"lat"`
	Lng        float64    `json:"lng"`
	AccuracyM  *float64   `json:"accuracy_m,omitempty"`
	HeadingDeg *float64   `json:"heading_deg,omitempty"`
	SpeedMps   *float64   `json:"speed_mps,omitempty"`
	RecordedAt *time.Time `json:"recorded_at,omitempty"`
}

type PingResult struct {
	AssignmentID uuid.UUID `json:"assignment_id"`
	BookingID    uuid.UUID `json:"booking_id"`
	Stage        string    `json:"stage"`
	Lat          float64   `json:"lat"`
	Lng          float64   `json:"lng"`
	DistanceM    int       `json:"distance_m"`
	ETAMinutes   int       `json:"eta_minutes"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CheckInResult struct {
	AssignmentID   uuid.UUID `json:"assignment_id"`
	BookingID      uuid.UUID `json:"booking_id"`
	BookingRef     string    `json:"booking_ref"`
	CustomerUserID uuid.UUID `json:"-"`
	Stage          string    `json:"stage"`
	LocationShared bool      `json:"location_shared"`
	DistanceM      *int      `json:"distance_m,omitempty"`
	ETAMinutes     *int      `json:"eta_minutes,omitempty"`
}

type CustomerTrackingView struct {
	BookingID        uuid.UUID      `json:"booking_id"`
	BookingRef       string         `json:"booking_ref"`
	Stage            string         `json:"stage"`
	TrackingActive   bool           `json:"tracking_active"`
	MechanicName     *string        `json:"mechanic_name,omitempty"`
	Destination      Point          `json:"destination"`
	MechanicLocation *LiveCoordView `json:"mechanic_location"`
	DistanceM        *int           `json:"distance_m,omitempty"`
	ETAMinutes       *int           `json:"eta_minutes,omitempty"`
}

type LiveCoordView struct {
	Lat        float64   `json:"lat"`
	Lng        float64   `json:"lng"`
	AccuracyM  *float64  `json:"accuracy_m,omitempty"`
	HeadingDeg *float64  `json:"heading_deg,omitempty"`
	SpeedMps   *float64  `json:"speed_mps,omitempty"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func validateCoords(lat, lng float64) error {
	if math.IsNaN(lat) || lat < -90 || lat > 90 {
		return problem.Validation(problem.Field("lat", "Latitude must be between -90 and 90."))
	}
	if math.IsNaN(lng) || lng < -180 || lng > 180 {
		return problem.Validation(problem.Field("lng", "Longitude must be between -180 and 180."))
	}
	return nil
}

// estimateETA assumes ~22 km/h (~367 m/min) average urban Bangalore traffic, min 1 min when > 50m away.
func estimateETA(distanceM float64) int {
	if distanceM <= 50 {
		return 1
	}
	mins := int(math.Ceil(distanceM / 367.0))
	if mins < 1 {
		return 1
	}
	return mins
}

// CheckIn marks an ACCEPTED assignment as MECHANIC_ON_THE_WAY, sets mechanic availability to ON_JOB,
// and optionally stores the initial GPS location.
func (s *Service) CheckIn(ctx context.Context, mechanicUserID, assignmentID uuid.UUID, initialPing *LocationPing) (CheckInResult, error) {
	if initialPing != nil {
		if err := validateCoords(initialPing.Lat, initialPing.Lng); err != nil {
			return CheckInResult{}, err
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return CheckInResult{}, err
	}
	defer tx.Rollback(ctx)

	var (
		mechID         uuid.UUID
		bookingID      uuid.UUID
		bookingRef     string
		stage          string
		assignStatus   string
		customerUserID uuid.UUID
	)
	err = tx.QueryRow(ctx, `
		SELECT a.mechanic_id, b.id, b.ref, b.stage, a.status, c.user_id
		FROM assignments a
		JOIN mechanics m ON m.id = a.mechanic_id
		JOIN bookings b ON b.id = a.booking_id
		JOIN customers c ON c.id = b.customer_id
		WHERE a.id = $1 AND m.user_id = $2
		FOR UPDATE OF a, b
	`, assignmentID, mechanicUserID).Scan(&mechID, &bookingID, &bookingRef, &stage, &assignStatus, &customerUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return CheckInResult{}, problem.NotFound("Assignment not found.")
	}
	if err != nil {
		return CheckInResult{}, err
	}
	if assignStatus != "ACCEPTED" {
		return CheckInResult{}, problem.Conflict("conflict", "Accept the job before checking in.")
	}

	if stage == "MECHANIC_ASSIGNED" || stage == "BOOKING_CONFIRMED" {
		if _, err := tx.Exec(ctx, `
			UPDATE bookings SET stage = 'MECHANIC_ON_THE_WAY', updated_at = now(), version = version + 1 WHERE id = $1
		`, bookingID); err != nil {
			return CheckInResult{}, err
		}
		if evID, err := uuid.NewV7(); err == nil {
			_, _ = tx.Exec(ctx, `
				INSERT INTO booking_stage_history (id, booking_id, from_stage, to_stage, actor_id, actor_role, note)
				VALUES ($1, $2, $3, 'MECHANIC_ON_THE_WAY', $4, 'MECHANIC', 'Mechanic checked in and started live location sharing')
			`, evID, bookingID, stage, mechanicUserID)
		}
		stage = "MECHANIC_ON_THE_WAY"
	}

	if _, err := tx.Exec(ctx, `
		UPDATE mechanics SET availability = 'ON_JOB', last_seen_at = now(), updated_at = now() WHERE id = $1
	`, mechID); err != nil {
		return CheckInResult{}, err
	}

	res := CheckInResult{
		AssignmentID:   assignmentID,
		BookingID:      bookingID,
		BookingRef:     bookingRef,
		CustomerUserID: customerUserID,
		Stage:          stage,
	}

	if initialPing != nil {
		recAt := time.Now().UTC()
		if initialPing.RecordedAt != nil {
			recAt = initialPing.RecordedAt.UTC()
		}
		if err := upsertLocationTx(ctx, tx, assignmentID, mechID, *initialPing, recAt); err != nil {
			return CheckInResult{}, err
		}
		var dist float64
		if err := tx.QueryRow(ctx, `
			SELECT ST_Distance(ml.location, b.service_location)
			FROM mechanic_locations ml
			JOIN bookings b ON b.id = $2
			WHERE ml.assignment_id = $1
		`, assignmentID, bookingID).Scan(&dist); err == nil {
			dInt := int(math.Round(dist))
			eta := estimateETA(dist)
			res.DistanceM = &dInt
			res.ETAMinutes = &eta
		}
		res.LocationShared = true
	}

	if err := tx.Commit(ctx); err != nil {
		return CheckInResult{}, err
	}
	return res, nil
}

// UpdateLocation records a live GPS ping for an active mechanic assignment and returns distance + ETA.
func (s *Service) UpdateLocation(ctx context.Context, mechanicUserID, assignmentID uuid.UUID, ping LocationPing) (PingResult, error) {
	if err := validateCoords(ping.Lat, ping.Lng); err != nil {
		return PingResult{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return PingResult{}, err
	}
	defer tx.Rollback(ctx)

	var (
		mechID       uuid.UUID
		bookingID    uuid.UUID
		stage        string
		assignStatus string
	)
	err = tx.QueryRow(ctx, `
		SELECT a.mechanic_id, b.id, b.stage, a.status
		FROM assignments a
		JOIN mechanics m ON m.id = a.mechanic_id
		JOIN bookings b ON b.id = a.booking_id
		WHERE a.id = $1 AND m.user_id = $2
	`, assignmentID, mechanicUserID).Scan(&mechID, &bookingID, &stage, &assignStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return PingResult{}, problem.NotFound("Assignment not found.")
	}
	if err != nil {
		return PingResult{}, err
	}
	if assignStatus != "ACCEPTED" {
		return PingResult{}, problem.Conflict("conflict", "Live location can only be shared for accepted jobs.")
	}

	recAt := time.Now().UTC()
	if ping.RecordedAt != nil {
		recAt = ping.RecordedAt.UTC()
	}
	if err := upsertLocationTx(ctx, tx, assignmentID, mechID, ping, recAt); err != nil {
		return PingResult{}, err
	}

	_, _ = tx.Exec(ctx, `UPDATE mechanics SET last_seen_at = now() WHERE id = $1`, mechID)

	var (
		dist      float64
		updatedAt time.Time
	)
	if err := tx.QueryRow(ctx, `
		SELECT ST_Distance(ml.location, b.service_location), ml.updated_at
		FROM mechanic_locations ml
		JOIN bookings b ON b.id = $2
		WHERE ml.assignment_id = $1
	`, assignmentID, bookingID).Scan(&dist, &updatedAt); err != nil {
		return PingResult{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return PingResult{}, err
	}

	return PingResult{
		AssignmentID: assignmentID,
		BookingID:    bookingID,
		Stage:        stage,
		Lat:          ping.Lat,
		Lng:          ping.Lng,
		DistanceM:    int(math.Round(dist)),
		ETAMinutes:   estimateETA(dist),
		UpdatedAt:    updatedAt,
	}, nil
}

func upsertLocationTx(ctx context.Context, tx pgx.Tx, assignmentID, mechID uuid.UUID, ping LocationPing, recAt time.Time) error {
	if _, err := tx.Exec(ctx, `
		INSERT INTO mechanic_locations (assignment_id, mechanic_id, location, accuracy_m, heading_deg, speed_mps, recorded_at, updated_at)
		VALUES ($1, $2, ST_SetSRID(ST_MakePoint($3, $4), 4326)::geography, $5, $6, $7, $8, now())
		ON CONFLICT (assignment_id) DO UPDATE
		SET location = EXCLUDED.location,
		    accuracy_m = EXCLUDED.accuracy_m,
		    heading_deg = EXCLUDED.heading_deg,
		    speed_mps = EXCLUDED.speed_mps,
		    recorded_at = EXCLUDED.recorded_at,
		    updated_at = now()
	`, assignmentID, mechID, ping.Lng, ping.Lat, ping.AccuracyM, ping.HeadingDeg, ping.SpeedMps, recAt); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO location_trail (assignment_id, mechanic_id, location, recorded_at)
		VALUES ($1, $2, ST_SetSRID(ST_MakePoint($3, $4), 4326)::geography, $5)
	`, assignmentID, mechID, ping.Lng, ping.Lat, recAt)
	return err
}

// GetCustomerTracking returns live mechanic location for a customer's booking (IDOR-safe 404).
// Privacy guard: mechanic coordinates are only disclosed while stage is MECHANIC_ON_THE_WAY or MECHANIC_ARRIVED.
func (s *Service) GetCustomerTracking(ctx context.Context, customerUserID, bookingID uuid.UUID) (CustomerTrackingView, error) {
	var (
		view    CustomerTrackingView
		destLat float64
		destLng float64
	)
	err := s.pool.QueryRow(ctx, `
		SELECT b.id, b.ref, b.stage,
		       ST_Y(b.service_location::geometry), ST_X(b.service_location::geometry)
		FROM bookings b
		JOIN customers c ON c.id = b.customer_id
		WHERE b.id = $1 AND c.user_id = $2
	`, bookingID, customerUserID).Scan(&view.BookingID, &view.BookingRef, &view.Stage, &destLat, &destLng)
	if errors.Is(err, pgx.ErrNoRows) {
		return CustomerTrackingView{}, problem.NotFound("Booking not found.")
	}
	if err != nil {
		return CustomerTrackingView{}, err
	}
	view.Destination = Point{Lat: destLat, Lng: destLng}

	// Fetch assigned mechanic name if an active/accepted assignment exists.
	var mechName string
	var assignmentID uuid.UUID
	err = s.pool.QueryRow(ctx, `
		SELECT a.id, u.full_name
		FROM assignments a
		JOIN mechanics m ON m.id = a.mechanic_id
		JOIN users u ON u.id = m.user_id
		WHERE a.booking_id = $1 AND a.status = 'ACCEPTED'
		ORDER BY a.created_at DESC
		LIMIT 1
	`, bookingID).Scan(&assignmentID, &mechName)
	if err == nil {
		view.MechanicName = &mechName
	}

	// Privacy guard: only expose live GPS when mechanic is actively en route or arrived.
	if view.Stage != "MECHANIC_ON_THE_WAY" && view.Stage != "MECHANIC_ARRIVED" {
		view.TrackingActive = false
		return view, nil
	}
	view.TrackingActive = true

	if assignmentID == uuid.Nil {
		return view, nil
	}

	var (
		coord LiveCoordView
		dist  float64
	)
	err = s.pool.QueryRow(ctx, `
		SELECT ST_Y(ml.location::geometry), ST_X(ml.location::geometry),
		       ml.accuracy_m, ml.heading_deg, ml.speed_mps, ml.updated_at,
		       ST_Distance(ml.location, b.service_location)
		FROM mechanic_locations ml
		JOIN bookings b ON b.id = $2
		WHERE ml.assignment_id = $1
	`, assignmentID, bookingID).Scan(
		&coord.Lat, &coord.Lng, &coord.AccuracyM, &coord.HeadingDeg, &coord.SpeedMps, &coord.UpdatedAt, &dist,
	)
	if err == nil {
		view.MechanicLocation = &coord
		dInt := int(math.Round(dist))
		eta := estimateETA(dist)
		view.DistanceM = &dInt
		view.ETAMinutes = &eta
	}
	return view, nil
}

type CompleteResult struct {
	AssignmentID   uuid.UUID `json:"assignment_id"`
	BookingID      uuid.UUID `json:"booking_id"`
	BookingRef     string    `json:"booking_ref"`
	CustomerUserID uuid.UUID `json:"-"`
	Stage          string    `json:"stage"`
	Status         string    `json:"status"`
}

// Complete marks an accepted visit as SERVICE_COMPLETED. Payment, when live, moves the booking onward.
func (s *Service) Complete(ctx context.Context, mechanicUserID, assignmentID uuid.UUID) (CompleteResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return CompleteResult{}, err
	}
	defer tx.Rollback(ctx)

	var (
		mechID         uuid.UUID
		bookingID      uuid.UUID
		bookingRef     string
		stage          string
		bookingStatus  string
		assignStatus   string
		customerUserID uuid.UUID
	)
	err = tx.QueryRow(ctx, `
		SELECT a.mechanic_id, b.id, b.ref, b.stage, b.status, a.status, c.user_id
		FROM assignments a
		JOIN mechanics m ON m.id = a.mechanic_id
		JOIN bookings b ON b.id = a.booking_id
		JOIN customers c ON c.id = b.customer_id
		WHERE a.id = $1 AND m.user_id = $2
		FOR UPDATE OF a, b
	`, assignmentID, mechanicUserID).Scan(&mechID, &bookingID, &bookingRef, &stage, &bookingStatus, &assignStatus, &customerUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return CompleteResult{}, problem.NotFound("Assignment not found.")
	}
	if err != nil {
		return CompleteResult{}, err
	}
	if assignStatus != "ACCEPTED" {
		return CompleteResult{}, problem.Conflict(problem.CodeVersionConflict, "Accept the job before completing the visit.")
	}
	if bookingStatus == "CANCELLED" {
		return CompleteResult{}, problem.Conflict(problem.CodeVersionConflict, "This booking was cancelled.")
	}
	if stage == "SERVICE_COMPLETED" || stage == "PAYMENT_PENDING" || stage == "PAYMENT_COMPLETED" || stage == "VEHICLE_DELIVERED" {
		return CompleteResult{
			AssignmentID: assignmentID, BookingID: bookingID, BookingRef: bookingRef,
			CustomerUserID: customerUserID, Stage: stage, Status: assignStatus,
		}, tx.Commit(ctx)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE bookings SET stage = 'SERVICE_COMPLETED', updated_at = now(), version = version + 1 WHERE id = $1
	`, bookingID); err != nil {
		return CompleteResult{}, err
	}
	if evID, err := uuid.NewV7(); err == nil {
		_, _ = tx.Exec(ctx, `
			INSERT INTO booking_stage_history (id, booking_id, from_stage, to_stage, actor_id, actor_role, note)
			VALUES ($1, $2, $3, 'SERVICE_COMPLETED', $4, 'MECHANIC', 'Mechanic marked the doorstep visit complete')
		`, evID, bookingID, stage, mechanicUserID)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE assignments SET status = 'COMPLETED', completed_at = now(), location_sharing = false, updated_at = now(), version = version + 1
		WHERE id = $1
	`, assignmentID); err != nil {
		return CompleteResult{}, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE mechanics SET availability = 'AVAILABLE', last_seen_at = now(), updated_at = now() WHERE id = $1
	`, mechID); err != nil {
		return CompleteResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return CompleteResult{}, err
	}
	return CompleteResult{
		AssignmentID: assignmentID, BookingID: bookingID, BookingRef: bookingRef,
		CustomerUserID: customerUserID, Stage: "SERVICE_COMPLETED", Status: "COMPLETED",
	}, nil
}
