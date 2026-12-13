// Package bookings implements S2-03: slot holds (with FOR UPDATE capacity locks), confirm, list/get, and cancel.
package bookings

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/slots"
)

const holdTTL = 10 * time.Minute

var istLoc = time.FixedZone("IST", 5*3600+30*60)

type PriceBreakdown struct {
	Currency          string `json:"currency"`
	SubtotalPaise     int64  `json:"subtotal_paise"`
	TravelChargePaise int64  `json:"travel_charge_paise"`
	DiscountPaise     int64  `json:"discount_paise"`
	CgstPaise         int64  `json:"cgst_paise"`
	SgstPaise         int64  `json:"sgst_paise"`
	TotalPaise        int64  `json:"total_paise"`
}

type Hold struct {
	ID             uuid.UUID
	ZoneID         uuid.UUID
	SlotStart      time.Time
	SlotEnd        time.Time
	ExpiresAt      time.Time
	PriceBreakdown PriceBreakdown
}

type Booking struct {
	ID              uuid.UUID
	Ref             string
	Status          string
	Stage           string
	FulfilmentMode  string
	SlotStart       time.Time
	SlotEnd         time.Time
	ScheduleVersion int
	PriceBreakdown  PriceBreakdown
}

type CreateHoldInput struct {
	VehicleID  uuid.UUID
	AddressID  uuid.UUID
	ZoneID     uuid.UUID
	ServiceIDs []uuid.UUID
	SlotStart  time.Time
	SlotEnd    time.Time
}

type Service struct {
	pool  *pgxpool.Pool
	slots *slots.Service
}

func NewService(pool *pgxpool.Pool, slotSvc *slots.Service) *Service {
	return &Service{pool: pool, slots: slotSvc}
}

func (s *Service) customerIDByUser(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	var cid uuid.UUID
	err := s.pool.QueryRow(ctx, `SELECT id FROM customers WHERE user_id = $1`, userID).Scan(&cid)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, problem.NotFound("Customer profile not found.")
	}
	return cid, err
}

