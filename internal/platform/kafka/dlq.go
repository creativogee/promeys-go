package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"
)

// DLQTopic is the default dead letter queue topic name.
const DLQTopic = "dead-letter-queue"

// DLQMessage represents a message in the dead letter queue.
type DLQMessage struct {
	// Original message details
	OriginalTopic   string            `json:"original_topic"`
	OriginalKey     string            `json:"original_key"`
	OriginalPayload json.RawMessage   `json:"original_payload"`
	OriginalHeaders map[string]string `json:"original_headers,omitempty"`

	// Failure details
	FailureReason string    `json:"failure_reason"`
	Attempts      int       `json:"attempts"`
	FirstAttempt  time.Time `json:"first_attempt"`
	LastAttempt   time.Time `json:"last_attempt"`

	// Metadata
	OutboxID  string    `json:"outbox_id,omitempty"`
	Source    string    `json:"source"` // e.g., "outbox-worker", "consumer"
	Timestamp time.Time `json:"timestamp"`
}

// DLQConfig holds dead letter queue configuration.
type DLQConfig struct {
	Topic      string // DLQ topic name (default: "dead-letter-queue")
	MaxRetries int    // Max retries before sending to DLQ (default: 5)
	Enabled    bool   // Whether DLQ is enabled
}

// DefaultDLQConfig returns default DLQ settings.
func DefaultDLQConfig() DLQConfig {
	return DLQConfig{
		Topic:      DLQTopic,
		MaxRetries: 5,
		Enabled:    true,
	}
}

// DLQPublisher publishes messages to the dead letter queue.
type DLQPublisher struct {
	producer *Producer
	config   DLQConfig
	logger   *zap.Logger
}

// NewDLQPublisher creates a new DLQ publisher.
func NewDLQPublisher(producer *Producer, config DLQConfig, logger *zap.Logger) *DLQPublisher {
	if config.Topic == "" {
		config.Topic = DLQTopic
	}
	if config.MaxRetries == 0 {
		config.MaxRetries = 5
	}

	return &DLQPublisher{
		producer: producer,
		config:   config,
		logger:   logger,
	}
}

// Publish sends a failed message to the dead letter queue.
func (d *DLQPublisher) Publish(ctx context.Context, msg DLQMessage) error {
	if !d.config.Enabled {
		d.logger.Warn("DLQ disabled, message will be lost",
			zap.String("original_topic", msg.OriginalTopic),
			zap.String("failure_reason", msg.FailureReason),
		)
		return nil
	}

	msg.Timestamp = time.Now()

	headers := map[string]string{
		"dlq_original_topic": msg.OriginalTopic,
		"dlq_failure_reason": msg.FailureReason,
		"dlq_attempts":       fmt.Sprintf("%d", msg.Attempts),
		"dlq_source":         msg.Source,
	}

	// Copy original headers with prefix
	for k, v := range msg.OriginalHeaders {
		headers["dlq_original_header_"+k] = v
	}

	err := d.producer.Publish(ctx, Message{
		Topic:   d.config.Topic,
		Key:     msg.OriginalKey,
		Payload: msg,
		Headers: headers,
	})
	if err != nil {
		d.logger.Error("failed to publish to DLQ",
			zap.String("original_topic", msg.OriginalTopic),
			zap.Error(err),
		)
		return fmt.Errorf("publish to dlq: %w", err)
	}

	d.logger.Info("message sent to DLQ",
		zap.String("original_topic", msg.OriginalTopic),
		zap.String("original_key", msg.OriginalKey),
		zap.String("failure_reason", msg.FailureReason),
		zap.Int("attempts", msg.Attempts),
		zap.String("outbox_id", msg.OutboxID),
	)

	return nil
}

// ShouldSendToDLQ returns true if the message should be sent to DLQ.
func (d *DLQPublisher) ShouldSendToDLQ(attempts int) bool {
	return d.config.Enabled && attempts >= d.config.MaxRetries
}

// MaxRetries returns the configured max retries.
func (d *DLQPublisher) MaxRetries() int {
	return d.config.MaxRetries
}

// IsEnabled returns whether DLQ is enabled.
func (d *DLQPublisher) IsEnabled() bool {
	return d.config.Enabled
}
