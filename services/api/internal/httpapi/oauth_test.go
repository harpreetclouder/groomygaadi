package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/groomygaadi/api/internal/testharness"
)

func TestSandboxGoogleAndAppleSignIn(t *testing.T) {
	e := testharness.NewEnv(t)

	for _, provider := range []string{"google", "apple"} {
		c := e.AnonClient()
		c.HTTP.CheckRedirect = func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}
		res := c.Get(t, "/v1/auth/oauth/"+provider+"/start?next=/account/bookings")
		res.MustStatus(t, http.StatusSeeOther)
		if loc := res.Header.Get("Location"); loc != "/account/bookings" {
			t.Fatalf("%s location = %q", provider, loc)
		}
		profile := c.Get(t, "/v1/me/profile")
		profile.MustStatus(t, http.StatusOK)
		if !strings.Contains(string(profile.Body), provider+".sandbox@groomygaadi.local") {
			t.Fatalf("%s profile = %s", provider, profile.Body)
		}
	}

	again := e.AnonClient()
	again.HTTP.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	again.Get(t, "/v1/auth/oauth/google/start?next=/account").MustStatus(t, http.StatusSeeOther)
	if n := e.Count(t, `SELECT count(*) FROM users WHERE phone_e164 = '+919000000001'`); n != 1 {
		t.Fatalf("google sandbox users = %d", n)
	}
	if n := e.Count(t, `SELECT count(*) FROM oauth_identities`); n != 2 {
		t.Fatalf("oauth identities = %d", n)
	}

	blocked := e.AnonClient()
	blocked.HTTP.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	evil := blocked.Get(t, "/v1/auth/oauth/google/start?next=https://evil.example")
	if loc := evil.Header.Get("Location"); loc != "/account" {
		t.Fatalf("open redirect location = %q", loc)
	}
	unknown := blocked.Get(t, "/v1/auth/oauth/facebook/start")
	if loc := unknown.Header.Get("Location"); !strings.Contains(loc, "error=oauth_failed") {
		t.Fatalf("unknown provider location = %q", loc)
	}
}
