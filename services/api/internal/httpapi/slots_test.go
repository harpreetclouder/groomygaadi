package httpapi_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

const zoneSouthBlr = "01960000-0000-7000-8000-000000000501"

func TestPublicSlotsRulesHolidaysCapacityAndCutoff(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := context.Background()
	anon := newClient(e.base)

	day1 := bookableDay(0)
	day2 := bookableDay(1)
	d1 := day1.Format("2006-01-02")
	d2 := day2.Format("2006-01-02")

	if _, err := e.pool.Exec(ctx, `
		INSERT INTO holidays (id, zone_id, holiday_date, name)
		VALUES ($1, $2, $3::date, 'Test Holiday')
	`, uuid.New(), zoneSouthBlr, d2); err != nil {
		t.Fatalf("insert holiday: %v", err)
	}

	if _, err := e.pool.Exec(ctx, `
		INSERT INTO slot_capacity (id, zone_id, local_date, slot_start_local, capacity, reserved)
		VALUES ($1, $2, $3::date, '10:00', 1, 1)
	`, uuid.New(), zoneSouthBlr, d1); err != nil {
		t.Fatalf("insert slot_capacity: %v", err)
	}

	path := fmt.Sprintf("/v1/public/slots?zone_id=%s&from_date=%s&to_date=%s", zoneSouthBlr, d1, d2)
	body := anon.get(t, path).must(t, http.StatusOK).obj(t)
	days, _ := body["days"].([]any)
	if len(days) != 2 {
		t.Fatalf("expected 2 days, got %d: %+v", len(days), body)
	}

	day1Body := days[0].(map[string]any)
	slots1 := day1Body["slots"].([]any)
	if len(slots1) == 0 {
		t.Fatalf("expected non-empty slots on %s", d1)
	}
	foundHidden := false
	foundAvailable := false
	var firstStart, lastStart time.Time
	for i, raw := range slots1 {
		s := raw.(map[string]any)
		if s["status"] != "AVAILABLE" {
			t.Fatalf("customer slots must only include AVAILABLE windows, got %+v", s)
		}
		start, err := time.Parse(time.RFC3339, s["slot_start"].(string))
		if err != nil {
			t.Fatal(err)
		}
		end, err := time.Parse(time.RFC3339, s["slot_end"].(string))
		if err != nil {
			t.Fatal(err)
		}
		if end.Sub(start) != 90*time.Minute {
			t.Fatalf("expected 90-minute window, got %s to %s", start, end)
		}
		startIST := start.In(day1.Location())
		if startIST.Hour() == 10 && startIST.Minute() == 0 {
			foundHidden = true
		}
		if i == 0 {
			firstStart = startIST
		}
		lastStart = startIST
		foundAvailable = true
	}
	if foundHidden {
		t.Fatalf("booked 10:00 window must be hidden from customers on %s", d1)
	}
	if !foundAvailable {
		t.Fatalf("expected AVAILABLE slots on %s, got %+v", d1, slots1)
	}
	if firstStart.Hour() != 11 || firstStart.Minute() != 30 {
		t.Fatalf("expected first open slot 11:30 after 10:00 was booked, got %s", firstStart)
	}
	if lastStart.Hour() != 19 || lastStart.Minute() != 0 {
		t.Fatalf("expected last slot 19:00 IST, got %s", lastStart)
	}

	day2Body := days[1].(map[string]any)
	slots2 := day2Body["slots"].([]any)
	if len(slots2) != 0 {
		t.Fatalf("expected 0 slots on holiday %s, got %d", d2, len(slots2))
	}

	preLaunch := anon.get(t, fmt.Sprintf("/v1/public/slots?zone_id=%s&from_date=2026-12-20&to_date=2026-12-21", zoneSouthBlr)).
		must(t, http.StatusOK).obj(t)
	preDays, _ := preLaunch["days"].([]any)
	for _, raw := range preDays {
		day := raw.(map[string]any)
		if slots, _ := day["slots"].([]any); len(slots) != 0 {
			t.Fatalf("expected no slots before 5 January 2027, got %+v", day)
		}
	}

	far := bookableDay(30).Format("2006-01-02")
	anon.get(t, fmt.Sprintf("/v1/public/slots?zone_id=%s&from_date=%s&to_date=%s", zoneSouthBlr, d1, far)).
		must(t, http.StatusBadRequest)

	anon.get(t, fmt.Sprintf("/v1/public/slots?zone_id=%s&from_date=%s&to_date=%s", uuid.New(), d1, d1)).
		must(t, http.StatusNotFound)
}
