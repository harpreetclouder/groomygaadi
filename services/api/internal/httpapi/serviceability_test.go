package httpapi_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/platform/idempotency"
)

func TestServiceabilityAndLaunchLeads(t *testing.T) {
	t.Parallel()
	e := setup(t)
	anon := newClient(e.base)

	// 1. Inside South Bangalore launch zone (BTM/Jayanagar center)
	inside := anon.post(t, "/v1/public/serviceability/check", map[string]any{
		"location": map[string]any{"lat": 12.9165, "lng": 77.6101},
	}).must(t, http.StatusOK).obj(t)
	if inside["serviceable"] != true {
		t.Fatalf("expected serviceable=true, got %+v", inside)
	}
	zone, _ := inside["zone"].(map[string]any)
	if zone == nil || zone["code"] != "BLR-SOUTH-01" {
		t.Fatalf("expected zone BLR-SOUTH-01, got %+v", inside)
	}

	// 2. Outside zone (New Delhi) without pincode -> not serviceable
	outside := anon.post(t, "/v1/public/serviceability/check", map[string]any{
		"location": map[string]any{"lat": 28.6139, "lng": 77.2090},
	}).must(t, http.StatusOK).obj(t)
	if outside["serviceable"] != false {
		t.Fatalf("expected serviceable=false, got %+v", outside)
	}

	// 3. Outside coordinates with South Bangalore pincode fallback -> serviceable
	byPin := anon.post(t, "/v1/public/serviceability/check", map[string]any{
		"location": map[string]any{"lat": 28.6139, "lng": 77.2090},
		"pincode":  "560011",
	}).must(t, http.StatusOK).obj(t)
	if byPin["serviceable"] != true {
		t.Fatalf("expected pincode fallback serviceable=true, got %+v", byPin)
	}

	// 4. Launch lead requires explicit consent
	anon.post(t, "/v1/public/launch-leads", map[string]any{
		"phone_e164":           "+919876543210",
		"pincode":              "110001",
		"consent_granted":      false,
		"consent_text_version": "v1",
	}).must(t, http.StatusBadRequest)

	// 5. Launch lead with consent -> 201 Created
	lead := anon.post(t, "/v1/public/launch-leads", map[string]any{
		"phone_e164":           "+919876543210",
		"pincode":              "110001",
		"location":             map[string]any{"lat": 28.6139, "lng": 77.2090},
		"consent_granted":      true,
		"consent_text_version": "v1",
	}).must(t, http.StatusCreated).obj(t)
	if lead["id"] == "" {
		t.Fatalf("expected non-empty lead id, got %+v", lead)
	}
}

func TestIdempotencyStoreReplayAndConflict(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := context.Background()

	_ = e.login(t, "+919800000031")
	var userID uuid.UUID
	if err := e.pool.QueryRow(ctx, `SELECT id FROM users WHERE phone_e164 = '+919800000031'`).Scan(&userID); err != nil {
		t.Fatalf("lookup user: %v", err)
	}

	store := idempotency.NewStore(e.pool)
	key := uuid.New()
	op := "POST /v1/me/booking-holds"
	body1 := []byte(`{"slot":"09:00"}`)

	// First claim succeeds
	cached, err := store.Begin(ctx, userID, key, op, body1)
	if err != nil || cached != nil {
		t.Fatalf("first begin: cached=%v err=%v", cached, err)
	}
	// Complete stores response
	if err := store.Complete(ctx, userID, key, http.StatusCreated, map[string]string{"id": "hold-1"}, nil, nil); err != nil {
		t.Fatalf("complete: %v", err)
	}
	// Replay with same payload returns cached response
	cached, err = store.Begin(ctx, userID, key, op, body1)
	if err != nil || cached == nil || cached.Status != http.StatusCreated {
		t.Fatalf("replay: cached=%+v err=%v", cached, err)
	}
	// Reuse with different payload returns conflict
	_, err = store.Begin(ctx, userID, key, op, []byte(`{"slot":"10:00"}`))
	if err == nil {
		t.Fatalf("expected conflict error when reusing Idempotency-Key with different body")
	}
}
