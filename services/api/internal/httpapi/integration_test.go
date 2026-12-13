package httpapi_test

// Integration tests run the real router against a freshly migrated Postgres database per test.
// They need TEST_DATABASE_URL (see .env.example) and fail loudly when it is missing.

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/addresses"
	"github.com/groomygaadi/api/internal/bookings"
	"github.com/groomygaadi/api/internal/catalog"
	"github.com/groomygaadi/api/internal/customers"
	"github.com/groomygaadi/api/internal/dispatch"
	"github.com/groomygaadi/api/internal/httpapi"
	"github.com/groomygaadi/api/internal/identity"
	"github.com/groomygaadi/api/internal/launch"
	"github.com/groomygaadi/api/internal/mechanics"
	"github.com/groomygaadi/api/internal/notifications"
	"github.com/groomygaadi/api/internal/platform/db"
	"github.com/groomygaadi/api/internal/platform/idempotency"
	"github.com/groomygaadi/api/internal/providers/sandbox"
	"github.com/groomygaadi/api/internal/reviews"
	"github.com/groomygaadi/api/internal/serviceability"
	"github.com/groomygaadi/api/internal/slots"
	"github.com/groomygaadi/api/internal/tracking"
	"github.com/groomygaadi/api/internal/vehicles"
)

const (
	testOrigin   = "http://localhost:3000"
	modelBrezza  = "01960000-0000-7000-8000-000000000504" // Maruti Brezza, SUV
	modelCreta   = "01960000-0000-7000-8000-000000000507" // Hyundai Creta, SUV
	serviceBasic = "01960000-0000-7000-8000-000000000201" // Basic periodic service (has SUV rule)
)

type env struct {
	base string
	pool *pgxpool.Pool
}

func setup(t *testing.T) *env {
	t.Helper()
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		t.Fatal("TEST_DATABASE_URL is required (see .env.example). Integration tests must not be skipped.")
	}
	ctx := context.Background()

	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		t.Fatal(err)
	}
	name := "gg_test_" + hex.EncodeToString(buf)

	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect admin: %v", err)
	}
	t.Cleanup(func() { _ = admin.Close(context.Background()) })
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create test database: %v", err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
	})

	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	dbURL := u.String()
	if err := db.Migrate(ctx, dbURL); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := db.Connect(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}
	t.Cleanup(pool.Close)

	otp, err := sandbox.NewOTPSender("test", pool)
	if err != nil {
		t.Fatal(err)
	}
	notify := notifications.NewService(pool)
	handler := httpapi.NewRouter(httpapi.Deps{
		Pool:           pool,
		Identity:       identity.NewService(pool, []byte("test-pepper-0123456789abcdef0123456789"), otp),
		Customers:      customers.NewService(pool),
		Vehicles:       vehicles.NewService(pool),
		Addresses:      addresses.NewService(pool),
		Catalog:        catalog.NewService(pool),
		Serviceability: serviceability.NewService(pool),
		Slots:          slots.NewService(pool),
		Bookings:       bookings.NewService(pool, slots.NewService(pool)),
		Dispatch:       dispatch.NewService(pool),
		Mechanics:      mechanics.NewService(pool),
		Notifications:  notify,
		Launch:         launch.NewService(pool, notify),
		Reviews:        reviews.NewService(pool),
		Tracking:       tracking.NewService(pool),
		Idempotency:    idempotency.NewStore(pool),
		CookieSecure:   false,
	}, []string{testOrigin}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return &env{base: srv.URL, pool: pool}
}

type resp struct {
	status int
	body   []byte
	header http.Header
}

func (r resp) code() string {
	var p struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(r.body, &p)
	return p.Code
}

func (r resp) obj(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(r.body, &m); err != nil {
		t.Fatalf("decode json: %v; body=%s", err, r.body)
	}
	return m
}

func (r resp) must(t *testing.T, status int) resp {
	t.Helper()
	if r.status != status {
		t.Fatalf("status = %d, want %d; body=%s", r.status, status, r.body)
	}
	return r
}

func (r resp) mustProblem(t *testing.T, status int, code string) resp {
	t.Helper()
	r.must(t, status)
	if got := r.code(); got != code {
		t.Fatalf("code = %q, want %q; body=%s", got, code, r.body)
	}
	if ct := r.header.Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
		t.Fatalf("content-type = %q, want application/problem+json", ct)
	}
	return r
}

