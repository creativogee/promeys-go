package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/IBM/sarama"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/config"
	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/resilience"
	"github.com/promeys/promeys-go/internal/platform/tracing"
)

// Producer wraps the Kafka sync producer with circuit breaker.
type Producer struct {
	producer       sarama.SyncProducer
	logger         *zap.Logger
	circuitBreaker *resilience.CircuitBreaker
}

// Message represents a Kafka message to be published.
type Message struct {
	Key     string
	Topic   string
	Payload interface{}
	Headers map[string]string
}

// NewProducer creates a new Kafka producer with circuit breaker.
func NewProducer(cfg config.KafkaConfig, logger *zap.Logger) (*Producer, error) {
	saramaCfg := sarama.NewConfig()
	saramaCfg.Producer.RequiredAcks = sarama.WaitForAll
	saramaCfg.Producer.Retry.Max = 5
	saramaCfg.Producer.Return.Successes = true
	saramaCfg.ClientID = cfg.ClientID

	producer, err := sarama.NewSyncProducer(cfg.Brokers, saramaCfg)
	if err != nil {
		return nil, fmt.Errorf("create kafka producer: %w", err)
	}

	// Create circuit breaker for Kafka producer
	cbConfig := resilience.CircuitBreakerConfig{
		Name:         "kafka-producer",
		MaxRequests:  5,
		Interval:     60 * time.Second,
		Timeout:      30 * time.Second,
		FailureRatio: 0.5,
		MinRequests:  10,
		OnStateChange: func(name string, from, to resilience.State) {
			logger.Warn("circuit breaker state changed",
				zap.String("name", name),
				zap.String("from", from.String()),
				zap.String("to", to.String()),
			)
		},
	}
	cb := resilience.NewCircuitBreaker(cbConfig)

	logger.Info("kafka producer connected",
		zap.Strings("brokers", cfg.Brokers),
		zap.String("circuit_breaker", "enabled"),
	)

	return &Producer{
		producer:       producer,
		logger:         logger,
		circuitBreaker: cb,
	}, nil
}

// Close closes the Kafka producer.
func (p *Producer) Close() error {
	p.logger.Info("closing kafka producer")
	return p.producer.Close()
}

// Publish publishes a message to Kafka with circuit breaker protection.
func (p *Producer) Publish(ctx context.Context, msg Message) error {
	return p.circuitBreaker.Execute(func() error {
		return p.doPublish(ctx, msg)
	})
}

// doPublish performs the actual publish operation.
func (p *Producer) doPublish(ctx context.Context, msg Message) error {
	payload, err := json.Marshal(msg.Payload)
	if err != nil {
		return fmt.Errorf("marshal message payload: %w", err)
	}

	// Merge trace headers with message headers
	allHeaders := tracing.MergeHeaders(ctx, msg.Headers)

	// Build headers
	headers := make([]sarama.RecordHeader, 0, len(allHeaders)+2)
	headers = append(headers,
		sarama.RecordHeader{Key: []byte("message_id"), Value: []byte(idgen.New())},
		sarama.RecordHeader{Key: []byte("timestamp"), Value: []byte(time.Now().UTC().Format(time.RFC3339))},
	)
	for k, v := range allHeaders {
		headers = append(headers, sarama.RecordHeader{Key: []byte(k), Value: []byte(v)})
	}

	// Build message
	kafkaMsg := &sarama.ProducerMessage{
		Topic:   msg.Topic,
		Value:   sarama.ByteEncoder(payload),
		Headers: headers,
	}

	if msg.Key != "" {
		kafkaMsg.Key = sarama.StringEncoder(msg.Key)
	}

	// Send message
	partition, offset, err := p.producer.SendMessage(kafkaMsg)
	if err != nil {
		return fmt.Errorf("send kafka message: %w", err)
	}

	p.logger.Debug("kafka message sent",
		zap.String("topic", msg.Topic),
		zap.Int32("partition", partition),
		zap.Int64("offset", offset),
		zap.String("trace_id", tracing.GetTraceID(ctx)),
	)

	return nil
}

// IsCircuitOpen returns true if the circuit breaker is open.
func (p *Producer) IsCircuitOpen() bool {
	return p.circuitBreaker.State() == resilience.StateOpen
}

// CircuitState returns the current circuit breaker state.
func (p *Producer) CircuitState() string {
	return p.circuitBreaker.State().String()
}

// PublishBatch publishes multiple messages to Kafka with circuit breaker protection.
func (p *Producer) PublishBatch(ctx context.Context, messages []Message) error {
	return p.circuitBreaker.Execute(func() error {
		return p.doPublishBatch(ctx, messages)
	})
}

// doPublishBatch performs the actual batch publish operation.
func (p *Producer) doPublishBatch(ctx context.Context, messages []Message) error {
	kafkaMessages := make([]*sarama.ProducerMessage, 0, len(messages))

	for _, msg := range messages {
		payload, err := json.Marshal(msg.Payload)
		if err != nil {
			return fmt.Errorf("marshal message payload: %w", err)
		}

		// Merge trace headers with message headers
		allHeaders := tracing.MergeHeaders(ctx, msg.Headers)

		headers := make([]sarama.RecordHeader, 0, len(allHeaders)+2)
		headers = append(headers,
			sarama.RecordHeader{Key: []byte("message_id"), Value: []byte(idgen.New())},
			sarama.RecordHeader{Key: []byte("timestamp"), Value: []byte(time.Now().UTC().Format(time.RFC3339))},
		)
		for k, v := range allHeaders {
			headers = append(headers, sarama.RecordHeader{Key: []byte(k), Value: []byte(v)})
		}

		kafkaMsg := &sarama.ProducerMessage{
			Topic:   msg.Topic,
			Value:   sarama.ByteEncoder(payload),
			Headers: headers,
		}

		if msg.Key != "" {
			kafkaMsg.Key = sarama.StringEncoder(msg.Key)
		}

		kafkaMessages = append(kafkaMessages, kafkaMsg)
	}

	if err := p.producer.SendMessages(kafkaMessages); err != nil {
		return fmt.Errorf("send kafka messages: %w", err)
	}

	p.logger.Debug("kafka batch sent",
		zap.Int("count", len(messages)),
		zap.String("trace_id", tracing.GetTraceID(ctx)),
	)

	return nil
}
