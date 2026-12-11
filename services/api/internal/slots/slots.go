// Package slots implements S2-02: advisory slot availability engine (IST rules, holidays, cutoff, capacity).
package slots

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/platform/problem"
)

const maxRangeDays = 14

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
