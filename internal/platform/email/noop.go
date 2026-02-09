package email

import (
	"context"
	"log/slog"
)

// NoopProvider is a no-op email provider that logs but doesn't send.
type NoopProvider struct{}

// NewNoopProvider creates a new no-op email provider.
func NewNoopProvider() *NoopProvider {
	return &NoopProvider{}
}

// Name returns the provider identifier.
func (p *NoopProvider) Name() string {
	return "noop"
}

// Send logs the email but doesn't actually send it.
func (p *NoopProvider) Send(ctx context.Context, message *Message) error {
	slog.Info("[NOOP] Would send email",
		"to", message.To,
		"subject", message.Subject,
		"from", message.From,
	)
	return nil
}
