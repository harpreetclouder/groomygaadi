package config

import (
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

const pepper = "0123456789abcdef0123456789abcdef"

func TestLoadRefusesSandboxInProduction(t *testing.T) {
	_, err := Load(env(map[string]string{
		"APP_ENV": "production", "DATABASE_URL": "postgres://x", "OTP_PEPPER": pepper,
		"APP_ORIGINS": "https://app.example.in", "OTP_PROVIDER": "sandbox",
	}))
	if err == nil || !strings.Contains(err.Error(), "refused when APP_ENV=production") {
		t.Fatalf("expected production sandbox refusal, got %v", err)
	}
}

func TestLoadRejectsShortPepper(t *testing.T) {
	_, err := Load(env(map[string]string{
		"DATABASE_URL": "postgres://x", "OTP_PEPPER": "short", "APP_ORIGINS": "http://localhost:3000",
	}))
	if err == nil || !strings.Contains(err.Error(), "OTP_PEPPER") {
		t.Fatalf("expected pepper error, got %v", err)
	}
}

func TestLoadRejectsOriginWithPath(t *testing.T) {
	_, err := Load(env(map[string]string{
		"DATABASE_URL": "postgres://x", "OTP_PEPPER": pepper, "APP_ORIGINS": "http://localhost:3000/app",
	}))
	if err == nil || !strings.Contains(err.Error(), "APP_ORIGINS") {
		t.Fatalf("expected origin error, got %v", err)
	}
}

func TestLoadLocalDefaults(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"DATABASE_URL": "postgres://x", "OTP_PEPPER": pepper, "APP_ORIGINS": "http://localhost:3000,http://localhost:3001",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.OTPProvider != "sandbox" || cfg.CookieSecure || len(cfg.AppOrigins) != 2 || cfg.HTTPAddr != ":8080" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.WebOrigin != "http://localhost:3000" {
		t.Fatalf("web origin = %q", cfg.WebOrigin)
	}
	if cfg.NotifyEmailProvider != "sandbox" {
		t.Fatalf("email provider = %q", cfg.NotifyEmailProvider)
	}
	if cfg.FormNotifyEmail != "hs125689@gmail.com" {
		t.Fatalf("form notify email = %q", cfg.FormNotifyEmail)
	}
}

func TestLoadStaticOTPAllowedLocallyAndRefusedInProduction(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"DATABASE_URL": "postgres://x", "OTP_PEPPER": pepper, "APP_ORIGINS": "http://localhost:3000",
		"OTP_PROVIDER": "static",
	}))
	if err != nil {
		t.Fatalf("local static OTP: %v", err)
	}
	if cfg.OTPProvider != "static" || cfg.OTPStaticCode != "12345" {
		t.Fatalf("static defaults = %+v", cfg)
	}
	_, err = Load(env(map[string]string{
		"APP_ENV": "production", "DATABASE_URL": "postgres://x", "OTP_PEPPER": pepper,
		"APP_ORIGINS": "https://app.example.in", "OTP_PROVIDER": "static",
	}))
	if err == nil || !strings.Contains(err.Error(), "OTP_PROVIDER=static is refused") {
		t.Fatalf("expected production static refusal, got %v", err)
	}
}

func TestLoadRefusesSandboxEmailOutsideLocal(t *testing.T) {
	_, err := Load(env(map[string]string{
		"APP_ENV": "staging", "DATABASE_URL": "postgres://x", "OTP_PEPPER": pepper,
		"APP_ORIGINS": "https://app.example.in", "OTP_PROVIDER": "sandbox",
		"NOTIFY_EMAIL_PROVIDER": "sandbox",
	}))
	if err == nil || !strings.Contains(err.Error(), "NOTIFY_EMAIL_PROVIDER=sandbox") {
		t.Fatalf("expected sandbox email refusal, got %v", err)
	}
}

func TestLoadRejectsPartialGoogleOAuth(t *testing.T) {
	_, err := Load(env(map[string]string{
		"DATABASE_URL": "postgres://x", "OTP_PEPPER": pepper, "APP_ORIGINS": "http://localhost:3000",
		"GOOGLE_OAUTH_CLIENT_ID": "abc",
	}))
	if err == nil || !strings.Contains(err.Error(), "GOOGLE_OAUTH_CLIENT_ID") {
		t.Fatalf("expected partial google config error, got %v", err)
	}
}
