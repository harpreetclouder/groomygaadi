// Package testharness provides reusable, isolated PostGIS + HTTP integration test helpers
// for GroomyGaadi backend tests. Each call to NewEnv creates a fresh migrated database and
// httptest server, and cleans everything up automatically via t.Cleanup.
package testharness

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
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

// Seeded fixture IDs from migrations 00002 and 00003.
const (
	CustomerOrigin = "http://localhost:3000"
	MechanicOrigin = "http://localhost:3001"
	OpsOrigin      = "http://localhost:3002"

	ZoneSouthBLR = "01960000-0000-7000-8000-000000000501"
	ModelBrezza  = "01960000-0000-7000-8000-000000000504"
	ModelCreta   = "01960000-0000-7000-8000-000000000507"
	ServiceBasic = "01960000-0000-7000-8000-000000000201"
)

// AllowedOrigins mirrors local development APP_ORIGINS.
var AllowedOrigins = []string{CustomerOrigin, MechanicOrigin, OpsOrigin}

// Env holds an isolated migrated PostGIS database and a running httptest.Server.
type Env struct {
	BaseURL  string
	Pool     *pgxpool.Pool
	DBName   string
	Server   *httptest.Server
	Identity *identity.Service
}

// NewEnv provisions a fresh PostGIS database, runs all goose migrations, starts the full
// API router on httptest.Server, and registers cleanup hooks on t.
func NewEnv(t *testing.T) *Env {
	t.Helper()
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		t.Fatal("TEST_DATABASE_URL is required (see .env.example). Integration tests must not be skipped.")
	}
	ctx := context.Background()

	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		t.Fatalf("random db suffix: %v", err)
	}
	name := "gg_harness_" + hex.EncodeToString(buf)

	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect admin db: %v", err)
	}
	t.Cleanup(func() { _ = admin.Close(context.Background()) })

	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create test database %s: %v", name, err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
	})

	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	u.Path = "/" + name
	dbURL := u.String()

	if err := db.Migrate(ctx, dbURL); err != nil {
		t.Fatalf("migrate %s: %v", name, err)
	}
	pool, err := db.Connect(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect test db %s: %v", name, err)
	}
	t.Cleanup(pool.Close)

	otp, err := sandbox.NewOTPSender("test", pool)
	if err != nil {
		t.Fatalf("sandbox otp sender: %v", err)
	}
	identitySvc := identity.NewService(pool, []byte("test-pepper-0123456789abcdef0123456789"), otp)
	identitySvc.UseOAuth(identity.OAuthConfig{Env: "test", WebOrigin: CustomerOrigin})
	notify := notifications.NewService(pool)
	notify.UseFormInbox("hs125689@gmail.com")

	handler := httpapi.NewRouter(httpapi.Deps{
		Pool:           pool,
		Identity:       identitySvc,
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
	}, AllowedOrigins, slog.New(slog.NewTextHandler(io.Discard, nil)))

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	return &Env{
		BaseURL:  srv.URL,
		Pool:     pool,
		DBName:   name,
		Server:   srv,
		Identity: identitySvc,
	}
}

// AnonClient returns an unauthenticated HTTP client with a fresh cookie jar.
func (e *Env) AnonClient() *Client {
	return NewClient(e.BaseURL, CustomerOrigin)
}

// Count runs a scalar COUNT query against the test database.
func (e *Env) Count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := e.Pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("count query failed: %v", err)
	}
	return n
}

// LatestOTP returns the most recent sandbox OTP code sent to phone.
func (e *Env) LatestOTP(t *testing.T, phone string) string {
	t.Helper()
	var code string
	if err := e.Pool.QueryRow(context.Background(),
		`SELECT payload->>'code' FROM sandbox_outbox WHERE recipient = $1 ORDER BY created_at DESC LIMIT 1`,
		phone).Scan(&code); err != nil {
		t.Fatalf("no sandbox OTP found for %s: %v", phone, err)
	}
	return code
}

// Actor represents an authenticated user (CUSTOMER, STAFF, or MECHANIC) with a cookie-backed Client.
type Actor struct {
	UserID     string
	MechanicID string
	Phone      string
	Audience   string
	Client     *Client
}

