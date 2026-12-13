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
	Env                 string
	HTTPAddr            string
	DatabaseURL         string
	OTPProvider         string
	OTPStaticCode       string
	OTPPepper           []byte
	AppOrigins          []string
	CookieSecure        bool
	WebOrigin           string
	GoogleClientID      string
	GoogleClientSecret  string
	AppleClientID       string
	AppleTeamID         string
	AppleKeyID          string
	ApplePrivateKey     string
	NotifyEmailProvider string
	SMTPHost            string
	SMTPPort            string
	SMTPUser            string
	SMTPPassword        string
	SMTPFrom            string
	FormNotifyEmail     string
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
	staticCode := valueOr(lookup, "OTP_STATIC_CODE", "12345")
	switch provider {
	case "sandbox":
		if env == "production" {
			return Config{}, errors.New("OTP_PROVIDER=sandbox is refused when APP_ENV=production: no production OTP provider is configured (ADR-012)")
		}
	case "static":
		if env == "production" {
			return Config{}, errors.New("OTP_PROVIDER=static is refused when APP_ENV=production: connect a paid SMS provider before launch")
		}
		if len(staticCode) < 5 || len(staticCode) > 6 {
			return Config{}, errors.New("OTP_STATIC_CODE must be 5 or 6 digits")
		}
		for _, r := range staticCode {
			if r < '0' || r > '9' {
				return Config{}, errors.New("OTP_STATIC_CODE must be 5 or 6 digits")
			}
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
	webOrigin := lookup("WEB_ORIGIN")
	if webOrigin == "" {
		webOrigin = origins[0]
	} else if _, err := parseOrigins(webOrigin); err != nil {
		return Config{}, fmt.Errorf("WEB_ORIGIN: %w", err)
	}

	googleID, googleSecret := lookup("GOOGLE_OAUTH_CLIENT_ID"), lookup("GOOGLE_OAUTH_CLIENT_SECRET")
	if (googleID == "") != (googleSecret == "") {
		return Config{}, errors.New("GOOGLE_OAUTH_CLIENT_ID and GOOGLE_OAUTH_CLIENT_SECRET must both be set")
	}
	appleID := lookup("APPLE_OAUTH_CLIENT_ID")
	appleTeam := lookup("APPLE_OAUTH_TEAM_ID")
	appleKey := lookup("APPLE_OAUTH_KEY_ID")
	applePEM := strings.ReplaceAll(lookup("APPLE_PRIVATE_KEY"), `\n`, "\n")
	appleSet := 0
	for _, v := range []string{appleID, appleTeam, appleKey, applePEM} {
		if v != "" {
			appleSet++
		}
	}
	if appleSet != 0 && appleSet != 4 {
		return Config{}, errors.New("APPLE_OAUTH_CLIENT_ID, APPLE_OAUTH_TEAM_ID, APPLE_OAUTH_KEY_ID and APPLE_PRIVATE_KEY must all be set")
	}

	emailProvider := lookup("NOTIFY_EMAIL_PROVIDER")
	smtpHost := lookup("SMTP_HOST")
	smtpFrom := lookup("SMTP_FROM")
	if emailProvider == "" {
		switch {
		case smtpHost != "":
			emailProvider = "smtp"
		case env == "production" || env == "staging":
			emailProvider = "unconfigured"
		default:
			emailProvider = "sandbox"
		}
	}
	switch emailProvider {
	case "sandbox":
		if env == "production" || env == "staging" {
			return Config{}, errors.New("NOTIFY_EMAIL_PROVIDER=sandbox is refused when APP_ENV is staging or production")
		}
	case "smtp":
		if smtpHost == "" || smtpFrom == "" {
			return Config{}, errors.New("SMTP_HOST and SMTP_FROM are required when NOTIFY_EMAIL_PROVIDER=smtp")
		}
	case "unconfigured":
	default:
		return Config{}, fmt.Errorf("unsupported NOTIFY_EMAIL_PROVIDER %q", emailProvider)
	}

	return Config{
		Env:                 env,
		HTTPAddr:            valueOr(lookup, "HTTP_ADDR", ":8080"),
		DatabaseURL:         dbURL,
		OTPProvider:         provider,
		OTPStaticCode:       staticCode,
		OTPPepper:           []byte(pepper),
		AppOrigins:          origins,
		CookieSecure:        env != "local" && env != "test",
		WebOrigin:           webOrigin,
		GoogleClientID:      googleID,
		GoogleClientSecret:  googleSecret,
		AppleClientID:       appleID,
		AppleTeamID:         appleTeam,
		AppleKeyID:          appleKey,
		ApplePrivateKey:     applePEM,
		NotifyEmailProvider: emailProvider,
		SMTPHost:            smtpHost,
		SMTPPort:            valueOr(lookup, "SMTP_PORT", "587"),
		SMTPUser:            lookup("SMTP_USER"),
		SMTPPassword:        lookup("SMTP_PASSWORD"),
		SMTPFrom:            smtpFrom,
		FormNotifyEmail:     valueOr(lookup, "FORM_NOTIFY_EMAIL", "hs125689@gmail.com"),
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