func (s *Service) CreateHold(ctx context.Context, userID uuid.UUID, in CreateHoldInput) (Hold, error) {
	if !in.SlotEnd.After(in.SlotStart) {
		return Hold{}, problem.Validation(problem.Field("slot_end", "slot_end must be after slot_start."))
	}
	if len(in.ServiceIDs) == 0 {
		return Hold{}, problem.Validation(problem.Field("service_ids", "Select at least one service."))
	}
	if s.slots != nil {
		if err := s.slots.ValidateWindow(ctx, in.ZoneID, in.SlotStart, in.SlotEnd); err != nil {
			return Hold{}, err
		}
	}

	cid, err := s.customerIDByUser(ctx, userID)
	if err != nil {
		return Hold{}, err
	}

	// Verify vehicle ownership
	var vehicleModelID uuid.UUID
	err = s.pool.QueryRow(ctx, `
		SELECT model_id FROM vehicles WHERE id = $1 AND customer_id = $2 AND archived_at IS NULL
	`, in.VehicleID, cid).Scan(&vehicleModelID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Hold{}, problem.NotFound("Vehicle not found.")
	}
	if err != nil {
		return Hold{}, err
	}

	// Verify address ownership and capture snapshot
	var (
		addrLabel, addrLine1, addrPincode string
		addrLat, addrLng                  float64
	)
	err = s.pool.QueryRow(ctx, `
		SELECT label, line1, pincode,
		       ST_Y(location::geometry), ST_X(location::geometry)
		FROM customer_addresses
		WHERE id = $1 AND customer_id = $2 AND archived_at IS NULL
	`, in.AddressID, cid).Scan(&addrLabel, &addrLine1, &addrPincode, &addrLat, &addrLng)
	if errors.Is(err, pgx.ErrNoRows) {
		return Hold{}, problem.NotFound("Address not found.")
	}
	if err != nil {
		return Hold{}, err
	}

	// Verify zone
	var travelPaise int64
	err = s.pool.QueryRow(ctx, `SELECT travel_charge_paise FROM zones WHERE id = $1 AND is_active = true`, in.ZoneID).Scan(&travelPaise)
	if errors.Is(err, pgx.ErrNoRows) {
		return Hold{}, problem.NotFound("Service zone not found.")
	}
	if err != nil {
		return Hold{}, err
	}

	// Compute subtotal from active services (using starting_price_paise)
	var subtotal int64
	for _, sid := range in.ServiceIDs {
		var p int64
		err := s.pool.QueryRow(ctx, `
			SELECT COALESCE(s.starting_price_paise, 0)
			FROM services s
			WHERE s.id = $1 AND s.is_active = true
		`, sid).Scan(&p)
		if errors.Is(err, pgx.ErrNoRows) {
			return Hold{}, problem.NotFound("One or more selected services were not found.")
		}
		if err != nil {
			return Hold{}, err
		}
		subtotal += p
	}
	_ = vehicleModelID

	taxable := subtotal + travelPaise
	cgst := (taxable * 9) / 100
	sgst := (taxable * 9) / 100
	breakdown := PriceBreakdown{
		Currency:          "INR",
		SubtotalPaise:     subtotal,
		TravelChargePaise: travelPaise,
		DiscountPaise:     0,
		CgstPaise:         cgst,
		SgstPaise:         sgst,
		TotalPaise:        taxable + cgst + sgst,
	}

	priceJSON, err := json.Marshal(breakdown)
	if err != nil {
		return Hold{}, err
	}
	addrJSON, err := json.Marshal(map[string]any{
		"address_id": in.AddressID,
		"label":      addrLabel,
		"line1":      addrLine1,
		"pincode":    addrPincode,
		"lat":        addrLat,
		"lng":        addrLng,
	})
	if err != nil {
		return Hold{}, err
	}

	slotIST := in.SlotStart.In(istLoc)
	localDate := slotIST.Format("2006-01-02")
	localTime := slotIST.Format("15:04:05")
	weekday := int(slotIST.Weekday())

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Hold{}, err
	}
	defer tx.Rollback(ctx)

	// Ensure slot_capacity row exists (seeded from zone_slot_rules) and lock it FOR UPDATE.
	var ruleCap int
	err = tx.QueryRow(ctx, `
		SELECT capacity FROM zone_slot_rules
		WHERE zone_id = $1 AND weekday = $2 AND is_active = true
	`, in.ZoneID, weekday).Scan(&ruleCap)
	if errors.Is(err, pgx.ErrNoRows) {
		return Hold{}, problem.Conflict(problem.CodeVersionConflict, "No active slot rule for the selected day.")
	}
	if err != nil {
		return Hold{}, err
	}

	capID, err := uuid.NewV7()
	if err != nil {
		return Hold{}, err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO slot_capacity (id, zone_id, local_date, slot_start_local, capacity, reserved)
		VALUES ($1, $2, $3::date, $4::time, $5, 0)
		ON CONFLICT (zone_id, local_date, slot_start_local) DO NOTHING
	`, capID, in.ZoneID, localDate, localTime, ruleCap)
	if err != nil {
		return Hold{}, err
	}

	var lockedCapID uuid.UUID
	var capVal, resVal int
	err = tx.QueryRow(ctx, `
		SELECT id, capacity, reserved
		FROM slot_capacity
		WHERE zone_id = $1 AND local_date = $2::date AND slot_start_local = $3::time
		FOR UPDATE
	`, in.ZoneID, localDate, localTime).Scan(&lockedCapID, &capVal, &resVal)
	if err != nil {
		return Hold{}, err
	}
	if resVal >= capVal {
		return Hold{}, problem.Conflict(problem.CodeVersionConflict, "Selected slot is full.")
	}

	if _, err := tx.Exec(ctx, `UPDATE slot_capacity SET reserved = reserved + 1, updated_at = now() WHERE id = $1`, lockedCapID); err != nil {
		return Hold{}, err
	}

	holdID, err := uuid.NewV7()
	if err != nil {
		return Hold{}, err
	}
	expiresAt := time.Now().UTC().Add(holdTTL)
	if _, err := tx.Exec(ctx, `
		INSERT INTO booking_holds (id, customer_id, vehicle_id, zone_id, slot_capacity_id, status, slot_start, slot_end, price_snapshot, address_snapshot, expires_at)
		VALUES ($1, $2, $3, $4, $5, 'ACTIVE', $6, $7, $8::jsonb, $9::jsonb, $10)
	`, holdID, cid, in.VehicleID, in.ZoneID, lockedCapID, in.SlotStart, in.SlotEnd, priceJSON, addrJSON, expiresAt); err != nil {
		return Hold{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return Hold{}, err
	}

	return Hold{
		ID:             holdID,
		ZoneID:         in.ZoneID,
		SlotStart:      in.SlotStart,
		SlotEnd:        in.SlotEnd,
		ExpiresAt:      expiresAt,
		PriceBreakdown: breakdown,
	}, nil
}

func (s *Service) ReleaseHold(ctx context.Context, userID, holdID uuid.UUID) error {
	cid, err := s.customerIDByUser(ctx, userID)
	if err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var status string
	var capID uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT status, slot_capacity_id FROM booking_holds
		WHERE id = $1 AND customer_id = $2
		FOR UPDATE
	`, holdID, cid).Scan(&status, &capID)
	if errors.Is(err, pgx.ErrNoRows) {
		return problem.NotFound("Booking hold not found.")
	}
	if err != nil {
		return err
	}
	if status == "ACTIVE" {
		if _, err := tx.Exec(ctx, `UPDATE booking_holds SET status = 'RELEASED' WHERE id = $1`, holdID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE slot_capacity SET reserved = GREATEST(0, reserved - 1), updated_at = now() WHERE id = $1`, capID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func newRef() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return "GG-" + strings.ToUpper(hex.EncodeToString(b))
}

func applyDiscount(b PriceBreakdown, discount int64) PriceBreakdown {
	gross := b.SubtotalPaise + b.TravelChargePaise
	if discount < 0 {
		discount = 0
	}
	if discount > gross {
		discount = gross
	}
	taxable := gross - discount
	cgst := (taxable * 9) / 100
	sgst := (taxable * 9) / 100
	b.DiscountPaise = discount
	b.CgstPaise = cgst
	b.SgstPaise = sgst
	b.TotalPaise = taxable + cgst + sgst
	if b.Currency == "" {
		b.Currency = "INR"
	}
	return b
}

func (s *Service) loadActiveHold(ctx context.Context, tx pgx.Tx, customerID, holdID uuid.UUID) (vehicleID, zoneID uuid.UUID, slotStart, slotEnd time.Time, priceRaw, addrRaw []byte, err error) {
	var status string
	var expiresAt time.Time
	err = tx.QueryRow(ctx, `
		SELECT vehicle_id, zone_id, status, slot_start, slot_end, price_snapshot, address_snapshot, expires_at
		FROM booking_holds
		WHERE id = $1 AND customer_id = $2
		FOR UPDATE
	`, holdID, customerID).Scan(&vehicleID, &zoneID, &status, &slotStart, &slotEnd, &priceRaw, &addrRaw, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, uuid.Nil, time.Time{}, time.Time{}, nil, nil, problem.NotFound("Booking hold not found.")
	}
	if err != nil {
		return uuid.Nil, uuid.Nil, time.Time{}, time.Time{}, nil, nil, err
	}
	if status != "ACTIVE" || time.Now().UTC().After(expiresAt) {
		return uuid.Nil, uuid.Nil, time.Time{}, time.Time{}, nil, nil, problem.Conflict(problem.CodeVersionConflict, "Booking hold has expired or was already used.")
	}
	return vehicleID, zoneID, slotStart, slotEnd, priceRaw, addrRaw, nil
}

func (s *Service) couponForCustomer(ctx context.Context, tx pgx.Tx, userID uuid.UUID, code string, lock bool) (uuid.UUID, int64, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return uuid.Nil, 0, nil
	}
	q := `
		SELECT c.id, c.amount_paise, c.status, c.expires_at, c.phone_e164, c.email::text
		FROM coupons c
		WHERE c.code = $1
	`
	if lock {
		q += ` FOR UPDATE`
	}
	var (
		id                   uuid.UUID
		amount               int64
		status, phone, email string
		expiresAt            time.Time
	)
	err := tx.QueryRow(ctx, q, code).Scan(&id, &amount, &status, &expiresAt, &phone, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, 0, problem.Validation(problem.Field("coupon_code", "That coupon code is not valid."))
	}
	if err != nil {
		return uuid.Nil, 0, err
	}
	if status != "ISSUED" || time.Now().UTC().After(expiresAt) {
		return uuid.Nil, 0, problem.Validation(problem.Field("coupon_code", "That coupon is no longer available."))
	}
	var userPhone string
	var userEmail *string
	if err := tx.QueryRow(ctx, `SELECT phone_e164, email::text FROM users WHERE id = $1`, userID).Scan(&userPhone, &userEmail); err != nil {
		return uuid.Nil, 0, err
	}
	emailMatch := userEmail != nil && strings.EqualFold(*userEmail, email)
	if userPhone != phone && !emailMatch {
		return uuid.Nil, 0, problem.Validation(problem.Field("coupon_code", "This coupon belongs to the mobile number or email used on the launch form."))
	}
	return id, amount, nil
}

// PreviewCoupon returns the hold price with a launch coupon applied. It does not redeem the coupon.
func (s *Service) PreviewCoupon(ctx context.Context, userID, holdID uuid.UUID, code string) (PriceBreakdown, error) {
	cid, err := s.customerIDByUser(ctx, userID)
	if err != nil {
		return PriceBreakdown{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return PriceBreakdown{}, err
	}
	defer tx.Rollback(ctx)
	_, _, _, _, priceRaw, _, err := s.loadActiveHold(ctx, tx, cid, holdID)
	if err != nil {
		return PriceBreakdown{}, err
	}
	var breakdown PriceBreakdown
	_ = json.Unmarshal(priceRaw, &breakdown)
	if strings.TrimSpace(code) == "" {
		return breakdown, tx.Commit(ctx)
	}
	_, amount, err := s.couponForCustomer(ctx, tx, userID, code, false)
	if err != nil {
		return PriceBreakdown{}, err
	}
	return applyDiscount(breakdown, amount), tx.Commit(ctx)
}

func (s *Service) Confirm(ctx context.Context, userID, holdID uuid.UUID, problemDesc *string, couponCode *string) (Booking, error) {
	cid, err := s.customerIDByUser(ctx, userID)
	if err != nil {
		return Booking{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Booking{}, err
	}
	defer tx.Rollback(ctx)

	vehicleID, zoneID, slotStart, slotEnd, priceRaw, addrRaw, err := s.loadActiveHold(ctx, tx, cid, holdID)
	if err != nil {
		return Booking{}, err
	}

	var addrSnap struct {
		Lat float64 `json:"lat"`
		Lng float64 `json:"lng"`
	}
	_ = json.Unmarshal(addrRaw, &addrSnap)

	var breakdown PriceBreakdown
	_ = json.Unmarshal(priceRaw, &breakdown)

	var couponID uuid.UUID
	if couponCode != nil && strings.TrimSpace(*couponCode) != "" {
		id, amount, err := s.couponForCustomer(ctx, tx, userID, *couponCode, true)
		if err != nil {
			return Booking{}, err
		}
		couponID = id
		breakdown = applyDiscount(breakdown, amount)
		priceRaw, err = json.Marshal(breakdown)
		if err != nil {
			return Booking{}, err
		}
	}

	bookingID, err := uuid.NewV7()
	if err != nil {
		return Booking{}, err
	}
	ref := newRef()

	if _, err := tx.Exec(ctx, `UPDATE booking_holds SET status = 'CONVERTED' WHERE id = $1`, holdID); err != nil {
		return Booking{}, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO bookings (id, ref, hold_id, customer_id, vehicle_id, zone_id, status, fulfilment_mode, stage, slot_start, slot_end, address_snapshot, service_location, price_snapshot, problem_description)
		VALUES ($1, $2, $3, $4, $5, $6, 'CONFIRMED', 'DOORSTEP', 'BOOKING_CONFIRMED', $7, $8, $9::jsonb, ST_SetSRID(ST_MakePoint($10, $11), 4326)::geography, $12::jsonb, $13)
	`, bookingID, ref, holdID, cid, vehicleID, zoneID, slotStart, slotEnd, addrRaw, addrSnap.Lng, addrSnap.Lat, priceRaw, problemDesc); err != nil {
		return Booking{}, err
	}
	if couponID != uuid.Nil {
		if _, err := tx.Exec(ctx, `
			UPDATE coupons SET status = 'REDEEMED', redeemed_booking_id = $2, redeemed_at = now()
			WHERE id = $1 AND status = 'ISSUED'
		`, couponID, bookingID); err != nil {
			return Booking{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return Booking{}, err
	}

	return Booking{
		ID:              bookingID,
		Ref:             ref,
		Status:          "CONFIRMED",
		Stage:           "BOOKING_CONFIRMED",
		FulfilmentMode:  "DOORSTEP",
		SlotStart:       slotStart,
		SlotEnd:         slotEnd,
		ScheduleVersion: 1,
		PriceBreakdown:  breakdown,
	}, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, limit int) ([]Booking, error) {
	cid, err := s.customerIDByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, ref, status, stage, fulfilment_mode, slot_start, slot_end, schedule_version, price_snapshot
		FROM bookings
		WHERE customer_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2
	`, cid, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Booking{}
	for rows.Next() {
		var b Booking
		var priceRaw []byte
		if err := rows.Scan(&b.ID, &b.Ref, &b.Status, &b.Stage, &b.FulfilmentMode, &b.SlotStart, &b.SlotEnd, &b.ScheduleVersion, &priceRaw); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(priceRaw, &b.PriceBreakdown)
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Service) Get(ctx context.Context, userID, bookingID uuid.UUID) (Booking, error) {
	cid, err := s.customerIDByUser(ctx, userID)
	if err != nil {
		return Booking{}, err
	}
	var b Booking
	var priceRaw []byte
	err = s.pool.QueryRow(ctx, `
		SELECT id, ref, status, stage, fulfilment_mode, slot_start, slot_end, schedule_version, price_snapshot
		FROM bookings
		WHERE id = $1 AND customer_id = $2
	`, bookingID, cid).Scan(&b.ID, &b.Ref, &b.Status, &b.Stage, &b.FulfilmentMode, &b.SlotStart, &b.SlotEnd, &b.ScheduleVersion, &priceRaw)
	if errors.Is(err, pgx.ErrNoRows) {
		return Booking{}, problem.NotFound("Booking not found.")
	}
	if err != nil {
		return Booking{}, err
	}
	_ = json.Unmarshal(priceRaw, &b.PriceBreakdown)
	return b, nil
}

func (s *Service) Cancel(ctx context.Context, userID, bookingID uuid.UUID, reason string) (Booking, error) {
	cid, err := s.customerIDByUser(ctx, userID)
	if err != nil {
		return Booking{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Booking{}, err
	}
	defer tx.Rollback(ctx)

	var (
		b        Booking
		holdID   *uuid.UUID
		priceRaw []byte
	)
	err = tx.QueryRow(ctx, `
		SELECT id, ref, hold_id, status, stage, fulfilment_mode, slot_start, slot_end, schedule_version, price_snapshot
		FROM bookings
		WHERE id = $1 AND customer_id = $2
		FOR UPDATE
	`, bookingID, cid).Scan(&b.ID, &b.Ref, &holdID, &b.Status, &b.Stage, &b.FulfilmentMode, &b.SlotStart, &b.SlotEnd, &b.ScheduleVersion, &priceRaw)
	if errors.Is(err, pgx.ErrNoRows) {
		return Booking{}, problem.NotFound("Booking not found.")
	}
	if err != nil {
		return Booking{}, err
	}
	if b.Status != "CONFIRMED" {
		return Booking{}, problem.Conflict(problem.CodeVersionConflict, "Booking is already cancelled or closed.")
	}

	if _, err := tx.Exec(ctx, `
		UPDATE bookings
		SET status = 'CANCELLED', cancellation_reason = $2, cancelled_at = now(), updated_at = now()
		WHERE id = $1
	`, bookingID, strings.TrimSpace(reason)); err != nil {
		return Booking{}, err
	}

	if holdID != nil {
		if _, err := tx.Exec(ctx, `
			UPDATE slot_capacity
			SET reserved = GREATEST(0, reserved - 1), updated_at = now()
			WHERE id = (SELECT slot_capacity_id FROM booking_holds WHERE id = $1)
		`, *holdID); err != nil {
			return Booking{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return Booking{}, err
	}
	b.Status = "CANCELLED"
	_ = json.Unmarshal(priceRaw, &b.PriceBreakdown)
	return b, nil
}
