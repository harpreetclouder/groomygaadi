package identity

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/groomygaadi/api/internal/customers"
	"github.com/groomygaadi/api/internal/platform/audit"
	"github.com/groomygaadi/api/internal/platform/db"
	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/platform/reqid"
	"github.com/groomygaadi/api/internal/users"
)

const (
	oauthStateTTL   = 10 * time.Minute
	oauthPendingTTL = 15 * time.Minute

	sandboxGooglePhone = "+919000000001"
	sandboxApplePhone  = "+919000000002"
)

// OAuthConfig is the customer Google and Apple sign-in setup.
// WebOrigin is the customer site (no path), used as the OAuth redirect base.
type OAuthConfig struct {
	Env                string
	WebOrigin          string
	GoogleClientID     string
	GoogleClientSecret string
	AppleClientID      string
	AppleTeamID        string
	AppleKeyID         string
	ApplePrivateKey    string
}

// OAuthIdentity is a verified provider account.
type OAuthIdentity struct {
	Provider string
	Subject  string
	Email    string
	Name     string
}

// OAuthStart is the browser redirect and the state cookie that must come back with it.
type OAuthStart struct {
	AuthURL      string
	StateCookie  string
	SameSiteNone bool
}

type oauthState struct {
	Provider string `json:"p"`
	State    string `json:"s"`
	Verifier string `json:"v"`
	Next     string `json:"n"`
	Exp      int64  `json:"x"`
}

type oauthPending struct {
	Provider string `json:"p"`
	Subject  string `json:"s"`
	Email    string `json:"e"`
	Name     string `json:"n"`
	Exp      int64  `json:"x"`
}

var (
	// ErrOAuthNeedsPhone means the provider account is real but no customer owns it yet.
	ErrOAuthNeedsPhone = errors.New("oauth identity needs a phone")
	// ErrOAuthRejected means the provider response or the matched account cannot sign in.
	ErrOAuthRejected = errors.New("oauth identity rejected")

	errOAuthTaken = &problem.Error{
		Status: 409, Code: problem.CodeAlreadyExists,
		Detail: "That Google or Apple account is already linked to another profile.",
	}
)

// OAuthMode is "live" (real provider), "sandbox" (local/test stand-in), or "off".
func (s *Service) OAuthMode(provider string) string {
	if s.providerReady(provider) {
		return "live"
	}
	if provider != "google" && provider != "apple" {
		return "off"
	}
	if s.oauth.Env == "local" || s.oauth.Env == "test" {
		return "sandbox"
	}
	return "off"
}

func (s *Service) providerReady(provider string) bool {
	switch provider {
	case "google":
		return s.oauth.GoogleClientID != "" && s.oauth.GoogleClientSecret != ""
	case "apple":
		return s.oauth.AppleClientID != "" && s.oauth.AppleTeamID != "" && s.oauth.AppleKeyID != "" && s.oauth.ApplePrivateKey != ""
	default:
		return false
	}
}

// BeginOAuth builds the provider authorize URL and a signed state cookie value.
func (s *Service) BeginOAuth(provider, next string, now time.Time) (OAuthStart, error) {
	if !s.providerReady(provider) {
		return OAuthStart{}, ErrOAuthRejected
	}
	verifier, err := randomToken(32)
	if err != nil {
		return OAuthStart{}, err
	}
	state, err := randomToken(32)
	if err != nil {
		return OAuthStart{}, err
	}
	sealed, err := s.seal("state", oauthState{
		Provider: provider, State: state, Verifier: verifier, Next: SafeNextPath(next), Exp: now.Add(oauthStateTTL).Unix(),
	})
	if err != nil {
		return OAuthStart{}, err
	}
	authURL, err := s.authorizeURL(provider, state, verifier)
	if err != nil {
		return OAuthStart{}, err
	}
	return OAuthStart{AuthURL: authURL, StateCookie: sealed, SameSiteNone: provider == "apple"}, nil
}

// OpenOAuthState checks the state cookie and returns the PKCE verifier and post-login path.
func (s *Service) OpenOAuthState(token, provider, state string, now time.Time) (verifier, next string, err error) {
	var st oauthState
	if err := s.open("state", token, &st); err != nil {
		return "", "", ErrOAuthRejected
	}
	if st.Provider != provider || st.State != state || st.Verifier == "" || now.Unix() > st.Exp {
		return "", "", ErrOAuthRejected
	}
	return st.Verifier, SafeNextPath(st.Next), nil
}

// SealOAuthPending stores a verified provider account until the customer adds a mobile number.
func (s *Service) SealOAuthPending(id OAuthIdentity, now time.Time) (string, error) {
	return s.seal("pending", oauthPending{
		Provider: id.Provider, Subject: id.Subject, Email: id.Email, Name: id.Name,
		Exp: now.Add(oauthPendingTTL).Unix(),
	})
}

