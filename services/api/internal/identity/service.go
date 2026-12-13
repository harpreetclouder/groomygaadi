// Package identity implements OTP login, sessions and audience-bound authentication (ADR-011).
package identity

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/groomygaadi/api/internal/platform/db"
	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/providers"
	"github.com/groomygaadi/api/internal/users"
)

const (
	AudienceCustomer = "CUSTOMER"
	AudienceMechanic = "MECHANIC"
	AudienceStaff    = "STAFF"

	SessionCookie      = "gg_session"
	OAuthStateCookie   = "gg_oauth_state"
	OAuthPendingCookie = "gg_oauth_pending"

	// ResendCooldownSeconds is returned on every accepted OTP request, whether or not a code was sent,
	// so the response never reveals whether a number is registered (ADR-011).
	ResendCooldownSeconds = 30
	resendCooldown        = 30 * time.Second
	otpTTL                = 5 * time.Minute
	otpMaxAttempts        = 5
)

// Rate limits are fixed windows in Postgres (ADR-011). Values are proposed defaults, disclosed in ADR-019.
type limit struct {
	scope  string
	max    int
	window time.Duration
}

var (
	limitPhoneRequest = limit{"PHONE_REQUEST", 5, time.Hour}
	limitIPRequest    = limit{"IP_REQUEST", 30, time.Hour}
	limitPhoneVerify  = limit{"PHONE_VERIFY", 10, 15 * time.Minute}
	limitIPVerify     = limit{"IP_VERIFY", 100, 15 * time.Minute}
)

// sessionTTL is the sliding idle expiry per audience (ADR-011).
var sessionTTL = map[string]time.Duration{
	AudienceCustomer: 30 * 24 * time.Hour,
	AudienceMechanic: 14 * 24 * time.Hour,
	AudienceStaff:    12 * time.Hour,
}

var staffRoles = []string{"DISPATCHER", "WORKSHOP_MANAGER", "SUPPORT_AGENT", "FINANCE", "ADMIN"}

var (
	phoneRe = regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`)
	codeRe  = regexp.MustCompile(`^[0-9]{5,6}$`)
)

var (
	errUnauthenticated = problem.Unauthenticated()
	errOTPInvalid      = &problem.Error{Status: 401, Code: problem.CodeOTPInvalid, Detail: "The code is incorrect or no longer valid. Request a new code."}
	errOTPExpired      = &problem.Error{Status: 401, Code: problem.CodeOTPExpired, Detail: "The code has expired. Request a new code."}
	errOTPLocked       = &problem.Error{Status: 429, Code: problem.CodeOTPLocked, Detail: "Too many wrong codes. Request a new code.", RetryAfterSeconds: ResendCooldownSeconds}
)

type Service struct {
	pool       *pgxpool.Pool
	pepper     []byte
	sender     providers.OTPSender
	oauth      OAuthConfig
	staticOTP  string
	httpClient *http.Client

	keysMu         sync.Mutex
	keys           map[string]cachedJWKS
	appleSecret    string
	appleSecretExp time.Time
}

func NewService(pool *pgxpool.Pool, pepper []byte, sender providers.OTPSender) *Service {
	return &Service{
		pool: pool, pepper: pepper, sender: sender,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// UseOAuth enables Google and Apple sign-in. In local and test, a provider with no credentials
// falls back to a sandbox account. Production never uses that fallback.
func (s *Service) UseOAuth(cfg OAuthConfig) {
	s.oauth = cfg
}

// UseStaticOTP issues the same login code on every request. Local and staging use this until a paid SMS provider is connected. Production never enables it.
func (s *Service) UseStaticOTP(code string) {
	s.staticOTP = code
}

// Principal is the authenticated caller resolved from the session cookie.
type Principal struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
	Audience  string
	Roles     []string
}

// Login is the result of a successful OTP verification.
type Login struct {
	Token     string
	ExpiresAt time.Time
	User      users.Summary
}

func validAudience(a string) bool {
	return a == AudienceCustomer || a == AudienceMechanic || a == AudienceStaff
}

// eligible reports whether a phone may receive a code for an audience. An unknown phone is eligible only for
// CUSTOMER (self-registration). Staff and mechanic accounts are admin-created, so unknown numbers are refused.
// The caller must not reveal the result to the client (ADR-011).
func (s *Service) eligible(ctx context.Context, q db.Querier, phone, audience string) (*uuid.UUID, bool, error) {
	var id uuid.UUID
	var status string
	err := q.QueryRow(ctx, `SELECT id, status FROM users WHERE phone_e164 = $1`, phone).Scan(&id, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, audience == AudienceCustomer, nil
	}
	if err != nil {
		return nil, false, err
	}
	if status != "ACTIVE" {
		return nil, false, nil
	}
	roles, err := users.Roles(ctx, q, id)
	if err != nil {
		return nil, false, err
	}
	switch audience {
	case AudienceCustomer:
		// Customers have the CUSTOMER role. A user with no roles at all is treated as a customer too.
		return &id, len(roles) == 0 || slices.Contains(roles, "CUSTOMER"), nil
	case AudienceMechanic:
		return &id, slices.Contains(roles, "MECHANIC"), nil
	case AudienceStaff:
		for _, r := range staffRoles {
			if slices.Contains(roles, r) {
				return &id, true, nil
			}
		}
		return &id, false, nil
	}
	return nil, false, nil
}

// spend records one attempt in the fixed window and rejects when the window limit is exceeded.
// Counting happens before any eligibility check so the response does not depend on whether a number exists.
func (s *Service) spend(ctx context.Context, lim limit, subject string) error {
	now := time.Now().UTC()
	start := now.Truncate(lim.window)
	var count int
	if err := s.pool.QueryRow(ctx, `
		INSERT INTO otp_rate_counters (scope, subject, window_start, window_seconds, count)
		VALUES ($1, $2, $3, $4, 1)
		ON CONFLICT (scope, subject, window_start)
		DO UPDATE SET count = otp_rate_counters.count + 1, updated_at = now()
		RETURNING count`,
		lim.scope, subject, start, int(lim.window.Seconds())).Scan(&count); err != nil {
		return fmt.Errorf("rate counter: %w", err)
	}
	if count > lim.max {
		return &problem.Error{
			Status:            429,
			Code:              problem.CodeRateLimited,
			Detail:            "Too many attempts. Please wait before trying again.",
			RetryAfterSeconds: int(start.Add(lim.window).Sub(now).Seconds()) + 1,
		}
	}
	return nil
}

func (s *Service) codeHash(phone, audience, code string) []byte {
	mac := hmac.New(sha256.New, s.pepper)
	mac.Write([]byte(phone + "|" + audience + "|" + code))
	return mac.Sum(nil)
}

func newCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("generate code: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