type client struct {
	base string
	hc   *http.Client
}

func newClient(base string) *client {
	jar, _ := cookiejar.New(nil)
	return &client{base: base, hc: &http.Client{Jar: jar}}
}

func (c *client) do(t *testing.T, method, path string, body any, origin string) resp {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.base+path, rd)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	res, err := c.hc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return resp{status: res.StatusCode, body: b, header: res.Header}
}

func (c *client) get(t *testing.T, path string) resp {
	return c.do(t, http.MethodGet, path, nil, "")
}

func (c *client) post(t *testing.T, path string, body any) resp {
	return c.do(t, http.MethodPost, path, body, testOrigin)
}

func (c *client) patch(t *testing.T, path string, body any) resp {
	return c.do(t, http.MethodPatch, path, body, testOrigin)
}

func (c *client) del(t *testing.T, path string) resp {
	return c.do(t, http.MethodDelete, path, nil, testOrigin)
}

func (e *env) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

func (e *env) latestCode(t *testing.T, phone string) string {
	t.Helper()
	var code string
	if err := e.pool.QueryRow(context.Background(),
		`SELECT payload->>'code' FROM sandbox_outbox WHERE recipient = $1 ORDER BY created_at DESC LIMIT 1`,
		phone).Scan(&code); err != nil {
		t.Fatalf("no sandbox code for %s: %v", phone, err)
	}
	return code
}

func (e *env) requestOTP(t *testing.T, c *client, phone, audience string) resp {
	t.Helper()
	return c.post(t, "/v1/auth/otp/request", map[string]any{"phone_e164": phone, "audience": audience})
}

func (e *env) verifyOTP(t *testing.T, c *client, phone, audience, code string) resp {
	t.Helper()
	return c.post(t, "/v1/auth/otp/verify", map[string]any{
		"phone_e164": phone, "audience": audience, "code": code, "device_label": "test-device",
	})
}

// login completes a full customer OTP login and returns a client holding the gg_session cookie.
func (e *env) login(t *testing.T, phone string) *client {
	t.Helper()
	c := newClient(e.base)
	e.requestOTP(t, c, phone, "CUSTOMER").must(t, http.StatusAccepted)
	e.verifyOTP(t, c, phone, "CUSTOMER", e.latestCode(t, phone)).must(t, http.StatusOK)
	return c
}

func TestCustomerLoginProfileAndLogout(t *testing.T) {
	t.Parallel()
	e := setup(t)
	const phone = "+919800000001"
	c := newClient(e.base)

	e.requestOTP(t, c, phone, "CUSTOMER").must(t, http.StatusAccepted)
	verify := e.verifyOTP(t, c, phone, "CUSTOMER", e.latestCode(t, phone)).must(t, http.StatusOK)
	if got := verify.obj(t)["phone_e164"]; got != phone {
		t.Fatalf("phone = %v", got)
	}
	setCookie := strings.Join(verify.header.Values("Set-Cookie"), "\n")
	for _, want := range []string{"gg_session=", "HttpOnly", "SameSite=Lax", "Path=/"} {
		if !strings.Contains(setCookie, want) {
			t.Fatalf("Set-Cookie %q missing %q", setCookie, want)
		}
	}

	profile := c.get(t, "/v1/me/profile").must(t, http.StatusOK)
	roles, _ := profile.obj(t)["roles"].([]any)
	if len(roles) != 1 || roles[0] != "CUSTOMER" {
		t.Fatalf("roles = %v, want [CUSTOMER]", roles)
	}

	c.post(t, "/v1/auth/logout", map[string]any{}).must(t, http.StatusNoContent)
	c.get(t, "/v1/me/profile").mustProblem(t, http.StatusUnauthorized, "UNAUTHENTICATED")
}

