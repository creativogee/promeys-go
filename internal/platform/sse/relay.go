package sse

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/config"
	"github.com/promeys/promeys-go/internal/platform/kafka"
)

// Relay consumes Kafka topics and broadcasts events to SSE clients via the Broker.
// Each API instance runs its own Relay with a unique consumer group so all replicas
// receive all events (fan-out pattern required for SSE behind a load balancer).
type Relay struct {
	broker   *Broker
	consumer *kafka.Consumer
	logger   *zap.Logger
	mappings []Mapping
}

// NewRelay creates a new SSE relay.
// The consumer should be configured with a unique GroupID per instance (e.g., uuid).
func NewRelay(broker *Broker, cfg config.KafkaConfig, mappings []Mapping, logger *zap.Logger) (*Relay, error) {
	// Ensure each API instance has its own consumer group for fan-out
	if cfg.GroupID == "" {
		cfg.GroupID = fmt.Sprintf("sse-relay-%s", uuid.New().String())
	}

	consumer, err := kafka.NewConsumer(cfg, logger)
	if err != nil {
		return nil, fmt.Errorf("create kafka consumer for relay: %w", err)
	}

	return &Relay{
		broker:   broker,
		consumer: consumer,
		logger:   logger,
		mappings: mappings,
	}, nil
}

// Start begins consuming messages and broadcasting to SSE clients.
func (r *Relay) Start(ctx context.Context) error {
	for _, m := range r.mappings {
		// Capture loop variables for closure
		channel, event := m.Channel, m.Event
		decode := m.Decode
		if decode == nil {
			decode = defaultDecode
		}

		r.consumer.Subscribe(m.Topic, func(ctx context.Context, msg *kafka.ReceivedMessage) error {
			data, err := decode(msg.Value)
			if err != nil {
				r.logger.Warn("failed to decode relay message", zap.String("topic", msg.Topic), zap.Error(err))
				data = msg.Value // fallback to raw bytes
			}

			r.broker.Broadcast(channel, event, data)
			r.logger.Debug("relayed kafka event to sse",
				zap.String("topic", msg.Topic),
				zap.String("channel", channel),
				zap.String("event", event),
			)
			return nil
		})
	}

	if err := r.consumer.Start(ctx); err != nil {
		return fmt.Errorf("start relay consumer: %w", err)
	}

	r.logger.Info("sse relay started", zap.Int("mappings", len(r.mappings)))
	return nil
}

// Close stops the relay and its underlying consumer.
func (r *Relay) Close() error {
	r.logger.Info("closing sse relay")
	return r.consumer.Close()
}