// NewCustomer completes a real sandbox OTP login for a customer phone and returns an authenticated Actor.
func (e *Env) NewCustomer(t *testing.T, phone string) *Actor {
	t.Helper()
	c := NewClient(e.BaseURL, CustomerOrigin)
	userID := e.loginWithOTP(t, c, phone, "CUSTOMER")
	return &Actor{
		UserID:   userID,
		Phone:    phone,
		Audience: "CUSTOMER",
		Client:   c,
	}
}

// NewStaff provisions an ADMIN user in the database, completes real STAFF OTP login, and returns an Actor.
func (e *Env) NewStaff(t *testing.T, phone string) *Actor {
	t.Helper()
	ctx := context.Background()
	userID := uuid.New()
	if _, err := e.Pool.Exec(ctx,
		`INSERT INTO users (id, phone_e164, full_name) VALUES ($1, $2, $3)`,
		userID, phone, "Harness Ops Staff",
	); err != nil {
		t.Fatalf("insert staff user: %v", err)
	}
	if _, err := e.Pool.Exec(ctx,
		`INSERT INTO user_roles (user_id, role) VALUES ($1, 'ADMIN')`,
		userID,
	); err != nil {
		t.Fatalf("insert staff role: %v", err)
	}

	c := NewClient(e.BaseURL, OpsOrigin)
	e.loginWithOTP(t, c, phone, "STAFF")
	return &Actor{
		UserID:   userID.String(),
		Phone:    phone,
		Audience: "STAFF",
		Client:   c,
	}
}

// NewMechanic provisions a VERIFIED mechanic user in the database, completes real MECHANIC OTP login,
// and returns an Actor with both UserID and MechanicID populated.
func (e *Env) NewMechanic(t *testing.T, phone string) *Actor {
	t.Helper()
	ctx := context.Background()
	userID := uuid.New()
	mechID := uuid.New()
	if _, err := e.Pool.Exec(ctx,
		`INSERT INTO users (id, phone_e164, full_name) VALUES ($1, $2, $3)`,
		userID, phone, "Harness Field Mechanic",
	); err != nil {
		t.Fatalf("insert mechanic user: %v", err)
	}
	if _, err := e.Pool.Exec(ctx,
		`INSERT INTO user_roles (user_id, role) VALUES ($1, 'MECHANIC')`,
		userID,
	); err != nil {
		t.Fatalf("insert mechanic role: %v", err)
	}
	if _, err := e.Pool.Exec(ctx,
		`INSERT INTO mechanics (id, user_id, verification_status) VALUES ($1, $2, 'VERIFIED')`,
		mechID, userID,
	); err != nil {
		t.Fatalf("insert mechanic row: %v", err)
	}

	c := NewClient(e.BaseURL, MechanicOrigin)
	e.loginWithOTP(t, c, phone, "MECHANIC")
	return &Actor{
		UserID:     userID.String(),
		MechanicID: mechID.String(),
		Phone:      phone,
		Audience:   "MECHANIC",
		Client:     c,
	}
}

func (e *Env) loginWithOTP(t *testing.T, c *Client, phone, audience string) string {
	t.Helper()
	c.Post(t, "/v1/auth/otp/request", map[string]any{
		"phone_e164": phone,
		"audience":   audience,
	}).MustStatus(t, http.StatusAccepted)

	verified := c.Post(t, "/v1/auth/otp/verify", map[string]any{
		"phone_e164":   phone,
		"audience":     audience,
		"code":         e.LatestOTP(t, phone),
		"device_label": "testharness",
	}).MustStatus(t, http.StatusOK).JSON(t)

	if id, ok := verified["user_id"].(string); ok && id != "" {
		return id
	}
	var userID string
	_ = e.Pool.QueryRow(context.Background(), `SELECT id::text FROM users WHERE phone_e164 = $1`, phone).Scan(&userID)
	return userID
}

// Response wraps an HTTP response with test-friendly assertion helpers.
type Response struct {
	Status int
	Body   []byte
	Header http.Header
}

// Code extracts the problem+json "code" field if present.
func (r Response) Code() string {
	var p struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(r.Body, &p)
	return p.Code
}