func TestWrongCodesLockChallengeAndIssueNoSession(t *testing.T) {
	t.Parallel()
	e := setup(t)
	const phone = "+919800000002"
	c := newClient(e.base)
	e.requestOTP(t, c, phone, "CUSTOMER").must(t, http.StatusAccepted)

	correct, err := strconv.Atoi(e.latestCode(t, phone))
	if err != nil {
		t.Fatal(err)
	}
	wrong := fmt.Sprintf("%06d", (correct+1)%1000000)

	for i := 1; i <= 4; i++ {
		e.verifyOTP(t, c, phone, "CUSTOMER", wrong).mustProblem(t, http.StatusUnauthorized, "OTP_INVALID")
	}
	fifth := e.verifyOTP(t, c, phone, "CUSTOMER", wrong).mustProblem(t, http.StatusTooManyRequests, "OTP_LOCKED")
	if fifth.header.Get("Retry-After") == "" {
		t.Fatal("OTP_LOCKED must send Retry-After")
	}
	// The locked challenge stays locked even with the correct code.
	e.verifyOTP(t, c, phone, "CUSTOMER", fmt.Sprintf("%06d", correct)).mustProblem(t, http.StatusTooManyRequests, "OTP_LOCKED")

	if n := e.count(t, `SELECT count(*) FROM sessions`); n != 0 {
		t.Fatalf("sessions after lockout = %d, want 0", n)
	}
}

func TestResendCooldownAndPhoneRateLimit(t *testing.T) {
	t.Parallel()
	e := setup(t)
	const phone = "+919800000003"
	c := newClient(e.base)

	for i := 0; i < 2; i++ {
		r := e.requestOTP(t, c, phone, "CUSTOMER").must(t, http.StatusAccepted)
		if got := r.obj(t)["resend_after_seconds"]; got != float64(30) {
			t.Fatalf("resend_after_seconds = %v, want 30", got)
		}
	}
	if n := e.count(t, `SELECT count(*) FROM sandbox_outbox WHERE recipient = $1`, phone); n != 1 {
		t.Fatalf("codes sent inside cooldown = %d, want 1", n)
	}

	// Limit is 5 requests per phone per hour; the sixth is refused before any eligibility check.
	for i := 3; i <= 5; i++ {
		e.requestOTP(t, c, phone, "CUSTOMER").must(t, http.StatusAccepted)
	}
	e.requestOTP(t, c, phone, "CUSTOMER").mustProblem(t, http.StatusTooManyRequests, "RATE_LIMITED")
}

