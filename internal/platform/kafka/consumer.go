package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/IBM/sarama"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/config"
	"github.com/promeys/promeys-go/internal/platform/tracing"
)

// Handler processes a Kafka message.
type Handler func(ctx context.Context, msg *ReceivedMessage) error

// ReceivedMessage represents a received Kafka message.
type ReceivedMessage struct {
	Topic     string
	Partition int32
	Offset    int64
	Key       string
	Value     []byte
	Headers   map[string]string
}

// Unmarshal unmarshals the message value into the given destination.
func (m *ReceivedMessage) Unmarshal(dest interface{}) error {
	return json.Unmarshal(m.Value, dest)
}

// TraceID returns the trace ID from the message headers.
func (m *ReceivedMessage) TraceID() string {
	return m.Headers[tracing.KafkaTraceID]
}

// SpanID returns the span ID from the message headers.
func (m *ReceivedMessage) SpanID() string {
	return m.Headers[tracing.KafkaSpanID]
}

// Consumer wraps the Kafka consumer group.
type Consumer struct {
	client   sarama.ConsumerGroup
	handlers map[string]Handler
	logger   *zap.Logger
	wg       sync.WaitGroup
	cancel   context.CancelFunc
}

// NewConsumer creates a new Kafka consumer.
func NewConsumer(cfg config.KafkaConfig, logger *zap.Logger) (*Consumer, error) {
	config := sarama.NewConfig()
	config.Consumer.Group.Rebalance.GroupStrategies = []sarama.BalanceStrategy{sarama.NewBalanceStrategyRoundRobin()}
	config.Consumer.Offsets.Initial = sarama.OffsetNewest
	config.ClientID = cfg.ClientID

	client, err := sarama.NewConsumerGroup(cfg.Brokers, cfg.GroupID, config)
	if err != nil {
		return nil, fmt.Errorf("create kafka consumer group: %w", err)
	}

	logger.Info("kafka consumer connected",
		zap.Strings("brokers", cfg.Brokers),
		zap.String("group_id", cfg.GroupID),
	)

	return &Consumer{
		client:   client,
		handlers: make(map[string]Handler),
		logger:   logger,
	}, nil
}

// Close closes the Kafka consumer.
func (c *Consumer) Close() error {
	c.logger.Info("closing kafka consumer")
	if c.cancel != nil {
		c.cancel()
	}
	c.wg.Wait()
	return c.client.Close()
}

// Subscribe registers a handler for a topic.
func (c *Consumer) Subscribe(topic string, handler Handler) {
	c.handlers[topic] = handler
	c.logger.Info("subscribed to topic", zap.String("topic", topic))
}

// Start begins consuming messages from all subscribed topics.
func (c *Consumer) Start(ctx context.Context) error {
	if len(c.handlers) == 0 {
		return fmt.Errorf("no handlers registered")
	}

	ctx, c.cancel = context.WithCancel(ctx)

	topics := make([]string, 0, len(c.handlers))
	for topic := range c.handlers {
		topics = append(topics, topic)
	}

	handler := &consumerGroupHandler{
		handlers: c.handlers,
		logger:   c.logger,
	}

	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for {
			if err := c.client.Consume(ctx, topics, handler); err != nil {
				c.logger.Error("consumer error", zap.Error(err))
			}
			if ctx.Err() != nil {
				return
			}
		}
	}()

	return nil
}

// consumerGroupHandler implements sarama.ConsumerGroupHandler.
type consumerGroupHandler struct {
	handlers map[string]Handler
	logger   *zap.Logger
}

func (h *consumerGroupHandler) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *consumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *consumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		handler, ok := h.handlers[msg.Topic]
		if !ok {
			continue
		}

		// Build headers map
		headers := make(map[string]string)
		for _, header := range msg.Headers {
			headers[string(header.Key)] = string(header.Value)
		}

		// Extract trace context from Kafka headers
		ctx := tracing.ExtractFromKafkaHeaders(headers)
		// Start a new span for this message processing
		ctx, span := tracing.StartSpan(ctx, "kafka.consume."+msg.Topic)
		span.SetTag("kafka.topic", msg.Topic)
		span.SetTag("kafka.partition", fmt.Sprintf("%d", msg.Partition))
		span.SetTag("kafka.offset", fmt.Sprintf("%d", msg.Offset))

		receivedMsg := &ReceivedMessage{
			Topic:     msg.Topic,
			Partition: msg.Partition,
			Offset:    msg.Offset,
			Key:       string(msg.Key),
			Value:     msg.Value,
			Headers:   headers,
		}

		if err := handler(ctx, receivedMsg); err != nil {
			span.SetError(err)
			span.End()
			h.logger.Error("handler error",
				zap.String("topic", msg.Topic),
				zap.Int32("partition", msg.Partition),
				zap.Int64("offset", msg.Offset),
				zap.String("trace_id", tracing.GetTraceID(ctx)),
				zap.String("span_id", tracing.GetSpanID(ctx)),
				zap.Error(err),
			)
			// Continue processing other messages
			continue
		}

		span.End()
		h.logger.Debug("message processed",
			zap.String("topic", msg.Topic),
			zap.Int32("partition", msg.Partition),
			zap.Int64("offset", msg.Offset),
			zap.String("trace_id", tracing.GetTraceID(ctx)),
			zap.Int64("duration_ms", span.Duration),
		)

		session.MarkMessage(msg, "")
	}

	return nil
}
