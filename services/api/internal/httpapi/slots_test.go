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

	// Pick two future dates (tomorrow+2 and tomorrow+3) so all slots are past cutoff.
	d1 := time.Now().UTC().AddDate(0, 0, 2).Format("2006-01-02")
	d2 := time.Now().UTC().AddDate(0, 0, 3).Format("2006-01-02")

	// Mark d2 as a holiday for South Bangalore.
	if _, err := e.pool.Exec(ctx, `
		INSERT INTO holidays (id, zone_id, holiday_date, name)
		VALUES ($1, $2, $3::date, 'Test Holiday')
	`, uuid.New(), zoneSouthBlr, d2); err != nil {
		t.Fatalf("insert holiday: %v", err)
	}

	// Mark 10:00 slot on d1 as FULL in slot_capacity.
	if _, err := e.pool.Exec(ctx, `
		INSERT INTO slot_capacity (id, zone_id, local_date, slot_start_local, capacity, reserved)
		VALUES ($1, $2, $3::date, '10:00', 4, 4)
	`, uuid.New(), zoneSouthBlr, d1); err != nil {
		t.Fatalf("insert slot_capacity: %v", err)
	}

	path := fmt.Sprintf("/v1/public/slots?zone_id=%s&from_date=%s&to_date=%s", zoneSouthBlr, d1, d2)
	body := anon.get(t, path).must(t, http.StatusOK).obj(t)
	days, _ := body["days"].([]any)
	if len(days) != 2 {
		t.Fatalf("expected 2 days, got %d: %+v", len(days), body)
	}

	day1 := days[0].(map[string]any)
	slots1 := day1["slots"].([]any)
	if len(slots1) == 0 {
		t.Fatalf("expected non-empty slots on %s", d1)
	}
	foundFull := false
	foundAvailable := false
	for _, raw := range slots1 {
		s := raw.(map[string]any)
		if s["status"] == "FULL" {
			foundFull = true
		}
		if s["status"] == "AVAILABLE" {
			foundAvailable = true
		}
	}
	if !foundFull || !foundAvailable {
		t.Fatalf("expected both FULL and AVAILABLE slots on %s, got %+v", d1, slots1)
	}

	// Holiday day2 should have 0 slots.
	day2 := days[1].(map[string]any)
	slots2 := day2["slots"].([]any)
	if len(slots2) != 0 {
		t.Fatalf("expected 0 slots on holiday %s, got %d", d2, len(slots2))
	}

	// Range > 14 days -> 400
	far := time.Now().UTC().AddDate(0, 0, 30).Format("2006-01-02")
	anon.get(t, fmt.Sprintf("/v1/public/slots?zone_id=%s&from_date=%s&to_date=%s", zoneSouthBlr, d1, far)).
		must(t, http.StatusBadRequest)

	// Unknown zone -> 404
	anon.get(t, fmt.Sprintf("/v1/public/slots?zone_id=%s&from_date=%s&to_date=%s", uuid.New(), d1, d1)).
		must(t, http.StatusNotFound)
}