func TestGenericResponseAndStaffNumbersNeverReceiveCodes(t *testing.T) {
	t.Parallel()
	e := setup(t)
	const staffPhone = "+919800000004"
	const unknownPhone = "+919800000005"

	// Admin-created staff account (ADR-011): no self-registration path exists for STAFF or MECHANIC.
	var staffID string
	if err := e.pool.QueryRow(context.Background(),
		`INSERT INTO users (id, phone_e164) VALUES (gen_random_uuid(), $1) RETURNING id::text`, staffPhone,
	).Scan(&staffID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(context.Background(),
		`INSERT INTO user_roles (user_id, role) VALUES ($1, 'ADMIN')`, staffID); err != nil {
		t.Fatal(err)
	}

	c := newClient(e.base)
	e.requestOTP(t, c, unknownPhone, "STAFF").must(t, http.StatusAccepted)
	e.requestOTP(t, c, staffPhone, "CUSTOMER").must(t, http.StatusAccepted)
	e.requestOTP(t, c, staffPhone, "MECHANIC").must(t, http.StatusAccepted)
	if n := e.count(t, `SELECT count(*) FROM sandbox_outbox`); n != 0 {
		t.Fatalf("codes sent to ineligible numbers = %d, want 0", n)
	}
	if n := e.count(t, `SELECT count(*) FROM users WHERE phone_e164 = $1`, unknownPhone); n != 0 {
		t.Fatalf("unknown staff number was self-registered")
	}

	staff := newClient(e.base)
	e.requestOTP(t, staff, staffPhone, "STAFF").must(t, http.StatusAccepted)
	e.verifyOTP(t, staff, staffPhone, "STAFF", e.latestCode(t, staffPhone)).must(t, http.StatusOK)

	// A staff session must not open customer routes (audience binding).
	staff.get(t, "/v1/me/profile").mustProblem(t, http.StatusUnauthorized, "UNAUTHENTICATED")
	sessions := staff.get(t, "/v1/auth/sessions").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(sessions) != 1 || sessions[0].(map[string]any)["audience"] != "STAFF" {
		t.Fatalf("staff sessions = %v", sessions)
	}
}

func TestOriginCheckBlocksCrossSitePosts(t *testing.T) {
	t.Parallel()
	e := setup(t)
	c := newClient(e.base)
	body := map[string]any{"phone_e164": "+919800000006", "audience": "CUSTOMER"}

	c.do(t, http.MethodPost, "/v1/auth/otp/request", body, "").mustProblem(t, http.StatusForbidden, "FORBIDDEN")
	c.do(t, http.MethodPost, "/v1/auth/otp/request", body, "https://evil.example").mustProblem(t, http.StatusForbidden, "FORBIDDEN")
	c.do(t, http.MethodPost, "/v1/auth/otp/request", map[string]any{"phone_e164": "not-a-phone", "audience": "CUSTOMER"}, testOrigin).
		mustProblem(t, http.StatusBadRequest, "VALIDATION_FAILED")
	if n := e.count(t, `SELECT count(*) FROM otp_rate_counters WHERE scope = 'PHONE_REQUEST'`); n != 0 {
		t.Fatalf("forbidden requests must not spend rate limits; counters = %d", n)
	}
}

func TestVehicleOwnershipVersioningAndDuplicates(t *testing.T) {
	t.Parallel()
	e := setup(t)
	a := e.login(t, "+919800000007")
	b := e.login(t, "+919800000008")

	created := a.post(t, "/v1/me/vehicles", map[string]any{
		"model_id": modelBrezza, "registration_number": "ka 01 ab 1234", "fuel_type": "PETROL",
		"transmission": "MANUAL", "colour": "White", "nickname": "Office",
	}).must(t, http.StatusCreated).obj(t)
	vid, _ := created["id"].(string)
	if created["segment"] != "SUV" || created["make_name"] != "Maruti Suzuki" || created["version"] != float64(1) {
		t.Fatalf("created vehicle = %v", created)
	}

	// Same registration with different spacing and case is a duplicate on the same account.
	a.post(t, "/v1/me/vehicles", map[string]any{
		"model_id": modelBrezza, "registration_number": "KA01AB1234", "fuel_type": "PETROL", "transmission": "MANUAL",
	}).mustProblem(t, http.StatusConflict, "ALREADY_EXISTS")

	// Another customer cannot see, edit or archive the vehicle: NOT_FOUND, never FORBIDDEN (no IDOR probing).
	b.patch(t, "/v1/me/vehicles/"+vid, map[string]any{"version": 1, "colour": "Red"}).mustProblem(t, http.StatusNotFound, "NOT_FOUND")
	b.del(t, "/v1/me/vehicles/"+vid).mustProblem(t, http.StatusNotFound, "NOT_FOUND")
	if items := b.get(t, "/v1/me/vehicles").must(t, http.StatusOK).obj(t)["items"].([]any); len(items) != 0 {
		t.Fatalf("other customer sees %d vehicles", len(items))
	}

	a.patch(t, "/v1/me/vehicles/"+vid, map[string]any{"version": 0, "colour": "Red"}).mustProblem(t, http.StatusConflict, "VERSION_CONFLICT")
	a.patch(t, "/v1/me/vehicles/"+vid, map[string]any{"version": 1, "owner": "x"}).mustProblem(t, http.StatusBadRequest, "VALIDATION_FAILED")
	a.patch(t, "/v1/me/vehicles/"+vid, map[string]any{"version": 1, "transmission": nil}).mustProblem(t, http.StatusBadRequest, "VALIDATION_FAILED")

	updated := a.patch(t, "/v1/me/vehicles/"+vid, map[string]any{"version": 1, "odometer_km": 45000}).must(t, http.StatusOK).obj(t)
	if updated["version"] != float64(2) || updated["odometer_km"] != float64(45000) || updated["colour"] != "White" {
		t.Fatalf("updated vehicle = %v", updated)
	}

	a.del(t, "/v1/me/vehicles/"+vid).must(t, http.StatusNoContent)
	if items := a.get(t, "/v1/me/vehicles").must(t, http.StatusOK).obj(t)["items"].([]any); len(items) != 0 {
		t.Fatalf("archived vehicle still listed: %v", items)
	}
	// Archiving frees the registration for re-adding (partial unique index on active rows only).
	a.post(t, "/v1/me/vehicles", map[string]any{
		"model_id": modelBrezza, "registration_number": "KA01AB1234", "fuel_type": "PETROL", "transmission": "MANUAL",
	}).must(t, http.StatusCreated)
}

func TestSessionListAndRevocation(t *testing.T) {
	t.Parallel()
	e := setup(t)
	const phone = "+919800000009"
	first := e.login(t, phone)
	second := e.login(t, phone)

	items := first.get(t, "/v1/auth/sessions").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("sessions = %d, want 2", len(items))
	}
	var otherID string
	currentCount := 0
	for _, it := range items {
		s := it.(map[string]any)
		if s["is_current"] == true {
			currentCount++
		} else {
			otherID, _ = s["id"].(string)
		}
	}
	if currentCount != 1 || otherID == "" {
		t.Fatalf("expected exactly one current session, got %d", currentCount)
	}

	first.del(t, "/v1/auth/sessions/"+otherID).must(t, http.StatusNoContent)
	second.get(t, "/v1/me/profile").mustProblem(t, http.StatusUnauthorized, "UNAUTHENTICATED")
	first.get(t, "/v1/me/profile").must(t, http.StatusOK)

	first.del(t, "/v1/auth/sessions/01960000-0000-7000-8000-00000000dead").mustProblem(t, http.StatusNotFound, "NOT_FOUND")
	first.post(t, "/v1/auth/sessions/revoke-others", map[string]any{}).must(t, http.StatusNoContent)
	first.get(t, "/v1/me/profile").must(t, http.StatusOK)
}

