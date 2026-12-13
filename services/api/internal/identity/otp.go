package identity

import (
	"context"
	"crypto/hmac"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/groomygaadi/api/internal/customers"
	"github.com/groomygaadi/api/internal/platform/audit"
	"github.com/groomygaadi/api/internal/platform/db"
	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/platform/reqid"
	"github.com/groomygaadi/api/internal/providers"
	"github.com/groomygaadi/api/internal/users"
)

// RequestOTP starts a login. For well-formed, non-rate-limited requests it returns nil whether or not a code
// was sent: unknown or ineligible numbers, cooldown hits and successful sends look identical to the client.
func (s *Service) RequestOTP(ctx context.Context, phone, audience, ip, userAgent string) error {
	if !phoneRe.MatchString(phone) {
		return problem.Validation(problem.Field("body.phone_e164", "Use the international format, for example +919876543210."))
	}
	if !validAudience(audience) {
		return problem.Validation(problem.Field("body.audience", "Audience must be CUSTOMER, MECHANIC or STAFF."))
	}
	if err := s.spend(ctx, limitPhoneRequest, phone); err != nil {
		return err
	}
	if err := s.spend(ctx, limitIPRequest, ip); err != nil {
		return err
	}

	_, eligible, err := s.eligible(ctx, s.pool, phone, audience)
	if err != nil {
		return err
	}
	if !eligible {
		return nil
	}

	code, err := newCode()
	if err != nil {
		return err
	}
	if s.staticOTP != "" {
		code = s.staticOTP
	}
	now := time.Now()
	expiresAt := now.Add(otpTTL)
	challengeID := uuid.Must(uuid.NewV7())
	cooling := false

	err = db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		var lastSent time.Time
		err := tx.QueryRow(ctx, `
			SELECT last_sent_at FROM otp_challenges
			WHERE phone_e164 = $1 AND audience = $2 AND status IN ('PENDING', 'LOCKED')
			ORDER BY created_at DESC LIMIT 1 FOR UPDATE`, phone, audience).Scan(&lastSent)
		switch {
		case err == nil:
			if now.Sub(lastSent) < resendCooldown {
				cooling = true
				return nil
			}
		case errors.Is(err, pgx.ErrNoRows):
		default:
			return err
		}

		if _, err := tx.Exec(ctx, `
			UPDATE otp_challenges SET status = 'SUPERSEDED', updated_at = $2
			WHERE phone_e164 = $1 AND audience = $3 AND status IN ('PENDING', 'LOCKED')`,
			phone, now, audience); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO otp_challenges (id, phone_e164, audience, code_hash, channel, status, attempts, max_attempts,
			                            send_count, last_sent_at, expires_at, requested_ip, user_agent, created_at, updated_at)
			VALUES ($1, $2, $3, $4, 'SMS', 'PENDING', 0, $5, 1, $6, $7, NULLIF($8, '')::inet, NULLIF($9, ''), $6, $6)`,
			challengeID, phone, audience, s.codeHash(phone, audience, code), otpMaxAttempts, now, expiresAt,
			ip, userAgent); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Action: "auth.otp_requested", EntityType: "otp_challenge", EntityID: &challengeID,
			IP: ip, UserAgent: userAgent, RequestID: reqid.From(ctx),
		})
	})
	if err != nil {
		return err
	}
	if cooling {
		return nil
	}

	ref, err := s.sender.SendOTP(ctx, providers.OTPMessage{
		PhoneE164: phone, Audience: audience, Code: code, ExpiresAt: expiresAt,
	})
	if err != nil {
		slog.ErrorContext(ctx, "otp delivery failed", "error", err, "request_id", reqid.From(ctx))
		return &problem.Error{
			Status: 503, Code: problem.CodeProviderUnavailable,
			Detail:            "We could not send the code right now. Please try again shortly.",
			RetryAfterSeconds: ResendCooldownSeconds,
		}
	}
	if _, err := s.pool.Exec(ctx, `UPDATE otp_challenges SET delivery_ref = $2 WHERE id = $1`, challengeID, ref); err != nil {
		slog.WarnContext(ctx, "otp delivery reference not stored", "error", err, "request_id", reqid.From(ctx))
	}
	return nil
}

// VerifyOTP checks the newest live challenge. A wrong code increments attempts and locks the challenge at
// otpMaxAttempts. Those counter updates must persist even though the request fails, so the failure is returned
// after the transaction commits.
func (s *Service) VerifyOTP(ctx context.Context, phone, audience, code, deviceLabel, ip, userAgent string, link *OAuthIdentity) (*Login, error) {
	if !phoneRe.MatchString(phone) {
		return nil, problem.Validation(problem.Field("body.phone_e164", "Use the international format, for example +919876543210."))
	}
	if !validAudience(audience) {
		return nil, problem.Validation(problem.Field("body.audience", "Audience must be CUSTOMER, MECHANIC or STAFF."))
	}
	if !codeRe.MatchString(code) {
		return nil, problem.Validation(problem.Field("body.code", "Enter the sign-in code."))
	}
	if err := s.spend(ctx, limitPhoneVerify, phone); err != nil {
		return nil, err
	}
	if err := s.spend(ctx, limitIPVerify, ip); err != nil {
		return nil, err
	}

	var (
		login   *Login
		outcome error
	)
	err := db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		var (
			challengeID uuid.UUID
			codeHash    []byte
			status      string
			attempts    int16
			maxAttempts int16
			expiresAt   time.Time
		)
		err := tx.QueryRow(ctx, `
			SELECT id, code_hash, status, attempts, max_attempts, expires_at FROM otp_challenges
			WHERE phone_e164 = $1 AND audience = $2 AND status IN ('PENDING', 'LOCKED')
			ORDER BY created_at DESC LIMIT 1 FOR UPDATE`, phone, audience).
			Scan(&challengeID, &codeHash, &status, &attempts, &maxAttempts, &expiresAt)
		if errors.Is(err, pgx.ErrNoRows) {
			outcome = errOTPInvalid
			return nil
		}
		if err != nil {
			return err
		}

		now := time.Now()
		if status == "LOCKED" {
			outcome = errOTPLocked
			return nil
		}
		if !now.Before(expiresAt) {
			if _, err := tx.Exec(ctx, `UPDATE otp_challenges SET status = 'EXPIRED', updated_at = $2 WHERE id = $1`,
				challengeID, now); err != nil {
				return err
			}
			outcome = errOTPExpired
			return nil
		}

		if !hmac.Equal(codeHash, s.codeHash(phone, audience, code)) {
			attempts++
			next := "PENDING"
			outcome = errOTPInvalid
			if attempts >= maxAttempts {
				next = "LOCKED"
				outcome = errOTPLocked
			}
			if _, err := tx.Exec(ctx, `UPDATE otp_challenges SET attempts = $2, status = $3, updated_at = $4 WHERE id = $1`,
				challengeID, attempts, next, now); err != nil {
				return err
			}
			return audit.Record(ctx, tx, audit.Entry{
				Action: "auth.otp_verify_failed", Outcome: "FAILURE", EntityType: "otp_challenge", EntityID: &challengeID,
				IP: ip, UserAgent: userAgent, RequestID: reqid.From(ctx),
			})
		}

		// Eligibility is re-checked at verification time: an account may have been suspended since the request.
		userID, eligible, err := s.eligible(ctx, tx, phone, audience)
		if err != nil {
			return err
		}
		if !eligible {
			outcome = errOTPInvalid
			return nil
		}

		if _, err := tx.Exec(ctx,
			`UPDATE otp_challenges SET status = 'VERIFIED', verified_at = $2, updated_at = $2 WHERE id = $1`,
			challengeID, now); err != nil {
			return err
		}

		uid := uuid.Nil
		if userID != nil {
			uid = *userID
		} else {
			if uid, err = users.Create(ctx, tx, phone); err != nil {
				return err
			}
		}
		if audience == AudienceCustomer {
			if err := users.Grant(ctx, tx, uid, "CUSTOMER", nil); err != nil {
				return err
			}
			if _, err := customers.Ensure(ctx, tx, uid); err != nil {
				return err
			}
		}
		if link != nil && audience == AudienceCustomer {
			if err := attachOAuth(ctx, tx, uid, *link, now); err != nil {
				return err
			}
		}
		if err := users.TouchLogin(ctx, tx, uid, now); err != nil {
			return err
		}

		sess, err := createSession(ctx, tx, uid, audience, deviceLabel, ip, userAgent, now)
		if err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &uid, SessionID: &sess.id, Action: "auth.login", EntityType: "user", EntityID: &uid,
			IP: ip, UserAgent: userAgent, RequestID: reqid.From(ctx),
		}); err != nil {
			return err
		}
		summary, err := users.Summarize(ctx, tx, uid)
		if err != nil {
			return err
		}
		login = &Login{Token: sess.token, ExpiresAt: sess.expiresAt, User: summary}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if outcome != nil {
		return nil, outcome
	}
	return login, nil
}
