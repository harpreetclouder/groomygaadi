package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMechanicCheckInNotificationAndCustomerLiveTracking(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := context.Background()

	// 1. Customer creates a confirmed booking.
	c1 := e.login(t, "+919800000101")
	c2 := e.login(t, "+919800000102")
	veh := c1.post(t, "/v1/me/vehicles", map[string]any{
		"model_id":            modelBrezza,
		"registration_number": "KA01TR1001",
		"fuel_type":           "PETROL",
		"transmission":        "MANUAL",
	}).must(t, http.StatusCreated).obj(t)
	addr := c1.post(t, "/v1/me/addresses", addrBody(nil)).must(t, http.StatusCreated).obj(t)

	ist := time.FixedZone("IST", 5*3600+30*60)
	d := time.Now().In(ist).AddDate(0, 0, 2)
	slotStart := time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, ist)
	hold := postWithIdem(t, c1, "/v1/me/booking-holds", uuid.New().String(), map[string]any{
		"vehicle_id":  veh["id"],
		"address_id":  addr["id"],
		"zone_id":     zoneSouthBlr,
		"service_ids": []string{serviceBasic},
		"slot_start":  slotStart.Format(time.RFC3339),
		"slot_end":    slotStart.Add(time.Hour).Format(time.RFC3339),
	}).must(t, http.StatusCreated).obj(t)
	booking := postWithIdem(t, c1, "/v1/me/bookings", uuid.New().String(), map[string]any{
		"hold_id": hold["id"],
	}).must(t, http.StatusCreated).obj(t)
	bookingID := booking["id"].(string)

	// 2. Provision STAFF + MECHANIC and sign them in.
	opsUserID := uuid.New()
	if _, err := e.pool.Exec(ctx, `INSERT INTO users (id, phone_e164, full_name) VALUES ($1, '+919800000103', 'Ops Lead')`, opsUserID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1, 'ADMIN')`, opsUserID); err != nil {
		t.Fatal(err)
	}
	mechUserID := uuid.New()
	mechID := uuid.New()
	if _, err := e.pool.Exec(ctx, `INSERT INTO users (id, phone_e164, full_name) VALUES ($1, '+919800000104', 'Vikram Mechanic')`, mechUserID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1, 'MECHANIC')`, mechUserID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO mechanics (id, user_id, verification_status) VALUES ($1, $2, 'VERIFIED')`, mechID, mechUserID); err != nil {
		t.Fatal(err)
	}

	staff := newClient(e.base)
	e.requestOTP(t, staff, "+919800000103", "STAFF").must(t, http.StatusAccepted)
	e.verifyOTP(t, staff, "+919800000103", "STAFF", e.latestCode(t, "+919800000103")).must(t, http.StatusOK)

	mech := newClient(e.base)
	e.requestOTP(t, mech, "+919800000104", "MECHANIC").must(t, http.StatusAccepted)
	e.verifyOTP(t, mech, "+919800000104", "MECHANIC", e.latestCode(t, "+919800000104")).must(t, http.StatusOK)

	// 3. Ops assigns mechanic -> mechanic receives MECHANIC_ASSIGNED_SHARE_LOCATION notification.
	assigned := postWithIdem(t, staff, "/v1/ops/bookings/"+bookingID+"/assign", uuid.New().String(), map[string]any{
		"mechanic_id": mechID.String(),
	}).must(t, http.StatusCreated).obj(t)
	assignmentID := assigned["id"].(string)

	var shareNotifCount int
	if err := e.pool.QueryRow(ctx, `
		SELECT count(*) FROM notifications
		WHERE recipient_user_id = $1 AND template_key = 'MECHANIC_ASSIGNED_SHARE_LOCATION'
	`, mechUserID).Scan(&shareNotifCount); err != nil || shareNotifCount != 1 {
		t.Fatalf("expected 1 MECHANIC_ASSIGNED_SHARE_LOCATION notification, got %d (err=%v)", shareNotifCount, err)
	}

	// 4. Mechanic accepts job; before check-in, customer tracking must NOT expose GPS.
	postWithIdem(t, mech, "/v1/mechanic/jobs/"+assignmentID+"/accept", uuid.New().String(), map[string]any{}).must(t, http.StatusOK)

	preTrack := c1.get(t, "/v1/me/bookings/"+bookingID+"/tracking").must(t, http.StatusOK).obj(t)
	if preTrack["tracking_active"].(bool) {
		t.Fatalf("expected tracking_active=false before check-in, got %+v", preTrack)
	}
	if preTrack["mechanic_location"] != nil {
		t.Fatalf("expected mechanic_location=nil before check-in, got %+v", preTrack)
	}

	// 5. Mechanic checks in with initial GPS coordinates -> stage becomes MECHANIC_ON_THE_WAY + customer notified.
	checkin := mech.post(t, "/v1/mechanic/jobs/"+assignmentID+"/checkin", map[string]any{
		"lat":        12.9279,
		"lng":        77.6271,
		"accuracy_m": 12.5,
	}).must(t, http.StatusOK).obj(t)
	if checkin["stage"] != "MECHANIC_ON_THE_WAY" || !checkin["location_shared"].(bool) {
		t.Fatalf("unexpected checkin response: %+v", checkin)
	}

	// 6. Mechanic sends a live GPS update ping.
	ping := mech.post(t, "/v1/mechanic/jobs/"+assignmentID+"/location", map[string]any{
		"lat":        12.9310,
		"lng":        77.6240,
		"accuracy_m": 8.0,
		"speed_mps":  6.5,
	}).must(t, http.StatusOK).obj(t)
	if ping["eta_minutes"].(float64) < 1 {
		t.Fatalf("expected eta_minutes >= 1, got %+v", ping)
	}

	// 7. Customer polls live tracking and receives live coordinates, mechanic name, distance, and ETA; c2 gets 404 (IDOR).
	live := c1.get(t, "/v1/me/bookings/"+bookingID+"/tracking").must(t, http.StatusOK).obj(t)
	if !live["tracking_active"].(bool) {
		t.Fatalf("expected tracking_active=true after check-in, got %+v", live)
	}
	if live["mechanic_name"] != "Vikram Mechanic" {
		t.Fatalf("expected Vikram Mechanic, got %+v", live)
	}
	loc, ok := live["mechanic_location"].(map[string]any)
	if !ok || loc["lat"].(float64) < 12.93 || loc["lat"].(float64) > 12.932 {
		t.Fatalf("unexpected mechanic_location: %+v", live)
	}
	c2.get(t, "/v1/me/bookings/"+bookingID+"/tracking").must(t, http.StatusNotFound)
}
