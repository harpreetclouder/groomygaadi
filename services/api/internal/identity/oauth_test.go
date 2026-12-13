package identity

import (
	"testing"
	"time"
)

func TestOAuthMode(t *testing.T) {
	pepper := []byte("0123456789abcdef0123456789abcdef")
	s := NewService(nil, pepper, nil)

	s.UseOAuth(OAuthConfig{Env: "production"})
	if s.OAuthMode("google") != "off" || s.OAuthMode("apple") != "off" || s.OAuthMode("facebook") != "off" {
		t.Fatalf("production without credentials must stay off: google=%s apple=%s", s.OAuthMode("google"), s.OAuthMode("apple"))
	}

	s.UseOAuth(OAuthConfig{Env: "local"})
	if s.OAuthMode("google") != "sandbox" || s.OAuthMode("apple") != "sandbox" {
		t.Fatal("local without credentials should use the sandbox")
	}

	s.UseOAuth(OAuthConfig{Env: "local", GoogleClientID: "id", GoogleClientSecret: "secret"})
	if s.OAuthMode("google") != "live" || s.OAuthMode("apple") != "sandbox" {
		t.Fatalf("google=%s apple=%s", s.OAuthMode("google"), s.OAuthMode("apple"))
	}
}

func TestOAuthPendingRoundTrip(t *testing.T) {
	s := NewService(nil, []byte("0123456789abcdef0123456789abcdef"), nil)
	now := time.Now()
	token, err := s.SealOAuthPending(OAuthIdentity{Provider: "google", Subject: "sub-1", Email: "a@b.co", Name: "Asha"}, now)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.OpenOAuthPending(token, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Provider != "google" || got.Subject != "sub-1" || got.Email != "a@b.co" || got.Name != "Asha" {
		t.Fatalf("got %+v", got)
	}
	if _, err := s.OpenOAuthPending(token, now.Add(20*time.Minute)); err == nil {
		t.Fatal("expired token was accepted")
	}
	if _, err := s.OpenOAuthPending(token+"x", now); err == nil {
		t.Fatal("tampered token was accepted")
	}
}

func TestSafeNextPath(t *testing.T) {
	if SafeNextPath("https://evil.example") != "/account" || SafeNextPath("//evil.example") != "/account" {
		t.Fatal("open redirect accepted")
	}
	if SafeNextPath("/account/bookings") != "/account/bookings" {
		t.Fatal("same-site path rejected")
	}
}
