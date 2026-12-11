package httpapi_test

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestConcurrentSlotHoldRespectsCapacityAndReleaseRestoresIt(t *testing.T) {
	t.Parallel()
	e := setup(t)
	c := e.login(t, "+919800000071")

	veh := c.post(t, "/v1/me/vehicles", map[string]any{
		"model_id":            modelBrezza,
		"registration_number": "KA01CC7001",
		"fuel_type":           "PETROL",
		"transmission":        "MANUAL",
	}).must(t, http.StatusCreated).obj(t)
	addr := c.post(t, "/v1/me/addresses", addrBody(nil)).must(t, http.StatusCreated).obj(t)

	// Pick a future slot 5 days out (zone_slot_rules weekday capacity = 4).
	ist := time.FixedZone("IST", 5*3600+30*60)
	d := time.Now().In(ist).AddDate(0, 0, 5)
	slotStart := time.Date(d.Year(), d.Month(), d.Day(), 10, 0, 0, 0, ist)
	slotEnd := slotStart.Add(time.Hour)

	const capacity = 4
	const racers = 7
	var wg sync.WaitGroup
	results := make(chan resp, racers)

	for range racers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := postWithIdem(t, c, "/v1/me/booking-holds", uuid.New().String(), map[string]any{
				"vehicle_id":  veh["id"],
				"address_id":  addr["id"],
				"zone_id":     zoneSouthBlr,
				"service_ids": []string{serviceBasic},
				"slot_start":  slotStart.Format(time.RFC3339),
				"slot_end":    slotEnd.Format(time.RFC3339),
			})
			results <- r
		}()
	}
	wg.Wait()
	close(results)

	var createdIDs []string
	var conflicts int
	for r := range results {
		switch r.status {
		case http.StatusCreated:
			createdIDs = append(createdIDs, r.obj(t)["id"].(string))
		case http.StatusConflict:
			conflicts++
		default:
			t.Fatalf("unexpected status %d: %s", r.status, r.body)
		}
	}

	if len(createdIDs) != capacity || conflicts != racers-capacity {
		t.Fatalf("expected %d created and %d conflicts, got %d created and %d conflicts",
			capacity, racers-capacity, len(createdIDs), conflicts)
	}

	// Releasing one hold must restore 1 unit of capacity immediately.
	c.del(t, "/v1/me/booking-holds/"+createdIDs[0]).must(t, http.StatusNoContent)

	postWithIdem(t, c, "/v1/me/booking-holds", uuid.New().String(), map[string]any{
		"vehicle_id":  veh["id"],
		"address_id":  addr["id"],
		"zone_id":     zoneSouthBlr,
		"service_ids": []string{serviceBasic},
		"slot_start":  slotStart.Format(time.RFC3339),
		"slot_end":    slotEnd.Format(time.RFC3339),
	}).must(t, http.StatusCreated)
}
