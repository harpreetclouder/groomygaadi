package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/groomygaadi/api/internal/identity"
)

// OAuthStart begins Google or Apple sign-in. In local and test, a provider without credentials
// signs in a sandbox customer immediately. Production never does that.
func (s *Server) OAuthStart(w http.ResponseWriter, r *http.Request) {
	provider := chi.URLParam(r, "provider")
	next := identity.SafeNextPath(r.URL.Query().Get("next"))
	if provider != "google" && provider != "apple" {
		s.redirectLogin(w, r, "oauth_failed", next)
		return
	}
	switch s.d.Identity.OAuthMode(provider) {
	case "live":
		start, err := s.d.Identity.BeginOAuth(provider, next, time.Now())
		if err != nil {
			slog.ErrorContext(r.Context(), "oauth start failed", "provider", provider, "error", err)
			s.redirectLogin(w, r, "oauth_failed", next)
			return
		}
		s.setOAuthStateCookie(w, start)
		http.Redirect(w, r, start.AuthURL, http.StatusSeeOther)
	case "sandbox":
		login, err := s.d.Identity.SandboxCustomerLogin(r.Context(), provider, clientIP(r), r.UserAgent())
		if err != nil {
			slog.ErrorContext(r.Context(), "oauth sandbox login failed", "provider", provider, "error", err)
			s.redirectLogin(w, r, "oauth_failed", next)
			return
		}
		s.setSessionCookie(w, login.Token, login.ExpiresAt)
		http.Redirect(w, r, next, http.StatusSeeOther)
	default:
		s.redirectLogin(w, r, "oauth_unavailable", next)
	}
}

// OAuthCallback completes the provider redirect. Apple posts the form; Google redirects with a query.
func (s *Server) OAuthCallback(w http.ResponseWriter, r *http.Request) {
	provider := chi.URLParam(r, "provider")
	if err := r.ParseForm(); err != nil {
		s.redirectLogin(w, r, "oauth_failed", "/account")
		return
	}
	next := "/account"
	if providerErr := r.Form.Get("error"); providerErr != "" {
		code := "oauth_failed"
		if providerErr == "access_denied" {
			code = "oauth_denied"
		}
		s.clearOAuthStateCookie(w, provider)
		s.redirectLogin(w, r, code, next)
		return
	}
	cookie, err := r.Cookie(identity.OAuthStateCookie)
	if err != nil {
		s.redirectLogin(w, r, "oauth_failed", next)
		return
	}
	verifier, dest, err := s.d.Identity.OpenOAuthState(cookie.Value, provider, r.Form.Get("state"), time.Now())
	if err != nil {
		s.clearOAuthStateCookie(w, provider)
		s.redirectLogin(w, r, "oauth_failed", next)
		return
	}
	next = dest
	profile, err := s.d.Identity.ExchangeOAuth(r.Context(), provider, r.Form.Get("code"), verifier)
	if err != nil {
		slog.ErrorContext(r.Context(), "oauth exchange failed", "provider", provider, "error", err)
		s.clearOAuthStateCookie(w, provider)
		s.redirectLogin(w, r, "oauth_failed", next)
		return
	}
	if profile.Name == "" {
		profile.Name = identity.AppleUserName(r.Form.Get("user"))
	}
	s.clearOAuthStateCookie(w, provider)
	s.finishOAuth(w, r, profile, next)
}

func (s *Server) finishOAuth(w http.ResponseWriter, r *http.Request, profile identity.OAuthIdentity, next string) {
	login, err := s.d.Identity.LoginCustomerOAuth(r.Context(), profile, clientIP(r), r.UserAgent())
	if errors.Is(err, identity.ErrOAuthNeedsPhone) {
		pending, sealErr := s.d.Identity.SealOAuthPending(profile, time.Now())
		if sealErr != nil {
			s.redirectLogin(w, r, "oauth_failed", next)
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name: identity.OAuthPendingCookie, Value: pending, Path: "/",
			MaxAge: int((15 * time.Minute).Seconds()), Expires: time.Now().Add(15 * time.Minute),
			HttpOnly: true, Secure: s.d.CookieSecure, SameSite: http.SameSiteLaxMode,
		})
		s.redirectLogin(w, r, "", next, "link", "phone")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "oauth login failed", "provider", profile.Provider, "error", err)
		s.redirectLogin(w, r, "oauth_failed", next)
		return
	}
	s.clearPendingCookie(w)
	s.setSessionCookie(w, login.Token, login.ExpiresAt)
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *Server) setOAuthStateCookie(w http.ResponseWriter, start identity.OAuthStart) {
	sameSite := http.SameSiteLaxMode
	secure := s.d.CookieSecure
	if start.SameSiteNone {
		// Apple posts the callback from appleid.apple.com. Lax cookies are not sent on that POST.
		sameSite = http.SameSiteNoneMode
		secure = true
	}
	http.SetCookie(w, &http.Cookie{
		Name: identity.OAuthStateCookie, Value: start.StateCookie, Path: "/",
		MaxAge: 600, Expires: time.Now().Add(10 * time.Minute),
		HttpOnly: true, Secure: secure, SameSite: sameSite,
	})
}

func (s *Server) clearOAuthStateCookie(w http.ResponseWriter, provider string) {
	sameSite := http.SameSiteLaxMode
	secure := s.d.CookieSecure
	if provider == "apple" {
		sameSite = http.SameSiteNoneMode
		secure = true
	}
	http.SetCookie(w, &http.Cookie{
		Name: identity.OAuthStateCookie, Value: "", Path: "/",
		Expires: time.Unix(0, 0), MaxAge: -1,
		HttpOnly: true, Secure: secure, SameSite: sameSite,
	})
}

func (s *Server) clearPendingCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: identity.OAuthPendingCookie, Value: "", Path: "/",
		Expires: time.Unix(0, 0), MaxAge: -1,
		HttpOnly: true, Secure: s.d.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) redirectLogin(w http.ResponseWriter, r *http.Request, code, next string, extra ...string) {
	q := url.Values{}
	q.Set("next", identity.SafeNextPath(next))
	if code != "" {
		q.Set("error", code)
	}
	for i := 0; i+1 < len(extra); i += 2 {
		q.Set(extra[i], extra[i+1])
	}
	http.Redirect(w, r, "/login?"+q.Encode(), http.StatusSeeOther)
}
