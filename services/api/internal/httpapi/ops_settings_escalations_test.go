package httpapi_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestOpsSettingsAndEscalationsLifecycle(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := context.Background()

	opsUserID := uuid.New()
	if _, err := e.pool.Exec(ctx, `INSERT INTO users (id, phone_e164, full_name) VALUES ($1, '+919800000095', 'Ops Manager')`, opsUserID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1, 'ADMIN')`, opsUserID); err != nil {
		t.Fatal(err)
	}
	staff := newClient(e.base)
	e.requestOTP(t, staff, "+919800000095", "STAFF").must(t, http.StatusAccepted)
	e.verifyOTP(t, staff, "+919800000095", "STAFF", e.latestCode(t, "+919800000095")).must(t, http.StatusOK)

	// 1. Upsert and read app_settings.
	putJSON(t, staff, "/v1/ops/settings", map[string]any{
		"key":         "booking.hold_ttl_minutes",
		"value":       10,
		"description": "Booking hold expiration in minutes",
	}).must(t, http.StatusOK)

	settings := staff.get(t, "/v1/ops/settings").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(settings) < 1 {
		t.Fatalf("expected at least 1 setting, got %d", len(settings))
	}

	// 2. Seed an OPEN escalation, list it, ack it, then resolve it.
	escID := uuid.New()
	if _, err := e.pool.Exec(ctx, `
		INSERT INTO escalations (id, type, status, dedupe_key)
		VALUES ($1, 'NO_MECHANIC', 'OPEN', $2)
	`, escID, "test:"+escID.String()); err != nil {
		t.Fatal(err)
	}

	escs := staff.get(t, "/v1/ops/escalations").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(escs) != 1 {
		t.Fatalf("expected 1 escalation, got %d", len(escs))
	}

	ack := staff.post(t, "/v1/ops/escalations/"+escID.String()+"/acknowledge", map[string]any{}).must(t, http.StatusOK).obj(t)
	if ack["status"] != "ACKNOWLEDGED" {
		t.Fatalf("expected ACKNOWLEDGED, got %+v", ack)
	}

	res := staff.post(t, "/v1/ops/escalations/"+escID.String()+"/resolve", map[string]any{}).must(t, http.StatusOK).obj(t)
	if res["status"] != "RESOLVED" {
		t.Fatalf("expected RESOLVED, got %+v", res)
	}
}
