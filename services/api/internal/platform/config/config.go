// Package config loads and validates runtime configuration from environment variables.
// Invalid or unsafe combinations stop the process at startup (ADR-012: sandbox providers are refused in production).
package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

type Config struct {
	Env          string
	HTTPAddr     string
	DatabaseURL  string
	OTPProvider  string
	OTPPepper    []byte
	AppOrigins   []string
	CookieSecure bool
}

var validEnvs = map[string]bool{"local": true, "test": true, "staging": true, "production": true}

// Load reads configuration through lookup (os.Getenv in production, a map in tests).
func Load(lookup func(string) string) (Config, error) {
	env := valueOr(lookup, "APP_ENV", "local")
	if !validEnvs[env] {
		return Config{}, fmt.Errorf("APP_ENV must be local, test, staging or production (got %q)", env)
	}

	dbURL := lookup("DATABASE_URL")
	if dbURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	provider := valueOr(lookup, "OTP_PROVIDER", "sandbox")
	switch provider {
	case "sandbox":
		if env == "production" {
			return Config{}, errors.New("OTP_PROVIDER=sandbox is refused when APP_ENV=production: no production OTP provider is configured (ADR-012)")
		}
	default:
		return Config{}, fmt.Errorf("unsupported OTP_PROVIDER %q", provider)
	}

	pepper := lookup("OTP_PEPPER")
	if len(pepper) < 32 {
		return Config{}, errors.New("OTP_PEPPER must be at least 32 characters")
	}

	origins, err := parseOrigins(lookup("APP_ORIGINS"))
	if err != nil {
		return Config{}, err
	}

	return Config{
		Env:          env,
		HTTPAddr:     valueOr(lookup, "HTTP_ADDR", ":8080"),
		DatabaseURL:  dbURL,
		OTPProvider:  provider,
		OTPPepper:    []byte(pepper),
		AppOrigins:   origins,
		CookieSecure: env != "local" && env != "test",
	}, nil
}

func parseOrigins(raw string) ([]string, error) {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		o := strings.TrimSpace(part)
		if o == "" {
			continue
		}
		u, err := url.Parse(o)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" {
			return nil, fmt.Errorf("APP_ORIGINS entry %q must be scheme://host[:port] with no path", o)
		}
		out = append(out, o)
	}
	if len(out) == 0 {
		return nil, errors.New("APP_ORIGINS must list at least one app origin")
	}
	return out, nil
}

func valueOr(lookup func(string) string, key, fallback string) string {
	if v := lookup(key); v != "" {
		return v
	}
	return fallback
}
