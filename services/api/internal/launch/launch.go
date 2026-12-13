// Package launch captures pre-launch booking requests and issues one ₹200 coupon per phone and email.
package launch

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/notifications"
	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/slots"
)

const CouponAmountPaise int64 = 20000

// SouthZoneID is the South Bangalore launch zone used by the public booking form.
var SouthZoneID = uuid.MustParse("01960000-0000-7000-8000-000000000501")

var istLoc = time.FixedZone("IST", 5*3600+30*60)

var (
	phoneRe      = regexp.MustCompile(`^\+91[6-9][0-9]{9}$`)
	emailRe      = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	pincodeRe    = regexp.MustCompile(`^[0-9]{6}$`)
	codeAlphabet = []byte("ABCDEFGHJKLMNPQRSTUVWXYZ23456789")
)

type Service struct {
	pool   *pgxpool.Pool
	notify *notifications.Service
	slots  *slots.Service
}

func NewService(pool *pgxpool.Pool, notify *notifications.Service) *Service {
	return &Service{pool: pool, notify: notify, slots: slots.NewService(pool)}
}

type SubmitInput struct {
	FullName           string
	Email              string
	PhoneE164          string
	Pincode            *string
	ServiceID          *uuid.UUID
	ZoneID             uuid.UUID
	SlotStart          time.Time
	SlotEnd            time.Time
	ConsentGranted     bool
	ConsentTextVersion string
}

type SubmitResult struct {
	RequestID   uuid.UUID `json:"id"`
	CouponCode  string    `json:"coupon_code"`
	AmountPaise int64     `json:"amount_paise"`
	EmailSent   bool      `json:"email_sent"`
	ExpiresAt   time.Time `json:"expires_at"`
	LaunchDate  string    `json:"launch_date"`
	SlotStart   time.Time `json:"slot_start"`
	SlotEnd     time.Time `json:"slot_end"`
}

