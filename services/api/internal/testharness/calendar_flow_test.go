package testharness_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/groomygaadi/api/internal/testharness"
)

func TestConfirmedWindowHiddenAndOfferedToMechanicAndOps(t *testing.T) {
	t.Parallel()
	env := testharness.NewEnv(t)
	customer := env.NewCustomer(t, "+919811144401")
	other := env.NewCustomer(t, "+919811144402")
	staff := env.NewStaff(t, "+919811144403")
	mechanic := env.NewMechanic(t, "+919811144404")

	veh := customer.Client.Post(t, "/v1/me/vehicles", map[string]any{
		"model_id": testharness.ModelBrezza, "registration_number": "KA01CL9001",
		"fuel_type": "PETROL", "transmission": "MANUAL",
	}).MustStatus(t, http.StatusCreated).JSON(t)
	addr := customer.Client.Post(t, "/v1/me/addresses", map[string]any{
		"label": "Home", "line1": "HSR Layout", "pincode": "560102",
		"location": map[string]any{"lat": 12.9121, "lng": 77.6446},
	}).MustStatus(t, http.StatusCreated).JSON(t)

	day := testharness.BookableDay(0)
	slotStart := testharness.BookableStart(day, 10, 0)
	date := day.Format("2006-01-02")

	offGrid := customer.Client.PostIdem(t, "/v1/me/booking-holds", "", map[string]any{
		"vehicle_id": veh["id"], "address_id": addr["id"], "zone_id": testharness.ZoneSouthBLR,
		"service_ids": []string{testharness.ServiceBasic},
		"slot_start":  testharness.BookableStart(day, 11, 0).Format(time.RFC3339),
		"slot_end":    testharness.BookableStart(day, 12, 30).Format(time.RFC3339),
	})
	if offGrid.Status != http.StatusBadRequest {
		t.Fatalf("off-grid hold status = %d, want 400; body=%s", offGrid.Status, offGrid.Body)
	}

	hold := customer.Client.PostIdem(t, "/v1/me/booking-holds", "", map[string]any{
		"vehicle_id": veh["id"], "address_id": addr["id"], "zone_id": testharness.ZoneSouthBLR,
		"service_ids": []string{testharness.ServiceBasic},
		"slot_start":  slotStart.Format(time.RFC3339),
		"slot_end":    slotStart.Add(testharness.SlotDuration).Format(time.RFC3339),
	}).MustStatus(t, http.StatusCreated).JSON(t)
	booking := customer.Client.PostIdem(t, "/v1/me/bookings", "", map[string]any{
		"hold_id": hold["id"],
	}).MustStatus(t, http.StatusCreated).JSON(t)

	slots := env.AnonClient().Get(t, fmt.Sprintf(
		"/v1/public/slots?zone_id=%s&from_date=%s&to_date=%s",
		testharness.ZoneSouthBLR, date, date,
	)).MustStatus(t, http.StatusOK).JSON(t)
	days := slots["days"].([]any)
	if len(days) != 1 {
		t.Fatalf("expected 1 slot day, got %+v", slots)
	}
	for _, raw := range days[0].(map[string]any)["slots"].([]any) {
		opt := raw.(map[string]any)
		start, err := time.Parse(time.RFC3339, opt["slot_start"].(string))
		if err != nil {
			t.Fatal(err)
		}
		if start.Equal(slotStart) || start.UTC().Equal(slotStart.UTC()) {
			t.Fatalf("confirmed 10:00 window is still visible to customers: %+v", opt)
		}
	}

	opsItems := staff.Client.Get(t, "/v1/ops/bookings").MustStatus(t, http.StatusOK).JSON(t)["items"].([]any)
	if len(opsItems) != 1 {
		t.Fatalf("expected ops dashboard to show the confirmed booking, got %d", len(opsItems))
	}
	opsBooking := opsItems[0].(map[string]any)
	if opsBooking["id"] != booking["id"] {
		t.Fatalf("ops booking mismatch: %+v", opsBooking)
	}

	jobs := mechanic.Client.Get(t, "/v1/mechanic/jobs").MustStatus(t, http.StatusOK).JSON(t)["items"].([]any)
	if len(jobs) != 1 {
		t.Fatalf("expected confirmed window on the mechanic app, got %d jobs", len(jobs))
	}
	job := jobs[0].(map[string]any)
	if job["booking_id"] != booking["id"] {
		t.Fatalf("mechanic job mismatch: %+v", job)
	}

	otherVeh := other.Client.Post(t, "/v1/me/vehicles", map[string]any{
		"model_id": testharness.ModelBrezza, "registration_number": "KA01CL9002",
		"fuel_type": "PETROL", "transmission": "MANUAL",
	}).MustStatus(t, http.StatusCreated).JSON(t)
	otherAddr := other.Client.Post(t, "/v1/me/addresses", map[string]any{
		"label": "Home", "line1": "HSR Layout", "pincode": "560102",
		"location": map[string]any{"lat": 12.9121, "lng": 77.6446},
	}).MustStatus(t, http.StatusCreated).JSON(t)
	taken := other.Client.PostIdem(t, "/v1/me/booking-holds", "", map[string]any{
		"vehicle_id": otherVeh["id"], "address_id": otherAddr["id"], "zone_id": testharness.ZoneSouthBLR,
		"service_ids": []string{testharness.ServiceBasic},
		"slot_start":  slotStart.Format(time.RFC3339),
		"slot_end":    slotStart.Add(testharness.SlotDuration).Format(time.RFC3339),
	})
	if taken.Status != http.StatusConflict {
		t.Fatalf("second customer hold status = %d, want 409; body=%s", taken.Status, taken.Body)
	}
}