// OpenOAuthPending reads a pending provider account. An expired or altered token is rejected.
func (s *Service) OpenOAuthPending(token string, now time.Time) (OAuthIdentity, error) {
	var p oauthPending
	if err := s.open("pending", token, &p); err != nil {
		return OAuthIdentity{}, err
	}
	if now.Unix() > p.Exp || (p.Provider != "google" && p.Provider != "apple") || p.Subject == "" {
		return OAuthIdentity{}, ErrOAuthRejected
	}
	return OAuthIdentity{Provider: p.Provider, Subject: p.Subject, Email: p.Email, Name: p.Name}, nil
}

// SandboxCustomerLogin signs in the fixed local Google or Apple customer. Production must not call this.
func (s *Service) SandboxCustomerLogin(ctx context.Context, provider, ip, userAgent string) (*Login, error) {
	if s.OAuthMode(provider) != "sandbox" {
		return nil, ErrOAuthRejected
	}
	var phone, email, name, subject string
	switch provider {
	case "google":
		phone, email, name, subject = sandboxGooglePhone, "google.sandbox@groomygaadi.local", "Google sandbox", "sandbox:google"
	case "apple":
		phone, email, name, subject = sandboxApplePhone, "apple.sandbox@groomygaadi.local", "Apple sandbox", "sandbox:apple"
	default:
		return nil, ErrOAuthRejected
	}
	return s.loginWithPhone(ctx, OAuthIdentity{Provider: provider, Subject: subject, Email: email, Name: name}, phone, ip, userAgent)
}

// LoginCustomerOAuth signs in an existing customer for this provider subject or verified email.
// A brand-new provider account returns ErrOAuthNeedsPhone so the caller can collect a mobile number.
func (s *Service) LoginCustomerOAuth(ctx context.Context, id OAuthIdentity, ip, userAgent string) (*Login, error) {
	if id.Provider != "google" && id.Provider != "apple" || id.Subject == "" {
		return nil, ErrOAuthRejected
	}
	var login *Login
	err := db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		userID, found, err := s.lookupOAuthUser(ctx, tx, id)
		if err != nil {
			return err
		}
		if !found {
			return ErrOAuthNeedsPhone
		}
		login, err = s.issueCustomerLogin(ctx, tx, userID, deviceLabel(id.Provider), ip, userAgent, time.Now())
		return err
	})
	if err != nil {
		return nil, err
	}
	return login, nil
}

