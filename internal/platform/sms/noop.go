package sms

import (
	"context"
	"log/slog"
)

// NoopProvider is a no-op SMS provider that logs but doesn't send.
type NoopProvider struct{}

// NewNoopProvider creates a new no-op SMS provider.
func NewNoopProvider() *NoopProvider {
	return &NoopProvider{}
}

// Name returns the provider identifier.
func (p *NoopProvider) Name() string {
	return "noop"
}

// Send logs the SMS but doesn't actually send it.
func (p *NoopProvider) Send(ctx context.Context, message *Message) error {
	slog.Info("[NOOP] Would send SMS",
		"to", message.To,
		"text", message.Text,
		"from", message.From,
	)
	return nil
}

// SendOTP logs the OTP SMS but doesn't actually send it.
func (p *NoopProvider) SendOTP(ctx context.Context, message *Message) error {
	slog.Info("[NOOP] Would send OTP SMS",
		"to", message.To,
		"text", message.Text,
		"from", message.From,
	)
	return nil
}
