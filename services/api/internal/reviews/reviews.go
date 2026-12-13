// Package reviews publishes unedited feedback from completed, paid bookings and accepts new reviews.
package reviews

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/platform/problem"
)

var paidStages = []string{"PAYMENT_COMPLETED", "VEHICLE_DELIVERED"}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

type PublicReview struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"display_name"`
	Area        string    `json:"area"`
	Service     string    `json:"service"`
	Rating      int       `json:"rating"`
	Comment     *string   `json:"comment,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	Verified    bool      `json:"verified_booking"`
}

type ReviewableBooking struct {
	ID        uuid.UUID `json:"id"`
	Ref       string    `json:"ref"`
	Stage     string    `json:"stage"`
	SlotStart time.Time `json:"slot_start"`
}

type SubmitInput struct {
	Rating  int
	Comment *string
}

func (s *Service) ListPublic(ctx context.Context, limit int) ([]PublicReview, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT f.id, u.full_name, b.address_snapshot->>'pincode',
		       COALESCE((SELECT bi.name_snapshot FROM booking_items bi WHERE bi.booking_id = b.id ORDER BY bi.id LIMIT 1), 'Doorstep service'),
		       f.rating, f.comment, f.created_at
		FROM booking_feedback f
		JOIN bookings b ON b.id = f.booking_id
		JOIN customers c ON c.id = f.customer_id
		JOIN users u ON u.id = c.user_id
		WHERE b.status <> 'CANCELLED'
		  AND b.stage = ANY($1)
		ORDER BY f.created_at DESC, f.id DESC
		LIMIT $2
	`, paidStages, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []PublicReview{}
	for rows.Next() {
		var (
			item PublicReview
			name *string
			pin  *string
		)
		if err := rows.Scan(&item.ID, &name, &pin, &item.Service, &item.Rating, &item.Comment, &item.CreatedAt); err != nil {
			return nil, err
		}
		item.DisplayName = displayName(name)
		if pin != nil && *pin != "" {
			item.Area = *pin
		} else {
			item.Area = "South Bangalore"
		}
		item.Verified = true
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Service) ListReviewable(ctx context.Context, userID uuid.UUID) ([]ReviewableBooking, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT b.id, b.ref, b.stage, b.slot_start
		FROM bookings b
		JOIN customers c ON c.id = b.customer_id
		LEFT JOIN booking_feedback f ON f.booking_id = b.id
		WHERE c.user_id = $1
		  AND b.status <> 'CANCELLED'
		  AND b.stage = ANY($2)
		  AND f.id IS NULL
		ORDER BY b.slot_start DESC
	`, userID, paidStages)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReviewableBooking{}
	for rows.Next() {
		var item ReviewableBooking
		if err := rows.Scan(&item.ID, &item.Ref, &item.Stage, &item.SlotStart); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Service) Submit(ctx context.Context, userID, bookingID uuid.UUID, in SubmitInput) (PublicReview, error) {
	if in.Rating < 1 || in.Rating > 5 {
		return PublicReview{}, problem.Validation(problem.Field("rating", "Choose a rating from 1 to 5."))
	}
	var comment *string
	if in.Comment != nil {
		c := strings.TrimSpace(*in.Comment)
		if c != "" {
			if utf8.RuneCountInString(c) > 1000 {
				return PublicReview{}, problem.Validation(problem.Field("comment", "Keep the review within 1000 characters."))
			}
			comment = &c
		}
	}

	var customerID uuid.UUID
	var stage, status string
	err := s.pool.QueryRow(ctx, `
		SELECT b.customer_id, b.stage, b.status
		FROM bookings b
		JOIN customers c ON c.id = b.customer_id
		WHERE b.id = $1 AND c.user_id = $2
	`, bookingID, userID).Scan(&customerID, &stage, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return PublicReview{}, problem.NotFound("Booking not found.")
	}
	if err != nil {
		return PublicReview{}, err
	}
	if status == "CANCELLED" || !isPaidStage(stage) {
		return PublicReview{}, problem.Conflict(problem.CodeVersionConflict, "Reviews open after a completed, paid visit.")
	}

	id, err := uuid.NewV7()
	if err != nil {
		return PublicReview{}, err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO booking_feedback (id, booking_id, customer_id, rating, comment)
		VALUES ($1, $2, $3, $4, $5)
	`, id, bookingID, customerID, in.Rating, comment)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return PublicReview{}, problem.Conflict(problem.CodeAlreadyExists, "This booking already has a review.")
		}
		return PublicReview{}, err
	}

	var name *string
	var pin *string
	_ = s.pool.QueryRow(ctx, `
		SELECT u.full_name, b.address_snapshot->>'pincode'
		FROM bookings b
		JOIN customers c ON c.id = b.customer_id
		JOIN users u ON u.id = c.user_id
		WHERE b.id = $1
	`, bookingID).Scan(&name, &pin)

	item := PublicReview{
		ID: id, DisplayName: displayName(name), Service: "Doorstep service",
		Rating: in.Rating, Comment: comment, CreatedAt: time.Now().UTC(), Verified: true,
	}
	if pin != nil && *pin != "" {
		item.Area = *pin
	} else {
		item.Area = "South Bangalore"
	}
	return item, nil
}

func isPaidStage(stage string) bool {
	for _, s := range paidStages {
		if s == stage {
			return true
		}
	}
	return false
}

func displayName(full *string) string {
	if full == nil {
		return "Customer"
	}
	parts := strings.Fields(strings.TrimSpace(*full))
	if len(parts) == 0 {
		return "Customer"
	}
	if len(parts) == 1 {
		return parts[0]
	}
	last := []rune(parts[len(parts)-1])
	return parts[0] + " " + string(last[0]) + "."
}
