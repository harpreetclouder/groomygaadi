package testharness_test

import (
	"net/http"
	"testing"

	"github.com/groomygaadi/api/internal/testharness"
)

func TestStaticOTPSignsInWith12345(t *testing.T) {
	t.Parallel()
	env := testharness.NewEnv(t)
	env.Identity.UseStaticOTP("12345")

	client := env.AnonClient()
	client.Post(t, "/v1/auth/otp/request", map[string]any{
		"phone_e164": "+919811155501",
		"audience":   "CUSTOMER",
	}).MustStatus(t, http.StatusAccepted)

	verified := client.Post(t, "/v1/auth/otp/verify", map[string]any{
		"phone_e164": "+919811155501",
		"audience":   "CUSTOMER",
		"code":       "12345",
	}).MustStatus(t, http.StatusOK).JSON(t)
	if verified["id"] == nil {
		t.Fatalf("static OTP login returned no user: %+v", verified)
	}
}
