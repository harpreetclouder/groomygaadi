package sandbox

import (
	"errors"
	"testing"
)

func TestSandboxRefusedInProduction(t *testing.T) {
	if _, err := NewOTPSender("production", nil); !errors.Is(err, ErrProductionRefused) {
		t.Fatalf("err = %v, want ErrProductionRefused", err)
	}
}

func TestSandboxAllowedOutsideProduction(t *testing.T) {
	for _, env := range []string{"local", "test", "staging"} {
		if _, err := NewOTPSender(env, nil); err != nil {
			t.Fatalf("env %s: unexpected error %v", env, err)
		}
	}
}
