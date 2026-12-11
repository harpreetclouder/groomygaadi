package httpapi_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestMechanicRosterVerifyAndAvailability(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := context.Background()

	opsUserID := uuid.New()
	if _, err := e.pool.Exec(ctx, `INSERT INTO users (id, phone_e164, full_name) VALUES ($1, '+919800000081', 'Ops Lead')`, opsUserID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1, 'ADMIN')`, opsUserID); err != nil {
		t.Fatal(err)
	}
	mechUserID := uuid.New()
	if _, err := e.pool.Exec(ctx, `INSERT INTO users (id, phone_e164, full_name) VALUES ($1, '+919800000082', 'Arun Mechanic')`, mechUserID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1, 'MECHANIC')`, mechUserID); err != nil {
		t.Fatal(err)
	}

	staff := newClient(e.base)
	e.requestOTP(t, staff, "+919800000081", "STAFF").must(t, http.StatusAccepted)
	e.verifyOTP(t, staff, "+919800000081", "STAFF", e.latestCode(t, "+919800000081")).must(t, http.StatusOK)

	mech := newClient(e.base)
	e.requestOTP(t, mech, "+919800000082", "MECHANIC").must(t, http.StatusAccepted)
	e.verifyOTP(t, mech, "+919800000082", "MECHANIC", e.latestCode(t, "+919800000082")).must(t, http.StatusOK)

	// 1. Ops creates mechanic profile and verifies them.
	created := staff.post(t, "/v1/ops/mechanics", map[string]any{
		"user_id":       mechUserID.String(),
		"employee_code": "GG-MECH-082",
	}).must(t, http.StatusCreated).obj(t)

	verified := staff.post(t, "/v1/ops/mechanics/"+created["id"].(string)+"/verify", map[string]any{
		"status": "VERIFIED",
	}).must(t, http.StatusOK).obj(t)
	if verified["verification_status"] != "VERIFIED" {
		t.Fatalf("expected VERIFIED, got %+v", verified)
	}

	list := staff.get(t, "/v1/ops/mechanics").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(list) != 1 {
		t.Fatalf("expected 1 mechanic in ops roster, got %d", len(list))
	}

	// 2. Mechanic checks self profile and toggles availability to AVAILABLE.
	me := mech.get(t, "/v1/mechanic/me").must(t, http.StatusOK).obj(t)
	if me["availability"] != "OFFLINE" {
		t.Fatalf("expected OFFLINE initially, got %+v", me)
	}

	avail := putJSON(t, mech, "/v1/mechanic/me/availability", map[string]any{
		"availability": "AVAILABLE",
	}).must(t, http.StatusOK).obj(t)
	if avail["availability"] != "AVAILABLE" {
		t.Fatalf("expected AVAILABLE, got %+v", avail)
	}
}
