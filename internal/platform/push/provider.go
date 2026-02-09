// Package push provides a provider abstraction for push notifications.
// Supports Expo (now) and FCM (future) through a unified interface.
package push

import (
	"context"
	"fmt"
)

// Provider defines the interface for push notification providers.
// Implementations: ExpoProvider (now), FCMProvider (future).
type Provider interface {
	// Name returns the provider identifier (expo, fcm).
	Name() string

	// Send sends a push notification to the given tokens.
	// Returns successfully delivered tokens and any errors.
	Send(ctx context.Context, message *Message, tokens []string) ([]string, []error)

	// ValidateToken validates a single push token format.
	ValidateToken(token string) error
}

// Message represents a push notification payload.
type Message struct {
	Title    string
	Body     string
	Data     map[string]interface{} // Custom data payload
	Priority string // normal (default) or high
	Sound    string // default or custom sound
	Badge    int    // iOS badge count
}

// Config holds provider-specific configuration.
type Config struct {
	Provider string // "expo" or "fcm"

	// Expo-specific
	ExpoAccessToken string

	// FCM-specific (future)
	FCMCredentialsFile string
	FCMProjectID       string
}

// New creates a Provider based on config.
func New(cfg Config) (Provider, error) {
	switch cfg.Provider {
	case "expo":
		return NewExpoProvider(cfg.ExpoAccessToken), nil
	case "fcm":
		// Future: return NewFCMProvider(...)
		return nil, fmt.Errorf("FCM provider not yet implemented")
	case "", "noop":
		return NewNoopProvider(), nil
	default:
		return nil, fmt.Errorf("unknown push provider: %s", cfg.Provider)
	}
}
