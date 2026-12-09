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
}