func (s *Service) loginWithPhone(ctx context.Context, id OAuthIdentity, phone, ip, userAgent string) (*Login, error) {
	var login *Login
	err := db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		userID, found, err := s.lookupOAuthUser(ctx, tx, id)
		if err != nil {
			return err
		}
		now := time.Now()
		if !found {
			userID, err = users.Create(ctx, tx, phone)
			if err != nil {
				return err
			}
			if err := setProfileIfEmpty(ctx, tx, userID, id.Email, id.Name, now); err != nil {
				return err
			}
		}
		if err := attachOAuth(ctx, tx, userID, id, now); err != nil {
			return err
		}
		login, err = s.issueCustomerLogin(ctx, tx, userID, deviceLabel(id.Provider), ip, userAgent, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	return login, nil
}

// lookupOAuthUser finds an eligible customer by provider subject, then by verified email.
// On an email match it links the subject. found is false when the account does not exist yet.
func (s *Service) lookupOAuthUser(ctx context.Context, tx pgx.Tx, id OAuthIdentity) (uuid.UUID, bool, error) {
	var userID uuid.UUID
	err := tx.QueryRow(ctx, `SELECT user_id FROM oauth_identities WHERE provider = $1 AND subject = $2`, id.Provider, id.Subject).Scan(&userID)
	if err == nil {
		ok, err := s.customerActive(ctx, tx, userID)
		if err != nil || !ok {
			return uuid.Nil, false, errOr(err, ErrOAuthRejected)
		}
		return userID, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, err
	}
	if id.Email == "" {
		return uuid.Nil, false, nil
	}
	var status string
	err = tx.QueryRow(ctx, `SELECT id, status FROM users WHERE email = $1`, id.Email).Scan(&userID, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, err
	}
	if status != "ACTIVE" {
		return uuid.Nil, false, ErrOAuthRejected
	}
	ok, err := s.customerActive(ctx, tx, userID)
	if err != nil || !ok {
		return uuid.Nil, false, errOr(err, ErrOAuthRejected)
	}
	if err := attachOAuth(ctx, tx, userID, id, time.Now()); err != nil {
		return uuid.Nil, false, err
	}
	return userID, true, nil
}

func (s *Service) customerActive(ctx context.Context, q db.Querier, userID uuid.UUID) (bool, error) {
	var status string
	if err := q.QueryRow(ctx, `SELECT status FROM users WHERE id = $1`, userID).Scan(&status); err != nil {
		return false, err
	}
	if status != "ACTIVE" {
		return false, nil
	}
	roles, err := users.Roles(ctx, q, userID)
	if err != nil {
		return false, err
	}
	return len(roles) == 0 || slices.Contains(roles, "CUSTOMER"), nil
}

func (s *Service) issueCustomerLogin(ctx context.Context, tx pgx.Tx, userID uuid.UUID, deviceLabel, ip, userAgent string, now time.Time) (*Login, error) {
	if err := users.Grant(ctx, tx, userID, "CUSTOMER", nil); err != nil {
		return nil, err
	}
	if _, err := customers.Ensure(ctx, tx, userID); err != nil {
		return nil, err
	}
	if err := users.TouchLogin(ctx, tx, userID, now); err != nil {
		return nil, err
	}
	sess, err := createSession(ctx, tx, userID, AudienceCustomer, deviceLabel, ip, userAgent, now)
	if err != nil {
		return nil, err
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		ActorUserID: &userID, SessionID: &sess.id, Action: "auth.login", EntityType: "user", EntityID: &userID,
		IP: ip, UserAgent: userAgent, RequestID: reqid.From(ctx),
	}); err != nil {
		return nil, err
	}
	summary, err := users.Summarize(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	return &Login{Token: sess.token, ExpiresAt: sess.expiresAt, User: summary}, nil
}

func attachOAuth(ctx context.Context, q db.Querier, userID uuid.UUID, id OAuthIdentity, now time.Time) error {
	var existing uuid.UUID
	err := q.QueryRow(ctx, `SELECT user_id FROM oauth_identities WHERE provider = $1 AND subject = $2`, id.Provider, id.Subject).Scan(&existing)
	if err == nil {
		if existing != userID {
			return errOAuthTaken
		}
		return setProfileIfEmpty(ctx, q, userID, id.Email, id.Name, now)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	err = q.QueryRow(ctx, `SELECT user_id FROM oauth_identities WHERE user_id = $1 AND provider = $2`, userID, id.Provider).Scan(&existing)
	if err == nil {
		return errOAuthTaken
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if _, err := q.Exec(ctx, `
		INSERT INTO oauth_identities (id, user_id, provider, subject, email)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''))`,
		uuid.Must(uuid.NewV7()), userID, id.Provider, id.Subject, id.Email); err != nil {
		if db.IsUniqueViolation(err) {
			return errOAuthTaken
		}
		return err
	}
	return setProfileIfEmpty(ctx, q, userID, id.Email, id.Name, now)
}

func setProfileIfEmpty(ctx context.Context, q db.Querier, userID uuid.UUID, email, name string, now time.Time) error {
	name = truncate(strings.TrimSpace(name), 120)
	if email != "" {
		if _, err := q.Exec(ctx, `
			UPDATE users SET email = $2, email_verified_at = $3, updated_at = $3
			WHERE id = $1 AND email IS NULL
			  AND NOT EXISTS (SELECT 1 FROM users other WHERE other.email = $2)`, userID, email, now); err != nil {
			return err
		}
	}
	if name == "" {
		return nil
	}
	_, err := q.Exec(ctx, `
		UPDATE users SET full_name = $2, updated_at = $3
		WHERE id = $1 AND full_name IS NULL`, userID, name, now)
	return err
}

func deviceLabel(provider string) string {
	switch provider {
	case "google":
		return "Web browser (Google)"
	case "apple":
		return "Web browser (Apple)"
	default:
		return "Web browser"
	}
}

// SafeNextPath keeps post-login redirects on this site.
func SafeNextPath(next string) string {
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.Contains(next, "\\") || strings.Contains(next, "://") {
		return "/account"
	}
	return next
}

func (s *Service) seal(kind string, payload any) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, s.pepper)
	mac.Write([]byte(kind))
	mac.Write(raw)
	return base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func (s *Service) open(kind, token string, dst any) error {
	raw, sig, ok := strings.Cut(token, ".")
	if !ok {
		return ErrOAuthRejected
	}
	body, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return ErrOAuthRejected
	}
	got, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil {
		return ErrOAuthRejected
	}
	mac := hmac.New(sha256.New, s.pepper)
	mac.Write([]byte(kind))
	mac.Write(body)
	if !hmac.Equal(got, mac.Sum(nil)) {
		return ErrOAuthRejected
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return ErrOAuthRejected
	}
	return nil
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func errOr(err, fallback error) error {
	if err != nil {
		return err
	}
	return fallback
}
