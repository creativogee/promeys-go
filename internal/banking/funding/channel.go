package funding

import "context"

// IChannel defines the interface for funding channels.
// Each channel implementation provides methods for initiating, verifying, and querying funding requests.
type IChannel interface {
	// Channel returns the unique identifier for this funding channel.
	Channel() Channel

	// ChannelName returns the human-readable name for this channel.
	ChannelName() string

	// Initiate initiates a funding request through this channel.
	// For virtual accounts: creates account and returns details.
	// For cards: initiates charge and may return redirect URL.
	// For direct debit: initiates debit from saved mandate.
	// For USSD: generates payment code.
	Initiate(ctx context.Context, params InitiateParams) (*InitiateResult, error)

	// VerifyCompletion verifies that funding was completed successfully.
	// CRITICAL: This method must call the provider's verify API to prevent fraud.
	// Never trust webhooks alone - always verify with provider.
	VerifyCompletion(ctx context.Context, reference string) (*VerificationResult, error)

	// QueryStatus queries the current status of a funding request.
	// Used for polling-based flows (USSD, virtual accounts waiting for payment).
	QueryStatus(ctx context.Context, reference string) (*StatusResult, error)
}

// ChannelRegistry manages funding channel implementations.
type ChannelRegistry struct {
	channels map[Channel]IChannel
}

// NewChannelRegistry creates a new channel registry.
func NewChannelRegistry() *ChannelRegistry {
	return &ChannelRegistry{
		channels: make(map[Channel]IChannel),
	}
}

// Register registers a funding channel implementation.
func (r *ChannelRegistry) Register(channel IChannel) {
	r.channels[channel.Channel()] = channel
}

// Get retrieves a funding channel implementation.
func (r *ChannelRegistry) Get(channel Channel) (IChannel, bool) {
	ch, ok := r.channels[channel]
	return ch, ok
}

// IsSupported checks if a channel is supported.
func (r *ChannelRegistry) IsSupported(channel Channel) bool {
	_, ok := r.channels[channel]
	return ok
}

// ListSupported returns a list of supported channel types.
func (r *ChannelRegistry) ListSupported() []Channel {
	channels := make([]Channel, 0, len(r.channels))
	for ch := range r.channels {
		channels = append(channels, ch)
	}
	return channels
}
