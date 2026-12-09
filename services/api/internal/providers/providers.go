// Package providers defines the outbound-provider ports. Adapters live in subpackages (sandbox today;
// SMS, WhatsApp, voice and payment adapters in later sprints). See ADR-012.
package providers

import (
	"context"
	"time"
)

// OTPMessage is one login code to deliver. The plaintext code exists only in memory and in the adapter call.
type OTPMessage struct {
	PhoneE164 string
	Audience  string
	Code      string
	ExpiresAt time.Time
}

// OTPSender delivers login codes and returns a provider reference for the delivery log.
type OTPSender interface {
	SendOTP(ctx context.Context, msg OTPMessage) (deliveryRef string, err error)
}