func TestProfileUpdateValidationAndEmailUniqueness(t *testing.T) {
	t.Parallel()
	e := setup(t)
	a := e.login(t, "+919800000010")
	b := e.login(t, "+919800000011")

	a.patch(t, "/v1/me/profile", map[string]any{"email": "a@example.com"}).must(t, http.StatusOK)
	b.patch(t, "/v1/me/profile", map[string]any{"email": "a@example.com"}).mustProblem(t, http.StatusConflict, "ALREADY_EXISTS")
	b.patch(t, "/v1/me/profile", map[string]any{"full_name": "   "}).mustProblem(t, http.StatusBadRequest, "VALIDATION_FAILED")
	b.patch(t, "/v1/me/profile", map[string]any{"phone_e164": "+15550000000"}).mustProblem(t, http.StatusBadRequest, "VALIDATION_FAILED")

	cleared := a.patch(t, "/v1/me/profile", map[string]any{"email": nil}).must(t, http.StatusOK).obj(t)
	if cleared["email"] != nil {
		t.Fatalf("email after clearing = %v", cleared["email"])
	}
}

func TestPublicCatalogueAndSegmentPricing(t *testing.T) {
	t.Parallel()
	e := setup(t)
	anon := newClient(e.base)

	cats := anon.get(t, "/v1/public/categories").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(cats) != 12 {
		t.Fatalf("categories = %d, want 12", len(cats))
	}
	services := anon.get(t, "/v1/public/services").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(services) != 14 {
		t.Fatalf("services = %d, want 14", len(services))
	}

	base := anon.get(t, "/v1/public/services/"+serviceBasic).must(t, http.StatusOK).obj(t)
	if base["starting_price_paise"] != float64(149900) {
		t.Fatalf("generic price = %v, want 149900", base["starting_price_paise"])
	}
	suv := anon.get(t, "/v1/public/services/"+serviceBasic+"?vehicle_model_id="+modelCreta).must(t, http.StatusOK).obj(t)
	if suv["starting_price_paise"] != float64(169900) {
		t.Fatalf("SUV price = %v, want 169900", suv["starting_price_paise"])
	}
	if base["warranty_days"] != float64(30) {
		t.Fatalf("warranty_days = %v, want 30", base["warranty_days"])
	}

	makes := anon.get(t, "/v1/public/vehicle-makes").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(makes) != 7 {
		t.Fatalf("makes = %d, want 7", len(makes))
	}
	models := anon.get(t, "/v1/public/vehicle-makes/01960000-0000-7000-8000-000000000401/models").must(t, http.StatusOK).obj(t)["items"].([]any)
	if len(models) != 4 {
		t.Fatalf("Maruti models = %d, want 4", len(models))
	}

	anon.get(t, "/v1/public/services/01960000-0000-7000-8000-00000000dead").mustProblem(t, http.StatusNotFound, "NOT_FOUND")
	anon.get(t, "/v1/public/services?zone_id="+serviceBasic).mustProblem(t, http.StatusBadRequest, "VALIDATION_FAILED")
}
