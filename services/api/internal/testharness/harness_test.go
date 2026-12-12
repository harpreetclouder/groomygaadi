package testharness_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/groomygaadi/api/internal/testharness"
)

func TestFullLifecycleBookingDispatchAndLiveTracking(t *testing.T) {
	t.Parallel()
	env := testharness.NewEnv(t)

	// One-line actor provisioning with real sandbox OTP sessions across all 3 audiences.
	customer := env.NewCustomer(t, "+919811100001")
	otherCustomer := env.NewCustomer(t, "+919811100002")
	staff := env.NewStaff(t, "+919811100003")
	mechanic := env.NewMechanic(t, "+919811100004")

	// 1. Customer verifies serviceability, adds a vehicle & address, holds a slot, and confirms booking.
	svcCheck := env.AnonClient().Post(t, "/v1/public/serviceability/check", map[string]any{
		"location": map[string]any{"lat": 12.9165, "lng": 77.6101},
	}).MustStatus(t, http.StatusOK).JSON(t)
	if svcCheck["serviceable"] != true {
		t.Fatalf("expected South BLR to be serviceable, got %+v", svcCheck)
	}

	veh := customer.Client.Post(t, "/v1/me/vehicles", map[string]any{
		"model_id":            testharness.ModelBrezza,
		"registration_number": "KA01TH9001",
		"fuel_type":           "PETROL",
		"transmission":        "MANUAL",
	}).MustStatus(t, http.StatusCreated).JSON(t)

	addr := customer.Client.Post(t, "/v1/me/addresses", map[string]any{
		"label":    "Home",
		"line1":    "24th Main, HSR Layout Sector 1",
		"pincode":  "560102",
		"location": map[string]any{"lat": 12.9121, "lng": 77.6446},
	}).MustStatus(t, http.StatusCreated).JSON(t)

	ist := time.FixedZone("IST", 5*3600+30*60)
	day := time.Now().In(ist).AddDate(0, 0, 2)
	slotStart := time.Date(day.Year(), day.Month(), day.Day(), 10, 0, 0, 0, ist)

	hold := customer.Client.PostIdem(t, "/v1/me/booking-holds", "", map[string]any{
		"vehicle_id":  veh["id"],
		"address_id":  addr["id"],
		"zone_id":     testharness.ZoneSouthBLR,
		"service_ids": []string{testharness.ServiceBasic},
		"slot_start":  slotStart.Format(time.RFC3339),
		"slot_end":    slotStart.Add(time.Hour).Format(time.RFC3339),
	}).MustStatus(t, http.StatusCreated).JSON(t)

	booking := customer.Client.PostIdem(t, "/v1/me/bookings", "", map[string]any{
		"hold_id": hold["id"],
	}).MustStatus(t, http.StatusCreated).JSON(t)
	bookingID := booking["id"].(string)

	// 2. Staff assigns the verified mechanic to the booking.
	assigned := staff.Client.PostIdem(t, "/v1/ops/bookings/"+bookingID+"/assign", "", map[string]any{
		"mechanic_id": mechanic.MechanicID,
	}).MustStatus(t, http.StatusCreated).JSON(t)
	assignmentID := assigned["id"].(string)

	// 3. Mechanic accepts the job, checks in with GPS, and sends a live location ping.
	mechanic.Client.PostIdem(t, "/v1/mechanic/jobs/"+assignmentID+"/accept", "", map[string]any{}).
		MustStatus(t, http.StatusOK)

	checkin := mechanic.Client.Post(t, "/v1/mechanic/jobs/"+assignmentID+"/checkin", map[string]any{
		"lat":        12.9200,
		"lng":        77.6380,
		"accuracy_m": 10.0,
	}).MustStatus(t, http.StatusOK).JSON(t)
	if checkin["stage"] != "MECHANIC_ON_THE_WAY" || checkin["location_shared"] != true {
		t.Fatalf("unexpected checkin payload: %+v", checkin)
	}

	mechanic.Client.Post(t, "/v1/mechanic/jobs/"+assignmentID+"/location", map[string]any{
		"lat":        12.9155,
		"lng":        77.6410,
		"accuracy_m": 7.5,
		"speed_mps":  5.0,
	}).MustStatus(t, http.StatusOK)

	// 4. Customer sees live tracking; another customer gets 404 NOT_FOUND (IDOR protection).
	live := customer.Client.Get(t, "/v1/me/bookings/"+bookingID+"/tracking").MustStatus(t, http.StatusOK).JSON(t)
	if live["tracking_active"] != true {
		t.Fatalf("expected tracking_active=true, got %+v", live)
	}
	if live["mechanic_name"] != "Harness Field Mechanic" {
		t.Fatalf("unexpected mechanic_name: %+v", live["mechanic_name"])
	}
	if loc, ok := live["mechanic_location"].(map[string]any); !ok || loc["lat"] == nil || loc["lng"] == nil {
		t.Fatalf("expected live mechanic_location coordinates, got %+v", live)
	}

	otherCustomer.Client.Get(t, "/v1/me/bookings/"+bookingID+"/tracking").MustProblem(t, http.StatusNotFound, "NOT_FOUND")
}
