package push

import (
	"context"
	"fmt"
)

// NoopProvider is a no-op implementation for testing or when push is disabled.
type NoopProvider struct{}

// NewNoopProvider creates a new no-op provider.
func NewNoopProvider() *NoopProvider {
	return &NoopProvider{}
}

// Name returns the provider identifier.
func (p *NoopProvider) Name() string {
	return "noop"
}

// Send logs the message but doesn't actually send anything.
func (p *NoopProvider) Send(ctx context.Context, message *Message, tokens []string) ([]string, []error) {
	// Simulate success for all tokens
	return tokens, nil
}

// ValidateToken always returns nil (accepts any token).
func (p *NoopProvider) ValidateToken(token string) error {
	if token == "" {
		return fmt.Errorf("token is empty")
	}
	return nil
}
