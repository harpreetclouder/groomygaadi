// Package httpmw holds HTTP middleware: request ids, access logs, panic recovery and the CSRF Origin check (ADR-011).
package httpmw

import (
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/google/uuid"

	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/platform/reqid"
)

var validRequestID = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

// RequestID accepts a well-formed inbound X-Request-Id or mints a UUIDv7.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if !validRequestID.MatchString(id) {
			id = uuid.Must(uuid.NewV7()).String()
		}
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r.WithContext(reqid.With(r.Context(), id)))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

// AccessLog logs method, path (no query string), status and latency. Cookies and bodies are never logged.
func AccessLog(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w}
			next.ServeHTTP(sw, r)
			logger.InfoContext(r.Context(), "http request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", sw.status,
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", reqid.From(r.Context()),
			)
		})
	}
}

// Recover turns panics into INTERNAL problem responses.
func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logger.ErrorContext(r.Context(), "panic recovered", "panic", rec, "request_id", reqid.From(r.Context()))
					problem.Write(w, r, problem.Internal())
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// OriginCheck enforces CSRF Origin checks (ADR-011) and emits CORS headers + OPTIONS preflight responses for allowed app origins.
func OriginCheck(allowed map[string]struct{}) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			_, originAllowed := allowed[origin]
			if origin != "" && originAllowed {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Idempotency-Key, X-Request-Id")
				w.Header().Add("Vary", "Origin")
			}

			if r.Method == http.MethodOptions {
				if origin != "" && !originAllowed {
					problem.Write(w, r, problem.Forbidden("This request came from an origin that is not allowed."))
					return
				}
				w.WriteHeader(http.StatusNoContent)
				return
			}

			// Apple Sign In posts the callback from appleid.apple.com. The signed state cookie is the CSRF check.
			if r.Method == http.MethodPost && r.URL.Path == "/v1/auth/oauth/apple/callback" {
				next.ServeHTTP(w, r)
				return
			}

			switch r.Method {
			case http.MethodGet, http.MethodHead:
				next.ServeHTTP(w, r)
				return
			}
			if !originAllowed {
				problem.Write(w, r, problem.Forbidden("This request came from an origin that is not allowed."))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
