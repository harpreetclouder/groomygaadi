package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestDispatchAssignOverlapAndMechanicAccept(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := context.Background()

	// 1. Customer creates a confirmed booking.
	cust := e.login(t, "+919800000051")
	veh := cust.post(t, "/v1/me/vehicles", map[string]any{
		"model_id":            modelBrezza,
		"registration_number": "KA01DP5001",
		"fuel_type":           "PETROL",
		"transmission":        "MANUAL",
	}).must(t, http.StatusCreated).obj(t)
	addr := cust.post(t, "/v1/me/addresses", addrBody(nil)).must(t, http.StatusCreated).obj(t)

	ist := time.FixedZone("IST", 5*3600+30*60)
	d := time.Now().In(ist).AddDate(0, 0, 2)
	slotStart := time.Date(d.Year(), d.Month(), d.Day(), 11, 0, 0, 0, ist)
	slotEnd := slotStart.Add(time.Hour)

	hold := postWithIdem(t, cust, "/v1/me/booking-holds", uuid.New().String(), map[string]any{
		"vehicle_id":  veh["id"],
		"address_id":  addr["id"],
		"zone_id":     zoneSouthBlr,
		"service_ids": []string{serviceBasic},
		"slot_start":  slotStart.Format(time.RFC3339),
		"slot_end":    slotEnd.Format(time.RFC3339),
	}).must(t, http.StatusCreated).obj(t)
	booking := postWithIdem(t, cust, "/v1/me/bookings", uuid.New().String(), map[string]any{
		"hold_id": hold["id"],
	}).must(t, http.StatusCreated).obj(t)
	bookingID := booking["id"].(string)

	// 2. Provision an OPS user and a MECHANIC user in DB and sign them in with their audiences.
	opsUserID := uuid.New()
	if _, err := e.pool.Exec(ctx, `INSERT INTO users (id, phone_e164, full_name) VALUES ($1, '+919800000052', 'Ops Dispatcher')`, opsUserID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1, 'ADMIN')`, opsUserID); err != nil {
		t.Fatal(err)
	}
	mechUserID := uuid.New()
	mechID := uuid.New()
	if _, err := e.pool.Exec(ctx, `INSERT INTO users (id, phone_e164, full_name) VALUES ($1, '+919800000053', 'Raju Mechanic')`, mechUserID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1, 'MECHANIC')`, mechUserID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO mechanics (id, user_id, verification_status) VALUES ($1, $2, 'VERIFIED')`, mechID, mechUserID); err != nil {
		t.Fatal(err)
	}

	ops := newClient(e.base)
	e.requestOTP(t, ops, "+919800000052", "STAFF").must(t, http.StatusAccepted)
	e.verifyOTP(t, ops, "+919800000052", "STAFF", e.latestCode(t, "+919800000052")).must(t, http.StatusOK)

	mech := newClient(e.base)
	e.requestOTP(t, mech, "+919800000053", "MECHANIC").must(t, http.StatusAccepted)
	e.verifyOTP(t, mech, "+919800000053", "MECHANIC", e.latestCode(t, "+919800000053")).must(t, http.StatusOK)

	// 3. Ops lists bookings and assigns mechanic.
	opsItems := ops.get(t, "/v1/ops/bookings").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(opsItems) != 1 {
		t.Fatalf("expected 1 ops booking, got %d", len(opsItems))
	}
	assigned := postWithIdem(t, ops, "/v1/ops/bookings/"+bookingID+"/assign", uuid.New().String(), map[string]any{
		"mechanic_id": mechID.String(),
	}).must(t, http.StatusCreated).obj(t)
	assignmentID := assigned["id"].(string)
	if assigned["status"] != "PENDING_ACCEPTANCE" {
		t.Fatalf("expected PENDING_ACCEPTANCE, got %+v", assigned)
	}

	// 4. Mechanic lists jobs and accepts the assignment.
	jobs := mech.get(t, "/v1/mechanic/jobs").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(jobs) != 1 {
		t.Fatalf("expected 1 mechanic job, got %d", len(jobs))
	}
	accepted := postWithIdem(t, mech, "/v1/mechanic/jobs/"+assignmentID+"/accept", uuid.New().String(), map[string]any{}).
		must(t, http.StatusOK).obj(t)
	if accepted["status"] != "ACCEPTED" {
		t.Fatalf("expected ACCEPTED, got %+v", accepted)
	}

	// 5. Booking stage transitioned to MECHANIC_ASSIGNED.
	updated := cust.get(t, "/v1/me/bookings/"+bookingID).must(t, http.StatusOK).obj(t)
	if updated["stage"] != "MECHANIC_ASSIGNED" {
		t.Fatalf("expected stage=MECHANIC_ASSIGNED, got %+v", updated)
	}
}
