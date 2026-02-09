// Package email provides a provider abstraction for email delivery.
// Supports Resend (now) and SMTP (future) through a unified interface.
package email

import (
	"context"
	"fmt"
)

// Provider defines the interface for email delivery providers.
// Implementations: ResendProvider (now), SMTPProvider (future).
type Provider interface {
	// Name returns the provider identifier (resend, smtp, noop).
	Name() string

	// Send sends an email to the given recipient.
	// Returns error if delivery fails.
	Send(ctx context.Context, message *Message) error
}

// Message represents an email payload.
type Message struct {
	To          string            // Primary recipient
	Cc          []string          // CC recipients
	Bcc         []string          // BCC recipients
	Subject     string            // Email subject
	Text        string            // Plain text body
	HTML        string            // HTML body
	From        string            // Sender (uses default if empty)
	ReplyTo     string            // Reply-to address
	Attachments []Attachment      // Attachments
	Headers     map[string]string // Custom headers
}

// Attachment represents an email attachment.
type Attachment struct {
	Filename    string
	ContentType string
	Content     []byte
}

// Config holds provider-specific configuration.
type Config struct {
	Provider string // "resend", "smtp", or "noop"

	// Resend-specific
	APIKey string
	From   string // Default sender

	// SMTP-specific (future)
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
}

// New creates a Provider based on config.
func New(cfg Config) (Provider, error) {
	switch cfg.Provider {
	case "resend":
		return NewResendProvider(cfg.APIKey, cfg.From), nil
	case "smtp":
		return nil, fmt.Errorf("SMTP provider not yet implemented")
	case "", "noop":
		return NewNoopProvider(), nil
	default:
		return nil, fmt.Errorf("unknown email provider: %s", cfg.Provider)
	}
}
