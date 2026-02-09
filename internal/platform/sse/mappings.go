package sse

import (
	"encoding/json"

	"github.com/promeys/promeys-go/internal/platform/kafka"
)

// Mapping defines how a Kafka topic is mapped to an SSE channel/event.
type Mapping struct {
	Topic   string
	Channel string
	Event   string
	Decode  func([]byte) (any, error) // optional; default passes raw JSON
}

// DefaultMappings returns the standard topic-to-SSE mappings for realtime updates.
// Each API instance uses its own consumer group (random UUID) so every replica
// receives every Kafka event and can fan out to its connected SSE clients.
func DefaultMappings() []Mapping {
	return []Mapping{
		// Customer lifecycle
		{Topic: kafka.TopicCustomerCreated, Channel: "customers:updates", Event: "created"},
		{Topic: kafka.TopicCustomerUpdated, Channel: "customers:updates", Event: "updated"},
		{Topic: kafka.TopicCustomerVerified, Channel: "customers:updates", Event: "verified"},
		{Topic: kafka.TopicCustomerSuspended, Channel: "customers:updates", Event: "suspended"},
		{Topic: kafka.TopicCustomerKYCUpdated, Channel: "customers:updates", Event: "kyc_updated"},
		{Topic: kafka.TopicCustomerStatusChanged, Channel: "customers:updates", Event: "status_changed"},
		{Topic: kafka.TopicCustomerDeleted, Channel: "customers:updates", Event: "deleted"},

		// Business lifecycle
		{Topic: kafka.TopicBusinessCreated, Channel: "businesses:updates", Event: "created"},
		{Topic: kafka.TopicBusinessUpdated, Channel: "businesses:updates", Event: "updated"},
		{Topic: kafka.TopicBusinessVerified, Channel: "businesses:updates", Event: "verified"},
		{Topic: kafka.TopicBusinessSuspended, Channel: "businesses:updates", Event: "suspended"},
	}
}

// defaultDecode passes the raw Kafka message value through as-is.
func defaultDecode(data []byte) (any, error) {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		// If not valid JSON, return as string
		return string(data), nil
	}
	return v, nil
}
