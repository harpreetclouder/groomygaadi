// Package slots implements S2-02: advisory slot availability engine (IST rules, holidays, cutoff, capacity).
package slots

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/platform/problem"
)

const maxRangeDays = 14

// LaunchDate is the first bookable IST calendar day.
var LaunchDate = time.Date(2027, 1, 5, 0, 0, 0, 0, time.FixedZone("IST", 5*3600+30*60))

var istLoc = time.FixedZone("IST", 5*3600+30*60)

type Status string

const (
	StatusAvailable Status = "AVAILABLE"
	StatusCutoff    Status = "CUTOFF"
	StatusFull      Status = "FULL"
)

type Option struct {
	SlotStart     time.Time
	SlotEnd       time.Time
	Status        Status
	RemainingHint int
}

type Day struct {
	Date  string // YYYY-MM-DD
	Slots []Option
}

type Service struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, now: time.Now}
}

type rule struct {
	weekday       int
	openHour      int
	openMin       int
	closeHour     int
	closeMin      int
	slotMinutes   int
	capacity      int
	cutoffMinutes int
}

type capEntry struct {
	capacity int
	reserved int
}

func (s *Service) List(ctx context.Context, zoneID uuid.UUID, fromDate, toDate time.Time) ([]Day, error) {
	from := time.Date(fromDate.Year(), fromDate.Month(), fromDate.Day(), 0, 0, 0, 0, istLoc)
	to := time.Date(toDate.Year(), toDate.Month(), toDate.Day(), 0, 0, 0, 0, istLoc)
	if to.Before(from) {
		return nil, problem.Validation(problem.Field("to_date", "to_date must be on or after from_date."))
	}
	daysCount := int(to.Sub(from).Hours()/24) + 1
	if daysCount > maxRangeDays {
		return nil, problem.Validation(problem.Field("to_date", fmt.Sprintf("Date range cannot exceed %d days.", maxRangeDays)))
	}

	var active bool
	if err := s.pool.QueryRow(ctx, `SELECT is_active FROM zones WHERE id = $1`, zoneID).Scan(&active); err != nil {
		return nil, problem.NotFound("Service zone not found.")
	}
	if !active {
		return nil, problem.NotFound("Service zone is not active.")
	}

	// 1. Load weekly rules
	rules := make(map[int]rule)
	rows, err := s.pool.Query(ctx, `
		SELECT weekday,
		       EXTRACT(HOUR FROM open_local)::int, EXTRACT(MINUTE FROM open_local)::int,
		       EXTRACT(HOUR FROM close_local)::int, EXTRACT(MINUTE FROM close_local)::int,
		       slot_minutes, capacity, cutoff_minutes
		FROM zone_slot_rules
		WHERE zone_id = $1 AND is_active = true
	`, zoneID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var r rule
		if err := rows.Scan(&r.weekday, &r.openHour, &r.openMin, &r.closeHour, &r.closeMin, &r.slotMinutes, &r.capacity, &r.cutoffMinutes); err != nil {
			rows.Close()
			return nil, err
		}
		rules[r.weekday] = r
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// 2. Load holidays
	holidays := make(map[string]struct{})
	hRows, err := s.pool.Query(ctx, `
		SELECT to_char(holiday_date, 'YYYY-MM-DD')
		FROM holidays
		WHERE (zone_id IS NULL OR zone_id = $1)
		  AND holiday_date BETWEEN $2::date AND $3::date
	`, zoneID, from.Format("2006-01-02"), to.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	for hRows.Next() {
		var d string
		if err := hRows.Scan(&d); err != nil {
			hRows.Close()
			return nil, err
		}
		holidays[d] = struct{}{}
	}
	hRows.Close()
	if err := hRows.Err(); err != nil {
		return nil, err
	}

	// 3. Load slot_capacity overrides/reservations
	caps := make(map[string]capEntry)
	cRows, err := s.pool.Query(ctx, `
		SELECT to_char(local_date, 'YYYY-MM-DD') || ' ' || to_char(slot_start_local, 'HH24:MI'),
		       capacity, reserved
		FROM slot_capacity
		WHERE zone_id = $1
		  AND local_date BETWEEN $2::date AND $3::date
	`, zoneID, from.Format("2006-01-02"), to.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	for cRows.Next() {
		var k string
		var ce capEntry
		if err := cRows.Scan(&k, &ce.capacity, &ce.reserved); err != nil {
			cRows.Close()
			return nil, err
		}
		caps[k] = ce
	}
	cRows.Close()
	if err := cRows.Err(); err != nil {
		return nil, err
	}

	nowIST := s.now().In(istLoc)
	out := make([]Day, 0, daysCount)

	for i := 0; i < daysCount; i++ {
		d := from.AddDate(0, 0, i)
		dateStr := d.Format("2006-01-02")
		day := Day{Date: dateStr, Slots: []Option{}}

		if d.Before(LaunchDate) {
			out = append(out, day)
			continue
		}
		if _, isHol := holidays[dateStr]; isHol {
			out = append(out, day)
			continue
		}
		r, ok := rules[int(d.Weekday())]
		if !ok || r.slotMinutes <= 0 {
			out = append(out, day)
			continue
		}

		openAt := time.Date(d.Year(), d.Month(), d.Day(), r.openHour, r.openMin, 0, 0, istLoc)
		closeAt := time.Date(d.Year(), d.Month(), d.Day(), r.closeHour, r.closeMin, 0, 0, istLoc)
		step := time.Duration(r.slotMinutes) * time.Minute
		cutoff := time.Duration(r.cutoffMinutes) * time.Minute

		for cur := openAt; !cur.Add(step).After(closeAt); cur = cur.Add(step) {
			end := cur.Add(step)
			capVal := r.capacity
			resVal := 0
			key := dateStr + " " + cur.Format("15:04")
			if ce, found := caps[key]; found {
				capVal = ce.capacity
				resVal = ce.reserved
			}
			rem := capVal - resVal
			if rem < 0 {
				rem = 0
			}

			var st Status
			hint := rem
			if nowIST.Add(cutoff).After(cur) {
				st = StatusCutoff
				hint = 0
			} else if rem == 0 {
				st = StatusFull
				hint = 0
			} else {
				st = StatusAvailable
			}

			day.Slots = append(day.Slots, Option{
				SlotStart:     cur,
				SlotEnd:       end,
				Status:        st,
				RemainingHint: hint,
			})
		}

		out = append(out, day)
	}

	return out, nil
}

// ValidateWindow rejects holds that are before launch, off the 90-minute grid,
// outside operating hours, on a holiday, or inside the booking cutoff.
func (s *Service) ValidateWindow(ctx context.Context, zoneID uuid.UUID, slotStart, slotEnd time.Time) error {
	start := slotStart.In(istLoc)
	end := slotEnd.In(istLoc)
	localDate := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, istLoc)
	if localDate.Before(LaunchDate) {
		return problem.Validation(problem.Field("slot_start", "Bookings open from 5 January 2027."))
	}
	if start.Second() != 0 || start.Nanosecond() != 0 || end.Second() != 0 || end.Nanosecond() != 0 {
		return problem.Validation(problem.Field("slot_start", "Choose one of the listed arrival windows."))
	}

	var holiday bool
	if err := s.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM holidays
			WHERE (zone_id IS NULL OR zone_id = $1) AND holiday_date = $2::date
		)
	`, zoneID, localDate.Format("2006-01-02")).Scan(&holiday); err != nil {
		return err
	}
	if holiday {
		return problem.Conflict(problem.CodeVersionConflict, "That date is closed for bookings.")
	}

	var r rule
	err := s.pool.QueryRow(ctx, `
		SELECT weekday,
		       EXTRACT(HOUR FROM open_local)::int, EXTRACT(MINUTE FROM open_local)::int,
		       EXTRACT(HOUR FROM close_local)::int, EXTRACT(MINUTE FROM close_local)::int,
		       slot_minutes, capacity, cutoff_minutes
		FROM zone_slot_rules
		WHERE zone_id = $1 AND weekday = $2 AND is_active = true
	`, zoneID, int(start.Weekday())).Scan(
		&r.weekday, &r.openHour, &r.openMin, &r.closeHour, &r.closeMin, &r.slotMinutes, &r.capacity, &r.cutoffMinutes,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return problem.Conflict(problem.CodeVersionConflict, "No active slot rule for the selected day.")
	}
	if err != nil {
		return err
	}
	if r.slotMinutes <= 0 {
		return problem.Validation(problem.Field("slot_start", "Choose one of the listed arrival windows."))
	}

	openAt := time.Date(start.Year(), start.Month(), start.Day(), r.openHour, r.openMin, 0, 0, istLoc)
	closeAt := time.Date(start.Year(), start.Month(), start.Day(), r.closeHour, r.closeMin, 0, 0, istLoc)
	step := time.Duration(r.slotMinutes) * time.Minute
	if !end.Equal(start.Add(step)) {
		return problem.Validation(problem.Field("slot_end", "Arrival windows are 90 minutes long."))
	}
	if start.Before(openAt) || start.Add(step).After(closeAt) {
		return problem.Validation(problem.Field("slot_start", "Choose a window between 10:00 AM and 9:00 PM IST."))
	}
	minsFromOpen := int(start.Sub(openAt).Minutes())
	if minsFromOpen < 0 || minsFromOpen%r.slotMinutes != 0 {
		return problem.Validation(problem.Field("slot_start", "Choose one of the listed arrival windows."))
	}

	cutoff := time.Duration(r.cutoffMinutes) * time.Minute
	if s.now().In(istLoc).Add(cutoff).After(start) {
		return problem.Conflict(problem.CodeVersionConflict, "Selected slot is no longer open.")
	}
	return nil
}