func (s *Service) Submit(ctx context.Context, in SubmitInput) (SubmitResult, error) {
	name := strings.TrimSpace(in.FullName)
	if name == "" || len(name) > 120 {
		return SubmitResult{}, problem.Validation(problem.Field("full_name", "Enter your name."))
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if !emailRe.MatchString(email) || len(email) > 254 {
		return SubmitResult{}, problem.Validation(problem.Field("email", "Enter a valid email address."))
	}
	phone := strings.TrimSpace(in.PhoneE164)
	if !phoneRe.MatchString(phone) {
		return SubmitResult{}, problem.Validation(problem.Field("phone_e164", "Use an Indian mobile number, for example +919876543210."))
	}
	if !in.ConsentGranted {
		return SubmitResult{}, problem.Validation(problem.Field("consent_granted", "Explicit consent is required."))
	}
	ver := strings.TrimSpace(in.ConsentTextVersion)
	if ver == "" {
		ver = "v1"
	}
	var pin *string
	if in.Pincode != nil && strings.TrimSpace(*in.Pincode) != "" {
		p := strings.TrimSpace(*in.Pincode)
		if !pincodeRe.MatchString(p) {
			return SubmitResult{}, problem.Validation(problem.Field("pincode", "Pincode must be 6 digits."))
		}
		pin = &p
	}
	serviceName := "not chosen"
	if in.ServiceID != nil {
		var active bool
		err := s.pool.QueryRow(ctx, `SELECT is_active, name FROM services WHERE id = $1`, *in.ServiceID).Scan(&active, &serviceName)
		if errors.Is(err, pgx.ErrNoRows) || !active {
			return SubmitResult{}, problem.Validation(problem.Field("service_id", "Choose a listed service."))
		}
		if err != nil {
			return SubmitResult{}, err
		}
	}
	zoneID := in.ZoneID
	if zoneID == uuid.Nil {
		zoneID = SouthZoneID
	}
	if in.SlotStart.IsZero() || in.SlotEnd.IsZero() {
		return SubmitResult{}, problem.Validation(problem.Field("slot_start", "Choose a date and arrival window."))
	}
	if err := s.slots.ValidateWindow(ctx, zoneID, in.SlotStart, in.SlotEnd); err != nil {
		return SubmitResult{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return SubmitResult{}, err
	}
	defer tx.Rollback(ctx)

	coupon, err := s.existingCoupon(ctx, tx, phone, email)
	if err != nil {
		return SubmitResult{}, err
	}
	if coupon == nil {
		created, err := s.insertCoupon(ctx, tx, phone, email)
		if err != nil {
			return SubmitResult{}, err
		}
		coupon = created
	}

	requestID, bookedStart, bookedEnd, err := s.upsertRequest(ctx, tx, name, email, phone, pin, in.ServiceID, coupon.ID, ver, zoneID, in.SlotStart, in.SlotEnd)
	if err != nil {
		return SubmitResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return SubmitResult{}, err
	}

	emailSent := false
	if s.notify != nil {
		pinText := ""
		if pin != nil {
			pinText = *pin
		}
		window := formatWindow(bookedStart, bookedEnd)
		formBody := fmt.Sprintf(
			"Launch booking form\nName: %s\nEmail: %s\nMobile: %s\nPincode: %s\nService: %s\nWindow: %s\nLaunch date: 5 January 2027\nCoupon: %s\nAmount: ₹200\n",
			name, email, phone, pinText, serviceName, window, coupon.Code,
		)
		confirmBody := fmt.Sprintf(
			"Your GroomyGaadi doorstep visit is booked.\nName: %s\nService: %s\nWindow: %s\nCoupon: %s for ₹200 off at confirmation.\nKeep this email for your records.\n",
			name, serviceName, window, coupon.Code,
		)
		inbox := s.notify.FormInbox()
		if inbox == "" {
			inbox = "hs125689@gmail.com"
		}
		_, inboxErr := s.notify.SendEmail(ctx, inbox, "LAUNCH_FORM", "Launch form · "+name+" · "+window, formBody)
		_, customerErr := s.notify.SendEmail(ctx, email, "LAUNCH_CONFIRMATION", "Booking confirmed · "+window, confirmBody)
		emailSent = inboxErr == nil && customerErr == nil
	}

	return SubmitResult{
		RequestID:   requestID,
		CouponCode:  coupon.Code,
		AmountPaise: coupon.AmountPaise,
		EmailSent:   emailSent,
		ExpiresAt:   coupon.ExpiresAt,
		LaunchDate:  "2027-01-05",
		SlotStart:   bookedStart,
		SlotEnd:     bookedEnd,
	}, nil
}

type couponRow struct {
	ID          uuid.UUID
	Code        string
	AmountPaise int64
	ExpiresAt   time.Time
}

func (s *Service) existingCoupon(ctx context.Context, tx pgx.Tx, phone, email string) (*couponRow, error) {
	var byPhone couponRow
	err := tx.QueryRow(ctx, `
		SELECT id, code, amount_paise, expires_at FROM coupons
		WHERE source = 'LAUNCH_FORM' AND phone_e164 = $1
	`, phone).Scan(&byPhone.ID, &byPhone.Code, &byPhone.AmountPaise, &byPhone.ExpiresAt)
	if err == nil {
		return &byPhone, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	var byEmail couponRow
	err = tx.QueryRow(ctx, `
		SELECT id, code, amount_paise, expires_at FROM coupons
		WHERE source = 'LAUNCH_FORM' AND email = $1
	`, email).Scan(&byEmail.ID, &byEmail.Code, &byEmail.AmountPaise, &byEmail.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, problem.Conflict(problem.CodeAlreadyExists, "This email already has a launch coupon on another mobile number.")
}

func (s *Service) insertCoupon(ctx context.Context, tx pgx.Tx, phone, email string) (*couponRow, error) {
	expires := time.Date(2027, 4, 5, 23, 59, 59, 0, time.FixedZone("IST", 5*3600+30*60)).UTC()
	for i := 0; i < 8; i++ {
		code, err := newCode()
		if err != nil {
			return nil, err
		}
		id, err := uuid.NewV7()
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO coupons (id, code, amount_paise, phone_e164, email, source, status, expires_at)
			VALUES ($1, $2, $3, $4, $5, 'LAUNCH_FORM', 'ISSUED', $6)
		`, id, code, CouponAmountPaise, phone, email, expires)
		if err == nil {
			return &couponRow{ID: id, Code: code, AmountPaise: CouponAmountPaise, ExpiresAt: expires}, nil
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if strings.Contains(pgErr.ConstraintName, "code") {
				continue
			}
			existing, lookupErr := s.existingCoupon(ctx, tx, phone, email)
			if lookupErr != nil {
				return nil, lookupErr
			}
			if existing != nil {
				return existing, nil
			}
			return nil, problem.Conflict(problem.CodeAlreadyExists, "A launch coupon already exists for this mobile number or email.")
		}
		return nil, err
	}
	return nil, problem.Internal()
}

func (s *Service) upsertRequest(ctx context.Context, tx pgx.Tx, name, email, phone string, pin *string, serviceID *uuid.UUID, couponID uuid.UUID, ver string, zoneID uuid.UUID, slotStart, slotEnd time.Time) (uuid.UUID, time.Time, time.Time, error) {
	var existing uuid.UUID
	var existingStart, existingEnd *time.Time
	err := tx.QueryRow(ctx, `SELECT id, slot_start, slot_end FROM launch_booking_requests WHERE phone_e164 = $1`, phone).Scan(&existing, &existingStart, &existingEnd)
	if err == nil {
		if existingStart != nil && existingEnd != nil {
			return existing, *existingStart, *existingEnd, nil
		}
		if err := s.reserveSlot(ctx, tx, zoneID, slotStart); err != nil {
			return uuid.Nil, time.Time{}, time.Time{}, err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE launch_booking_requests
			SET zone_id = $2, slot_start = $3, slot_end = $4
			WHERE id = $1
		`, existing, zoneID, slotStart, slotEnd); err != nil {
			return uuid.Nil, time.Time{}, time.Time{}, err
		}
		return existing, slotStart, slotEnd, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, time.Time{}, time.Time{}, err
	}
	if err := s.reserveSlot(ctx, tx, zoneID, slotStart); err != nil {
		return uuid.Nil, time.Time{}, time.Time{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, time.Time{}, time.Time{}, err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO launch_booking_requests (id, full_name, email, phone_e164, pincode, service_id, coupon_id, consent_granted, consent_text_version, zone_id, slot_start, slot_end)
		VALUES ($1, $2, $3, $4, $5, $6, $7, true, $8, $9, $10, $11)
	`, id, name, email, phone, pin, serviceID, couponID, ver, zoneID, slotStart, slotEnd)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if strings.Contains(pgErr.ConstraintName, "slot") {
				return uuid.Nil, time.Time{}, time.Time{}, problem.Conflict(problem.CodeVersionConflict, "Selected slot is full.")
			}
			return uuid.Nil, time.Time{}, time.Time{}, err
		}
		return uuid.Nil, time.Time{}, time.Time{}, err
	}
	return id, slotStart, slotEnd, nil
}

func (s *Service) reserveSlot(ctx context.Context, tx pgx.Tx, zoneID uuid.UUID, slotStart time.Time) error {
	slotIST := slotStart.In(istLoc)
	localDate := slotIST.Format("2006-01-02")
	localTime := slotIST.Format("15:04:05")
	weekday := int(slotIST.Weekday())

	var ruleCap int
	err := tx.QueryRow(ctx, `
		SELECT capacity FROM zone_slot_rules
		WHERE zone_id = $1 AND weekday = $2 AND is_active = true
	`, zoneID, weekday).Scan(&ruleCap)
	if errors.Is(err, pgx.ErrNoRows) {
		return problem.Conflict(problem.CodeVersionConflict, "No active slot rule for the selected day.")
	}
	if err != nil {
		return err
	}

	capID, err := uuid.NewV7()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO slot_capacity (id, zone_id, local_date, slot_start_local, capacity, reserved)
		VALUES ($1, $2, $3::date, $4::time, $5, 0)
		ON CONFLICT (zone_id, local_date, slot_start_local) DO NOTHING
	`, capID, zoneID, localDate, localTime, ruleCap); err != nil {
		return err
	}

	var lockedCapID uuid.UUID
	var capVal, resVal int
	if err := tx.QueryRow(ctx, `
		SELECT id, capacity, reserved
		FROM slot_capacity
		WHERE zone_id = $1 AND local_date = $2::date AND slot_start_local = $3::time
		FOR UPDATE
	`, zoneID, localDate, localTime).Scan(&lockedCapID, &capVal, &resVal); err != nil {
		return err
	}
	if resVal >= capVal {
		return problem.Conflict(problem.CodeVersionConflict, "Selected slot is full.")
	}
	_, err = tx.Exec(ctx, `UPDATE slot_capacity SET reserved = reserved + 1, updated_at = now() WHERE id = $1`, lockedCapID)
	return err
}

func formatWindow(start, end time.Time) string {
	s := start.In(istLoc)
	e := end.In(istLoc)
	return s.Format("Mon 2 Jan 2006, 3:04 PM") + " – " + e.Format("3:04 PM") + " IST"
}

func newCode() (string, error) {
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, 6)
	for i := range out {
		out[i] = codeAlphabet[int(buf[i])%len(codeAlphabet)]
	}
	return "GG200-" + string(out), nil
}