// JSON decodes the response body into a map[string]any, failing the test on invalid JSON.
func (r Response) JSON(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(r.Body, &m); err != nil {
		t.Fatalf("decode json: %v; body=%s", err, r.Body)
	}
	return m
}

// Decode unmarshals the response body into dst.
func (r Response) Decode(t *testing.T, dst any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, dst); err != nil {
		t.Fatalf("decode response into %T: %v; body=%s", dst, err, r.Body)
	}
}

// MustStatus asserts the HTTP status code matches want.
func (r Response) MustStatus(t *testing.T, want int) Response {
	t.Helper()
	if r.Status != want {
		t.Fatalf("status = %d, want %d; body=%s", r.Status, want, r.Body)
	}
	return r
}

// MustProblem asserts an RFC 9457 application/problem+json error with expected status and code.
func (r Response) MustProblem(t *testing.T, status int, code string) Response {
	t.Helper()
	r.MustStatus(t, status)
	if got := r.Code(); got != code {
		t.Fatalf("problem code = %q, want %q; body=%s", got, code, r.Body)
	}
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
		t.Fatalf("content-type = %q, want application/problem+json", ct)
	}
	return r
}

// RequestOption customizes a single HTTP request made by Client.
type RequestOption func(*http.Request)

// WithOrigin overrides the Origin header for a single request.
func WithOrigin(origin string) RequestOption {
	return func(req *http.Request) {
		if origin == "" {
			req.Header.Del("Origin")
			return
		}
		req.Header.Set("Origin", origin)
	}
}

// WithIdempotencyKey attaches an Idempotency-Key header. If key is empty, a fresh UUID is generated.
func WithIdempotencyKey(key string) RequestOption {
	if key == "" {
		key = uuid.NewString()
	}
	return func(req *http.Request) {
		req.Header.Set("Idempotency-Key", key)
	}
}

// WithHeader sets an arbitrary request header.
func WithHeader(k, v string) RequestOption {
	return func(req *http.Request) {
		req.Header.Set(k, v)
	}
}

// Client is a cookie-jar-backed HTTP test client with default Origin and JSON marshaling.
type Client struct {
	BaseURL string
	Origin  string
	HTTP    *http.Client
}

// NewClient creates a new Client with an isolated cookie jar and default Origin header.
func NewClient(baseURL, origin string) *Client {
	jar, _ := cookiejar.New(nil)
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Origin:  origin,
		HTTP:    &http.Client{Jar: jar},
	}
}

// Do executes an HTTP request against the test server and returns a Response.
func (c *Client) Do(t *testing.T, method, path string, body any, opts ...RequestOption) Response {
	t.Helper()
	var rd io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, c.BaseURL+path, rd)
	if err != nil {
		t.Fatalf("new request %s %s: %v", method, path, err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions && c.Origin != "" {
		req.Header.Set("Origin", c.Origin)
	}
	for _, opt := range opts {
		opt(req)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		t.Fatalf("http %s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return Response{Status: res.StatusCode, Body: b, Header: res.Header}
}

func (c *Client) Get(t *testing.T, path string, opts ...RequestOption) Response {
	t.Helper()
	return c.Do(t, http.MethodGet, path, nil, opts...)
}

func (c *Client) Post(t *testing.T, path string, body any, opts ...RequestOption) Response {
	t.Helper()
	return c.Do(t, http.MethodPost, path, body, opts...)
}

// PostIdem sends a POST request with an Idempotency-Key header (auto-generating a UUID when key == "").
func (c *Client) PostIdem(t *testing.T, path, key string, body any) Response {
	t.Helper()
	return c.Do(t, http.MethodPost, path, body, WithIdempotencyKey(key))
}

func (c *Client) Put(t *testing.T, path string, body any, opts ...RequestOption) Response {
	t.Helper()
	return c.Do(t, http.MethodPut, path, body, opts...)
}

func (c *Client) Patch(t *testing.T, path string, body any, opts ...RequestOption) Response {
	t.Helper()
	return c.Do(t, http.MethodPatch, path, body, opts...)
}

func (c *Client) Delete(t *testing.T, path string, opts ...RequestOption) Response {
	t.Helper()
	return c.Do(t, http.MethodDelete, path, nil, opts...)
}
