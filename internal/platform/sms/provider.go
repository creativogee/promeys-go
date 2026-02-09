// Package sms provides a provider abstraction for SMS delivery.
// Supports Termii (now) and Twilio (future) through a unified interface.
package sms

import (
	"context"
	"fmt"
)

// Provider defines the interface for SMS delivery providers.
// Implementations: TermiiProvider (now), TwilioProvider (future).
type Provider interface {
	// Name returns the provider identifier (termii, twilio, noop).
	Name() string

	// Send sends an SMS to the given phone number.
	// Returns error if delivery fails.
	Send(ctx context.Context, message *Message) error

	// SendOTP sends an OTP specifically configured for verification purposes.
	// Some providers have dedicated OTP endpoints with different formatting.
	SendOTP(ctx context.Context, message *Message) error
}

// Message represents an SMS payload.
type Message struct {
	To      string // Phone number (E.164 format preferred)
	Text    string // Message body
	From    string // Sender ID (uses default if empty)
	Type    string // Message type: "plain", "unicode", "otp"
	Channel string // Delivery channel: "generic", "dnd", "whatsapp"
}

// OTPResult contains the result of an OTP send operation.
type OTPResult struct {
	PinID   string // Provider-specific OTP ID for verification
	Message string // Status message
}

// Config holds provider-specific configuration.
type Config struct {
	Provider string // "termii", "twilio", or "noop"

	// Termii-specific
	APIKey   string
	SenderID string
	BaseURL  string

	// Twilio-specific (future)
	AccountSID string
	AuthToken  string
	FromNumber string
}

// New creates a Provider based on config.
func New(cfg Config) (Provider, error) {
	switch cfg.Provider {
	case "termii":
		return NewTermiiProvider(cfg.APIKey, cfg.SenderID, cfg.BaseURL), nil
	case "twilio":
		return nil, fmt.Errorf("Twilio provider not yet implemented")
	case "", "noop":
		return NewNoopProvider(), nil
	default:
		return nil, fmt.Errorf("unknown SMS provider: %s", cfg.Provider)
	}
}
