// Package dispatch implements S2-04: ops booking list, mechanic assignment (with GiST overlap protection), and mechanic accept/reject.
package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/bookings"
	"github.com/groomygaadi/api/internal/platform/problem"
)

const acceptWindow = 10 * time.Minute

type Assignment struct {
	ID           uuid.UUID  `json:"id"`
	BookingID    uuid.UUID  `json:"booking_id"`
	BookingRef   string     `json:"booking_ref"`
	MechanicID   uuid.UUID  `json:"mechanic_id"`
	Kind         string     `json:"kind"`
	Status       string     `json:"status"`
	ReservedFrom time.Time  `json:"reserved_from"`
	ReservedTo   time.Time  `json:"reserved_to"`
	RespondBy    *time.Time `json:"respond_by,omitempty"`
	AcceptedAt   *time.Time `json:"accepted_at,omitempty"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) OpsListBookings(ctx context.Context, limit int) ([]bookings.Booking, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, ref, status, stage, fulfilment_mode, slot_start, slot_end, schedule_version, price_snapshot
		FROM bookings
		ORDER BY slot_start ASC, id ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []bookings.Booking{}
	for rows.Next() {
		var b bookings.Booking
		var priceRaw []byte
		if err := rows.Scan(&b.ID, &b.Ref, &b.Status, &b.Stage, &b.FulfilmentMode, &b.SlotStart, &b.SlotEnd, &b.ScheduleVersion, &priceRaw); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(priceRaw, &b.PriceBreakdown)
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Service) AssignMechanic(ctx context.Context, bookingID, mechanicID uuid.UUID) (Assignment, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Assignment{}, err
	}
	defer tx.Rollback(ctx)

	var (
		ref, status        string
		slotStart, slotEnd time.Time
	)
	err = tx.QueryRow(ctx, `
		SELECT ref, status, slot_start, slot_end
		FROM bookings WHERE id = $1 FOR UPDATE
	`, bookingID).Scan(&ref, &status, &slotStart, &slotEnd)
	if errors.Is(err, pgx.ErrNoRows) {
		return Assignment{}, problem.NotFound("Booking not found.")
	}
	if err != nil {
		return Assignment{}, err
	}
	if status != "CONFIRMED" {
		return Assignment{}, problem.Conflict(problem.CodeVersionConflict, "Only confirmed bookings can be assigned.")
	}

	var mechExists bool
	if err := tx.QueryRow(ctx, `SELECT true FROM mechanics WHERE id = $1`, mechanicID).Scan(&mechExists); errors.Is(err, pgx.ErrNoRows) {
		return Assignment{}, problem.NotFound("Mechanic not found.")
	} else if err != nil {
		return Assignment{}, err
	}

	// Release any previous pending assignment on this booking.
	if _, err := tx.Exec(ctx, `
		UPDATE assignments
		SET status = 'RELEASED', released_reason = 'REASSIGNED', updated_at = now()
		WHERE booking_id = $1 AND status IN ('RESERVED','PENDING_ACCEPTANCE')
	`, bookingID); err != nil {
		return Assignment{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return Assignment{}, err
	}
	now := time.Now().UTC()
	respondBy := now.Add(acceptWindow)

	_, err = tx.Exec(ctx, `
		INSERT INTO assignments (id, booking_id, mechanic_id, kind, status, reserved_from, reserved_to, offered_at, respond_by)
		VALUES ($1, $2, $3, 'SERVICE', 'PENDING_ACCEPTANCE', $4, $5, $6, $7)
	`, id, bookingID, mechanicID, slotStart, slotEnd, now, respondBy)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23P01" {
			return Assignment{}, problem.Conflict(problem.CodeVersionConflict, "Mechanic already has an overlapping assignment in this window.")
		}
		return Assignment{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return Assignment{}, err
	}
	return Assignment{
		ID:           id,
		BookingID:    bookingID,
		BookingRef:   ref,
		MechanicID:   mechanicID,
		Kind:         "SERVICE",
		Status:       "PENDING_ACCEPTANCE",
		ReservedFrom: slotStart,
		ReservedTo:   slotEnd,
		RespondBy:    &respondBy,
	}, nil
}

// OfferAvailableMechanic sends a confirmed booking to the first verified mechanic
// who does not already have an overlapping assignment. Ops can still reassign.
func (s *Service) OfferAvailableMechanic(ctx context.Context, bookingID uuid.UUID) (*Assignment, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id
		FROM mechanics
		WHERE verification_status = 'VERIFIED'
		ORDER BY CASE availability
			WHEN 'AVAILABLE' THEN 0
			WHEN 'ON_JOB' THEN 1
			WHEN 'ON_BREAK' THEN 2
			ELSE 3
		END, created_at ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for _, mechID := range ids {
		a, err := s.AssignMechanic(ctx, bookingID, mechID)
		if err == nil {
			return &a, nil
		}
		var p *problem.Error
		if errors.As(err, &p) && (p.Code == problem.CodeVersionConflict || p.Code == problem.CodeNotFound) {
			continue
		}
		return nil, err
	}
	return nil, nil
}

func (s *Service) mechanicIDByUser(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	var mid uuid.UUID
	err := s.pool.QueryRow(ctx, `SELECT id FROM mechanics WHERE user_id = $1`, userID).Scan(&mid)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, problem.NotFound("Mechanic profile not found.")
	}
	return mid, err
}

func (s *Service) GetMechanicJob(ctx context.Context, userID, assignmentID uuid.UUID) (Assignment, error) {
	mid, err := s.mechanicIDByUser(ctx, userID)
	if err != nil {
		return Assignment{}, err
	}
	var a Assignment
	err = s.pool.QueryRow(ctx, `
		SELECT a.id, a.booking_id, b.ref, a.mechanic_id, a.kind, a.status, a.reserved_from, a.reserved_to, a.respond_by, a.accepted_at
		FROM assignments a
		JOIN bookings b ON b.id = a.booking_id
		WHERE a.id = $1 AND a.mechanic_id = $2
	`, assignmentID, mid).Scan(
		&a.ID, &a.BookingID, &a.BookingRef, &a.MechanicID, &a.Kind, &a.Status,
		&a.ReservedFrom, &a.ReservedTo, &a.RespondBy, &a.AcceptedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Assignment{}, problem.NotFound("Assignment not found.")
	}
	return a, err
}

func (s *Service) MechanicListJobs(ctx context.Context, userID uuid.UUID) ([]Assignment, error) {
	mid, err := s.mechanicIDByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT a.id, a.booking_id, b.ref, a.mechanic_id, a.kind, a.status, a.reserved_from, a.reserved_to, a.respond_by, a.accepted_at
		FROM assignments a
		JOIN bookings b ON b.id = a.booking_id
		WHERE a.mechanic_id = $1
		ORDER BY a.reserved_from ASC, a.id ASC
		LIMIT 50
	`, mid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Assignment{}
	for rows.Next() {
		var a Assignment
		if err := rows.Scan(&a.ID, &a.BookingID, &a.BookingRef, &a.MechanicID, &a.Kind, &a.Status, &a.ReservedFrom, &a.ReservedTo, &a.RespondBy, &a.AcceptedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Service) MechanicAcceptJob(ctx context.Context, userID, assignmentID uuid.UUID) (Assignment, error) {
	mid, err := s.mechanicIDByUser(ctx, userID)
	if err != nil {
		return Assignment{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Assignment{}, err
	}
	defer tx.Rollback(ctx)

	var a Assignment
	err = tx.QueryRow(ctx, `
		SELECT a.id, a.booking_id, b.ref, a.mechanic_id, a.kind, a.status, a.reserved_from, a.reserved_to, a.respond_by
		FROM assignments a
		JOIN bookings b ON b.id = a.booking_id
		WHERE a.id = $1 AND a.mechanic_id = $2
		FOR UPDATE OF a
	`, assignmentID, mid).Scan(&a.ID, &a.BookingID, &a.BookingRef, &a.MechanicID, &a.Kind, &a.Status, &a.ReservedFrom, &a.ReservedTo, &a.RespondBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return Assignment{}, problem.NotFound("Assignment not found.")
	}
	if err != nil {
		return Assignment{}, err
	}
	if a.Status != "PENDING_ACCEPTANCE" {
		return Assignment{}, problem.Conflict(problem.CodeVersionConflict, "Assignment is no longer pending acceptance.")
	}
	if a.RespondBy != nil && time.Now().UTC().After(*a.RespondBy) {
		return Assignment{}, problem.Conflict(problem.CodeVersionConflict, "Acceptance window has expired.")
	}

	now := time.Now().UTC()
	if _, err := tx.Exec(ctx, `
		UPDATE assignments SET status = 'ACCEPTED', accepted_at = $2, updated_at = now() WHERE id = $1
	`, assignmentID, now); err != nil {
		return Assignment{}, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE bookings SET stage = 'MECHANIC_ASSIGNED', updated_at = now() WHERE id = $1 AND stage = 'BOOKING_CONFIRMED'
	`, a.BookingID); err != nil {
		return Assignment{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return Assignment{}, err
	}
	a.Status = "ACCEPTED"
	a.AcceptedAt = &now
	return a, nil
}

func (s *Service) MechanicRejectJob(ctx context.Context, userID, assignmentID uuid.UUID, reason string) (Assignment, error) {
	mid, err := s.mechanicIDByUser(ctx, userID)
	if err != nil {
		return Assignment{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Assignment{}, err
	}
	defer tx.Rollback(ctx)

	var a Assignment
	err = tx.QueryRow(ctx, `
		SELECT a.id, a.booking_id, b.ref, a.mechanic_id, a.kind, a.status, a.reserved_from, a.reserved_to, a.respond_by
		FROM assignments a
		JOIN bookings b ON b.id = a.booking_id
		WHERE a.id = $1 AND a.mechanic_id = $2
		FOR UPDATE OF a
	`, assignmentID, mid).Scan(&a.ID, &a.BookingID, &a.BookingRef, &a.MechanicID, &a.Kind, &a.Status, &a.ReservedFrom, &a.ReservedTo, &a.RespondBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return Assignment{}, problem.NotFound("Assignment not found.")
	}
	if err != nil {
		return Assignment{}, err
	}
	if a.Status != "PENDING_ACCEPTANCE" {
		return Assignment{}, problem.Conflict(problem.CodeVersionConflict, "Assignment is no longer pending acceptance.")
	}

	if _, err := tx.Exec(ctx, `
		UPDATE assignments SET status = 'REJECTED', released_reason = $2, updated_at = now() WHERE id = $1
	`, assignmentID, strings.TrimSpace(reason)); err != nil {
		return Assignment{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Assignment{}, err
	}
	a.Status = "REJECTED"
	return a, nil
}
