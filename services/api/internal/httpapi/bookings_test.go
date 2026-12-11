package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func postWithIdem(t *testing.T, c *client, path, idemKey string, body any) resp {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, c.base+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", testOrigin)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", idemKey)
	res, err := c.hc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(res.Body)
	return resp{status: res.StatusCode, body: buf.Bytes(), header: res.Header}
}

func TestBookingHoldConfirmListGetCancelAndIdempotency(t *testing.T) {
	t.Parallel()
	e := setup(t)
	a := e.login(t, "+919800000041")
	b := e.login(t, "+919800000042")

	// Create vehicle and address for customer A.
	veh := a.post(t, "/v1/me/vehicles", map[string]any{
		"model_id":            modelBrezza,
		"registration_number": "KA01BK1001",
		"fuel_type":           "PETROL",
		"transmission":        "MANUAL",
	}).must(t, http.StatusCreated).obj(t)
	addr := a.post(t, "/v1/me/addresses", addrBody(nil)).must(t, http.StatusCreated).obj(t)

	// Future IST slot (2 days ahead, 10:00–11:00 IST)
	ist := time.FixedZone("IST", 5*3600+30*60)
	d := time.Now().In(ist).AddDate(0, 0, 2)
	slotStart := time.Date(d.Year(), d.Month(), d.Day(), 10, 0, 0, 0, ist)
	slotEnd := slotStart.Add(time.Hour)

	holdReq := map[string]any{
		"vehicle_id":  veh["id"],
		"address_id":  addr["id"],
		"zone_id":     zoneSouthBlr,
		"service_ids": []string{serviceBasic},
		"slot_start":  slotStart.Format(time.RFC3339),
		"slot_end":    slotEnd.Format(time.RFC3339),
	}
	holdKey := uuid.New().String()
	hold1 := postWithIdem(t, a, "/v1/me/booking-holds", holdKey, holdReq).must(t, http.StatusCreated).obj(t)
	// Replay same Idempotency-Key returns same hold ID
	holdReplay := postWithIdem(t, a, "/v1/me/booking-holds", holdKey, holdReq).must(t, http.StatusCreated).obj(t)
	if hold1["id"] != holdReplay["id"] {
		t.Fatalf("expected idempotent replay hold id %v, got %v", hold1["id"], holdReplay["id"])
	}

	// Confirm booking from hold
	confirmKey := uuid.New().String()
	booking := postWithIdem(t, a, "/v1/me/bookings", confirmKey, map[string]any{
		"hold_id":             hold1["id"],
		"problem_description": "Periodic service",
	}).must(t, http.StatusCreated).obj(t)
	if booking["status"] != "CONFIRMED" || booking["stage"] != "BOOKING_CONFIRMED" {
		t.Fatalf("unexpected booking state: %+v", booking)
	}
	bookingID := booking["id"].(string)

	// Customer A can list and get; customer B gets 404 (IDOR-safe)
	list := a.get(t, "/v1/me/bookings").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(list) != 1 {
		t.Fatalf("expected 1 booking, got %d", len(list))
	}
	a.get(t, "/v1/me/bookings/"+bookingID).must(t, http.StatusOK)
	b.get(t, "/v1/me/bookings/"+bookingID).must(t, http.StatusNotFound)

	// Cancel booking (idempotent)
	cancelKey := uuid.New().String()
	cancelled := postWithIdem(t, a, "/v1/me/bookings/"+bookingID+"/cancel", cancelKey, map[string]any{
		"reason": "Plans changed",
	}).must(t, http.StatusOK).obj(t)
	if cancelled["status"] != "CANCELLED" {
		t.Fatalf("expected CANCELLED, got %+v", cancelled)
	}
}
