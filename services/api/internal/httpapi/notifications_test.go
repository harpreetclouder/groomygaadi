package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func putJSON(t *testing.T, c *client, path string, body any) resp {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPut, c.base+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", testOrigin)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.hc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(res.Body)
	return resp{status: res.StatusCode, body: buf.Bytes(), header: res.Header}
}

func TestNotificationsOnBookingAndConsentsLedger(t *testing.T) {
	t.Parallel()
	e := setup(t)
	c := e.login(t, "+919800000061")

	// 1. Update DPDP consent and read back latest state.
	putJSON(t, c, "/v1/me/consents", map[string]any{
		"channel":      "WHATSAPP",
		"purpose":      "TRANSACTIONAL",
		"granted":      true,
		"text_version": "v1",
	}).must(t, http.StatusOK)

	consents := c.get(t, "/v1/me/consents").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(consents) != 1 {
		t.Fatalf("expected 1 consent entry, got %d", len(consents))
	}

	// 2. Confirming a booking automatically dispatches a BOOKING_CONFIRMED notification.
	veh := c.post(t, "/v1/me/vehicles", map[string]any{
		"model_id":            modelBrezza,
		"registration_number": "KA01NT6001",
		"fuel_type":           "PETROL",
		"transmission":        "MANUAL",
	}).must(t, http.StatusCreated).obj(t)
	addr := c.post(t, "/v1/me/addresses", addrBody(nil)).must(t, http.StatusCreated).obj(t)

	ist := time.FixedZone("IST", 5*3600+30*60)
	d := time.Now().In(ist).AddDate(0, 0, 2)
	slotStart := time.Date(d.Year(), d.Month(), d.Day(), 14, 0, 0, 0, ist)
	hold := postWithIdem(t, c, "/v1/me/booking-holds", uuid.New().String(), map[string]any{
		"vehicle_id":  veh["id"],
		"address_id":  addr["id"],
		"zone_id":     zoneSouthBlr,
		"service_ids": []string{serviceBasic},
		"slot_start":  slotStart.Format(time.RFC3339),
		"slot_end":    slotStart.Add(time.Hour).Format(time.RFC3339),
	}).must(t, http.StatusCreated).obj(t)
	postWithIdem(t, c, "/v1/me/bookings", uuid.New().String(), map[string]any{
		"hold_id": hold["id"],
	}).must(t, http.StatusCreated)

	notifs := c.get(t, "/v1/me/notifications").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(notifs) != 1 {
		t.Fatalf("expected 1 notification after booking confirm, got %d", len(notifs))
	}
	first := notifs[0].(map[string]any)
	if first["template_key"] != "BOOKING_CONFIRMED" {
		t.Fatalf("expected BOOKING_CONFIRMED, got %+v", first)
	}
}
