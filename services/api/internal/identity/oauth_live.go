package identity

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	googleAuthURL  = "https://accounts.google.com/o/oauth2/v2/auth"
	googleTokenURL = "https://oauth2.googleapis.com/token"
	googleJWKS     = "https://www.googleapis.com/oauth2/v3/certs"
	appleAuthURL   = "https://appleid.apple.com/auth/authorize"
	appleTokenURL  = "https://appleid.apple.com/auth/token"
	appleJWKS      = "https://appleid.apple.com/auth/keys"
)

type cachedJWKS struct {
	byKid map[string]*rsa.PublicKey
	until time.Time
}

func (s *Service) authorizeURL(provider, state, verifier string) (string, error) {
	challenge := sha256.Sum256([]byte(verifier))
	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("state", state)
	q.Set("code_challenge", base64.RawURLEncoding.EncodeToString(challenge[:]))
	q.Set("code_challenge_method", "S256")
	q.Set("redirect_uri", s.redirectURI(provider))
	switch provider {
	case "google":
		q.Set("client_id", s.oauth.GoogleClientID)
		q.Set("scope", "openid email profile")
		q.Set("prompt", "select_account")
		return googleAuthURL + "?" + q.Encode(), nil
	case "apple":
		q.Set("client_id", s.oauth.AppleClientID)
		q.Set("scope", "name email")
		q.Set("response_mode", "form_post")
		return appleAuthURL + "?" + q.Encode(), nil
	default:
		return "", ErrOAuthRejected
	}
}

func (s *Service) redirectURI(provider string) string {
	return strings.TrimRight(s.oauth.WebOrigin, "/") + "/api/v1/auth/oauth/" + provider + "/callback"
}

// ExchangeOAuth trades an authorization code for a verified provider identity.
func (s *Service) ExchangeOAuth(ctx context.Context, provider, code, verifier string) (OAuthIdentity, error) {
	switch provider {
	case "google":
		return s.exchangeGoogle(ctx, code, verifier)
	case "apple":
		return s.exchangeApple(ctx, code, verifier)
	default:
		return OAuthIdentity{}, ErrOAuthRejected
	}
}

func (s *Service) exchangeGoogle(ctx context.Context, code, verifier string) (OAuthIdentity, error) {
	form := url.Values{}
	form.Set("client_id", s.oauth.GoogleClientID)
	form.Set("client_secret", s.oauth.GoogleClientSecret)
	form.Set("code", code)
	form.Set("code_verifier", verifier)
	form.Set("grant_type", "authorization_code")
	form.Set("redirect_uri", s.redirectURI("google"))
	body, err := s.postForm(ctx, googleTokenURL, form)
	if err != nil {
		return OAuthIdentity{}, err
	}
	raw, _ := body["id_token"].(string)
	claims, err := s.verifyRS256(ctx, raw, googleJWKS, []string{"https://accounts.google.com", "accounts.google.com"}, s.oauth.GoogleClientID)
	if err != nil {
		return OAuthIdentity{}, err
	}
	if !claimBool(claims, "email_verified") {
		return OAuthIdentity{}, ErrOAuthRejected
	}
	id := OAuthIdentity{
		Provider: "google",
		Subject:  claimString(claims, "sub"),
		Email:    claimString(claims, "email"),
		Name:     claimString(claims, "name"),
	}
	if id.Subject == "" || id.Email == "" {
		return OAuthIdentity{}, ErrOAuthRejected
	}
	return id, nil
}

func (s *Service) exchangeApple(ctx context.Context, code, verifier string) (OAuthIdentity, error) {
	secret, err := s.appleClientSecret(time.Now())
	if err != nil {
		return OAuthIdentity{}, err
	}
	form := url.Values{}
	form.Set("client_id", s.oauth.AppleClientID)
	form.Set("client_secret", secret)
	form.Set("code", code)
	form.Set("code_verifier", verifier)
	form.Set("grant_type", "authorization_code")
	form.Set("redirect_uri", s.redirectURI("apple"))
	body, err := s.postForm(ctx, appleTokenURL, form)
	if err != nil {
		return OAuthIdentity{}, err
	}
	raw, _ := body["id_token"].(string)
	claims, err := s.verifyRS256(ctx, raw, appleJWKS, []string{"https://appleid.apple.com"}, s.oauth.AppleClientID)
	if err != nil {
		return OAuthIdentity{}, err
	}
	id := OAuthIdentity{Provider: "apple", Subject: claimString(claims, "sub"), Email: claimString(claims, "email")}
	if id.Subject == "" {
		return OAuthIdentity{}, ErrOAuthRejected
	}
	return id, nil
}

// AppleUserName reads the name Apple posts once, on the first authorization.
func AppleUserName(raw string) string {
	if raw == "" {
		return ""
	}
	var body struct {
		Name struct {
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
		} `json:"name"`
	}
	if json.Unmarshal([]byte(raw), &body) != nil {
		return ""
	}
	return strings.TrimSpace(body.Name.FirstName + " " + body.Name.LastName)
}

func (s *Service) postForm(ctx context.Context, endpoint string, form url.Values) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("oauth token request: %w", err)
	}
	defer res.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("oauth token endpoint status %d", res.StatusCode)
	}
	var body map[string]any
	if err := json.Unmarshal(payload, &body); err != nil {
		return nil, err
	}
	return body, nil
}

