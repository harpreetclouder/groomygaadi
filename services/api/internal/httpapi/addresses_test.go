package httpapi_test

import (
	"fmt"
	"math"
	"net/http"
	"testing"
)

// near compares a JSON number with a wanted coordinate, tolerating float representation.
func near(got any, want float64) bool {
	f, ok := got.(float64)
	return ok && math.Abs(f-want) < 1e-9
}

func addrBody(overrides map[string]any) map[string]any {
	b := map[string]any{
		"label":    "Home",
		"line1":    "12th Cross, JP Nagar 6th Phase",
		"pincode":  "560078",
		"location": map[string]any{"lat": 12.9063, "lng": 77.5857},
	}
	for k, v := range overrides {
		b[k] = v
	}
	return b
}

func listItems(t *testing.T, c *client) []map[string]any {
	t.Helper()
	raw := c.get(t, "/v1/me/addresses").must(t, http.StatusOK).obj(t)["items"].([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, it := range raw {
		out = append(out, it.(map[string]any))
	}
	return out
}

func TestAddressDefaultsOwnershipVersioningAndValidation(t *testing.T) {
	t.Parallel()
	e := setup(t)
	a := e.login(t, "+919800000021")
	b := e.login(t, "+919800000022")

	// Unauthenticated callers get 401, never a list.
	newClient(e.base).get(t, "/v1/me/addresses").mustProblem(t, http.StatusUnauthorized, "UNAUTHENTICATED")

	// The first address becomes the default; geocode source defaults to DEVICE_GPS.
	first := a.post(t, "/v1/me/addresses", addrBody(map[string]any{
		"location_accuracy_m": 18, "access_notes": "Gate code 4411, park on the left",
	})).must(t, http.StatusCreated).obj(t)
	firstID, _ := first["id"].(string)
	if first["is_default"] != true || first["geocode_source"] != "DEVICE_GPS" || first["version"] != float64(1) {
		t.Fatalf("first address = %v", first)
	}
	if loc, _ := first["location"].(map[string]any); !near(loc["lat"], 12.9063) || !near(loc["lng"], 77.5857) {
		t.Fatalf("pin did not round-trip: %v", first["location"])
	}

	// A new address flagged as default takes over; the old default is demoted.
	second := a.post(t, "/v1/me/addresses", addrBody(map[string]any{
		"label": "Office", "line1": "Koramangala 5th Block", "pincode": "560095",
		"location":       map[string]any{"lat": 12.9352, "lng": 77.6245},
		"geocode_source": "PIN_DROP", "is_default": true,
	})).must(t, http.StatusCreated).obj(t)
	secondID, _ := second["id"].(string)
	if second["is_default"] != true || second["geocode_source"] != "PIN_DROP" {
		t.Fatalf("second address = %v", second)
	}
	items := listItems(t, a)
	if len(items) != 2 || items[0]["id"] != secondID || items[1]["is_default"] != false {
		t.Fatalf("list order/default wrong: %v", items)
	}
	if n := e.count(t, `
		SELECT count(*) FROM customer_addresses ca
		JOIN customers c ON c.id = ca.customer_id JOIN users u ON u.id = c.user_id
		WHERE u.phone_e164 = '+919800000021' AND ca.is_default AND ca.archived_at IS NULL`); n != 1 {
		t.Fatalf("defaults in database = %d, want 1", n)
	}

	// Validation: each case is rejected with VALIDATION_FAILED and nothing is stored.
	rejected := map[string]map[string]any{
		"pincode starting with 0": addrBody(map[string]any{"pincode": "012345"}),
		"latitude out of range":   addrBody(map[string]any{"location": map[string]any{"lat": 91, "lng": 77}}),
		"zero coordinates":        addrBody(map[string]any{"location": map[string]any{"lat": 0, "lng": 0}}),
		"unknown geocode source":  addrBody(map[string]any{"geocode_source": "GEOCODER"}),
		"empty label":             addrBody(map[string]any{"label": "   "}),
		"unknown field":           addrBody(map[string]any{"owner": "someone-else"}),
		"missing location":        {"label": "Home", "line1": "x", "pincode": "560078"},
	}
	for name, body := range rejected {
		if res := a.post(t, "/v1/me/addresses", body); res.status != http.StatusBadRequest || res.code() != "VALIDATION_FAILED" {
			t.Fatalf("%s: status=%d code=%q body=%s", name, res.status, res.code(), res.body)
		}
	}
	if len(listItems(t, a)) != 2 {
		t.Fatal("rejected creates must not store addresses")
	}

	// Another customer cannot read, edit or archive these addresses: NOT_FOUND, never FORBIDDEN.
	b.patch(t, "/v1/me/addresses/"+firstID, map[string]any{"version": 1, "label": "Hacked"}).mustProblem(t, http.StatusNotFound, "NOT_FOUND")
	b.del(t, "/v1/me/addresses/"+firstID).mustProblem(t, http.StatusNotFound, "NOT_FOUND")
	if got := listItems(t, b); len(got) != 0 {
		t.Fatalf("other customer sees %d addresses", len(got))
	}

	// Optimistic concurrency: a stale version is rejected.
	a.patch(t, "/v1/me/addresses/"+firstID, map[string]any{"version": 0, "label": "Home 2"}).mustProblem(t, http.StatusConflict, "VERSION_CONFLICT")

	// The default cannot be unset directly; the customer promotes another address instead.
	a.patch(t, "/v1/me/addresses/"+secondID, map[string]any{"version": 1, "is_default": false}).
		mustProblem(t, http.StatusBadRequest, "VALIDATION_FAILED")

	// Creating the second default already demoted the first (version 1 -> 2). Promoting the first back (version 2 -> 3)
	// demotes the second, which bumps its version, so a stale copy of the second now conflicts.
	promoted := a.patch(t, "/v1/me/addresses/"+firstID, map[string]any{"version": 2, "label": "Home", "is_default": true}).
		must(t, http.StatusOK).obj(t)
	if promoted["is_default"] != true || promoted["version"] != float64(3) {
		t.Fatalf("promoted = %v", promoted)
	}
	a.patch(t, "/v1/me/addresses/"+secondID, map[string]any{"version": 1, "label": "Office"}).
		mustProblem(t, http.StatusConflict, "VERSION_CONFLICT")

	// Moving the pin resets device accuracy unless a new accuracy is sent.
	moved := a.patch(t, "/v1/me/addresses/"+firstID, map[string]any{
		"version": 3, "location": map[string]any{"lat": 12.91, "lng": 77.58},
	}).must(t, http.StatusOK).obj(t)
	if moved["location_accuracy_m"] != nil || moved["version"] != float64(4) {
		t.Fatalf("moved = %v", moved)
	}

	// Archiving the default promotes the newest remaining address. The archived row disappears from the list.
	a.del(t, "/v1/me/addresses/"+firstID).must(t, http.StatusNoContent)
	items = listItems(t, a)
	if len(items) != 1 || items[0]["id"] != secondID || items[0]["is_default"] != true {
		t.Fatalf("after archiving default: %v", items)
	}
	third := a.post(t, "/v1/me/addresses", addrBody(map[string]any{
		"label": "Parents", "line1": "Hosur Road Layout", "pincode": "560068",
	})).must(t, http.StatusCreated).obj(t)
	if third["is_default"] != false {
		t.Fatalf("third address = %v", third)
	}
}

func TestAddressLimitIsEnforced(t *testing.T) {
	t.Parallel()
	e := setup(t)
	a := e.login(t, "+919800000023")
	for i := 0; i < 10; i++ {
		a.post(t, "/v1/me/addresses", addrBody(map[string]any{"label": fmt.Sprintf("Place %d", i)})).
			must(t, http.StatusCreated)
	}
	a.post(t, "/v1/me/addresses", addrBody(map[string]any{"label": "One too many"})).
		mustProblem(t, http.StatusBadRequest, "VALIDATION_FAILED")
	if got := listItems(t, a); len(got) != 10 {
		t.Fatalf("stored %d addresses, want 10", len(got))
	}
}
