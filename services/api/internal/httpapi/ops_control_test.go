package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestOpsControlDashboardZonesAuditAndBookingTimeline(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := context.Background()

	// 1. Provision STAFF user and verify dashboard, zones, and audit-log endpoints.
	opsUserID := uuid.New()
	if _, err := e.pool.Exec(ctx, `INSERT INTO users (id, phone_e164, full_name) VALUES ($1, '+919800000091', 'Ops Admin')`, opsUserID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1, 'ADMIN')`, opsUserID); err != nil {
		t.Fatal(err)
	}
	staff := newClient(e.base)
	e.requestOTP(t, staff, "+919800000091", "STAFF").must(t, http.StatusAccepted)
	e.verifyOTP(t, staff, "+919800000091", "STAFF", e.latestCode(t, "+919800000091")).must(t, http.StatusOK)

	dash := staff.get(t, "/v1/ops/dashboard").must(t, http.StatusOK).obj(t)
	if dash["zones_active"].(float64) < 1 {
		t.Fatalf("expected at least 1 active zone, got %+v", dash)
	}

	zones := staff.get(t, "/v1/ops/zones").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(zones) < 1 {
		t.Fatalf("expected seeded zones, got %d", len(zones))
	}

	audit := staff.get(t, "/v1/ops/audit-log").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(audit) < 1 {
		t.Fatalf("expected audit log entries from login, got %d", len(audit))
	}

	// 2. Customer creates a booking and reads its timeline; another customer gets 404 (IDOR).
	c1 := e.login(t, "+919800000092")
	c2 := e.login(t, "+919800000093")
	veh := c1.post(t, "/v1/me/vehicles", map[string]any{
		"model_id":            modelBrezza,
		"registration_number": "KA01TL9001",
		"fuel_type":           "PETROL",
		"transmission":        "MANUAL",
	}).must(t, http.StatusCreated).obj(t)
	addr := c1.post(t, "/v1/me/addresses", addrBody(nil)).must(t, http.StatusCreated).obj(t)

	ist := time.FixedZone("IST", 5*3600+30*60)
	d := time.Now().In(ist).AddDate(0, 0, 3)
	slotStart := time.Date(d.Year(), d.Month(), d.Day(), 15, 0, 0, 0, ist)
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

	tl := c1.get(t, "/v1/me/bookings/"+bookingID+"/timeline").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(tl) < 1 {
		t.Fatalf("expected at least 1 timeline event, got %d", len(tl))
	}
	c2.get(t, "/v1/me/bookings/"+bookingID+"/timeline").must(t, http.StatusNotFound)
}