func (s *Service) verifyRS256(ctx context.Context, token, jwksURL string, issuers []string, audience string) (map[string]any, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrOAuthRejected
	}
	headerJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrOAuthRejected
	}
	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if json.Unmarshal(headerJSON, &header) != nil || header.Alg != "RS256" || header.Kid == "" {
		return nil, ErrOAuthRejected
	}
	pub, err := s.publicKey(ctx, jwksURL, header.Kid)
	if err != nil {
		return nil, err
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrOAuthRejected
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(pub, crypto.SHA256, sum[:], sig) != nil {
		return nil, ErrOAuthRejected
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrOAuthRejected
	}
	var claims map[string]any
	if json.Unmarshal(payload, &claims) != nil {
		return nil, ErrOAuthRejected
	}
	if !issuerOK(claimString(claims, "iss"), issuers) || !audienceOK(claims["aud"], audience) {
		return nil, ErrOAuthRejected
	}
	exp := claimUnix(claims, "exp")
	if exp.IsZero() || time.Now().After(exp.Add(60*time.Second)) {
		return nil, ErrOAuthRejected
	}
	return claims, nil
}

func (s *Service) publicKey(ctx context.Context, jwksURL, kid string) (*rsa.PublicKey, error) {
	if key, ok := s.cachedKey(jwksURL, kid, false); ok {
		return key, nil
	}
	if err := s.refreshJWKS(ctx, jwksURL); err != nil {
		return nil, err
	}
	key, ok := s.cachedKey(jwksURL, kid, true)
	if !ok {
		return nil, ErrOAuthRejected
	}
	return key, nil
}

func (s *Service) cachedKey(jwksURL, kid string, ignoreExpiry bool) (*rsa.PublicKey, bool) {
	s.keysMu.Lock()
	defer s.keysMu.Unlock()
	entry, ok := s.keys[jwksURL]
	if !ok || (!ignoreExpiry && time.Now().After(entry.until)) {
		return nil, false
	}
	key, ok := entry.byKid[kid]
	return key, ok
}

func (s *Service) refreshJWKS(ctx context.Context, jwksURL string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, jwksURL, nil)
	if err != nil {
		return err
	}
	res, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("oauth jwks: %w", err)
	}
	defer res.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode != 200 {
		return fmt.Errorf("oauth jwks status %d", res.StatusCode)
	}
	var doc struct {
		Keys []struct {
			Kid string `json:"kid"`
			Kty string `json:"kty"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if json.Unmarshal(payload, &doc) != nil {
		return ErrOAuthRejected
	}
	byKid := map[string]*rsa.PublicKey{}
	for _, k := range doc.Keys {
		if k.Kty != "RSA" || k.Kid == "" {
			continue
		}
		nBytes, errN := base64.RawURLEncoding.DecodeString(k.N)
		eBytes, errE := base64.RawURLEncoding.DecodeString(k.E)
		if errN != nil || errE != nil || len(nBytes) == 0 || len(eBytes) == 0 {
			continue
		}
		e := 0
		for _, b := range eBytes {
			e = e<<8 | int(b)
		}
		byKid[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(nBytes), E: e}
	}
	if len(byKid) == 0 {
		return ErrOAuthRejected
	}
	s.keysMu.Lock()
	if s.keys == nil {
		s.keys = map[string]cachedJWKS{}
	}
	s.keys[jwksURL] = cachedJWKS{byKid: byKid, until: time.Now().Add(time.Hour)}
	s.keysMu.Unlock()
	return nil
}

func (s *Service) appleClientSecret(now time.Time) (string, error) {
	s.keysMu.Lock()
	defer s.keysMu.Unlock()
	if s.appleSecret != "" && now.Before(s.appleSecretExp) {
		return s.appleSecret, nil
	}
	key, err := parseECPrivateKey(s.oauth.ApplePrivateKey)
	if err != nil {
		return "", err
	}
	exp := now.Add(5 * time.Minute)
	header, err := jwtPart(map[string]string{"alg": "ES256", "kid": s.oauth.AppleKeyID})
	if err != nil {
		return "", err
	}
	payload, err := jwtPart(map[string]any{
		"iss": s.oauth.AppleTeamID,
		"iat": now.Unix(),
		"exp": exp.Unix(),
		"aud": "https://appleid.apple.com",
		"sub": s.oauth.AppleClientID,
	})
	if err != nil {
		return "", err
	}
	signing := header + "." + payload
	sum := sha256.Sum256([]byte(signing))
	r, sigS, err := ecdsa.Sign(rand.Reader, key, sum[:])
	if err != nil {
		return "", err
	}
	raw := append(r.FillBytes(make([]byte, 32)), sigS.FillBytes(make([]byte, 32))...)
	token := signing + "." + base64.RawURLEncoding.EncodeToString(raw)
	s.appleSecret = token
	s.appleSecretExp = now.Add(4 * time.Minute)
	return token, nil
}

func parseECPrivateKey(pemText string) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemText))
	if block == nil {
		return nil, ErrOAuthRejected
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(*ecdsa.PrivateKey)
	if !ok {
		return nil, ErrOAuthRejected
	}
	return key, nil
}

func jwtPart(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func issuerOK(got string, allowed []string) bool {
	for _, iss := range allowed {
		if got == iss {
			return true
		}
	}
	return false
}

func audienceOK(raw any, want string) bool {
	switch aud := raw.(type) {
	case string:
		return aud == want
	case []any:
		for _, item := range aud {
			if s, ok := item.(string); ok && s == want {
				return true
			}
		}
	}
	return false
}

func claimString(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

func claimBool(m map[string]any, key string) bool {
	switch v := m[key].(type) {
	case bool:
		return v
	case string:
		return v == "true"
	default:
		return false
	}
}

func claimUnix(m map[string]any, key string) time.Time {
	switch v := m[key].(type) {
	case float64:
		return time.Unix(int64(v), 0)
	default:
		return time.Time{}
	}
}
