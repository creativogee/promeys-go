package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/config"
	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// OutboxEntry represents a message in the outbox table.
type OutboxEntry struct {
	ID          string          `json:"id"`
	Topic       string          `json:"topic"`
	Entity      string          `json:"entity"`
	EntityID    string          `json:"entity_id"`
	Payload     json.RawMessage `json:"payload"`
	Headers     json.RawMessage `json:"headers"`
	Status      string          `json:"status"`
	Attempts    int             `json:"attempts"`
	LastError   *string         `json:"last_error,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	ProcessedAt *time.Time      `json:"processed_at,omitempty"`
}

// OutboxStatus represents the status of an outbox entry.
const (
	OutboxStatusPending      = "pending"
	OutboxStatusProcessing   = "processing"
	OutboxStatusCompleted    = "completed"
	OutboxStatusFailed       = "failed"
	OutboxStatusDeadLettered = "dead_lettered"
)

// Outbox provides methods for writing to the outbox table.
type Outbox struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewOutbox creates a new outbox service.
func NewOutbox(db *postgres.DB, logger *zap.Logger) *Outbox {
	return &Outbox{
		db:     db,
		logger: logger,
	}
}

// Append appends a message to the outbox table. Pass a non-nil tx to append within a transaction; pass nil to append without a transaction (e.g. cron).
func (o *Outbox) Append(ctx context.Context, tx *postgres.Tx, topic string, entity string, entityID string, payload interface{}, headers map[string]string) error {
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	headersJSON, err := json.Marshal(headers)
	if err != nil {
		return fmt.Errorf("marshal headers: %w", err)
	}

	query := `
		INSERT INTO service_outbox (id, topic, entity, entity_id, payload, headers, status, attempts, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
	`
	args := []interface{}{idgen.New(), topic, entity, entityID, payloadJSON, headersJSON, OutboxStatusPending, 0}

	if tx != nil {
		_, err = tx.ExecContext(ctx, query, args...)
	} else {
		_, err = o.db.ExecContext(ctx, query, args...)
	}
	if err != nil {
		return fmt.Errorf("insert outbox entry: %w", err)
	}

	return nil
}

// OutboxWorker polls and processes outbox entries.
type OutboxWorker struct {
	db       *postgres.DB
	producer *Producer
	dlq      *DLQPublisher
	cfg      config.OutboxConfig
	logger   *zap.Logger
	cancel   context.CancelFunc
}

// NewOutboxWorker creates a new outbox worker.
func NewOutboxWorker(db *postgres.DB, producer *Producer, cfg config.OutboxConfig, logger *zap.Logger) *OutboxWorker {
	// Create DLQ publisher with default config
	dlqConfig := DefaultDLQConfig()
	dlq := NewDLQPublisher(producer, dlqConfig, logger)

	return &OutboxWorker{
		db:       db,
		producer: producer,
		dlq:      dlq,
		cfg:      cfg,
		logger:   logger,
	}
}

// Start begins polling and processing outbox entries.
func (w *OutboxWorker) Start(ctx context.Context) {
	ctx, w.cancel = context.WithCancel(ctx)

	w.logger.Info("outbox worker started",
		zap.Duration("poll_interval", w.cfg.PollInterval),
		zap.Int("batch_size", w.cfg.BatchSize),
	)

	ticker := time.NewTicker(w.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("outbox worker stopped")
			return
		case <-ticker.C:
			if err := w.processBatch(ctx); err != nil {
				w.logger.Error("process outbox batch failed", zap.Error(err))
			}
		}
	}
}

// Stop stops the outbox worker.
func (w *OutboxWorker) Stop() {
	if w.cancel != nil {
		w.cancel()
	}
}

// processBatch processes a batch of outbox entries.
func (w *OutboxWorker) processBatch(ctx context.Context) error {
	// Fetch pending entries
	entries, err := w.fetchPendingEntries(ctx)
	if err != nil {
		return fmt.Errorf("fetch pending entries: %w", err)
	}

	if len(entries) == 0 {
		return nil
	}

	w.logger.Debug("processing outbox entries", zap.Int("count", len(entries)))

	for _, entry := range entries {
		if err := w.processEntry(ctx, entry); err != nil {
			w.logger.Error("process outbox entry failed",
				zap.String("id", entry.ID),
				zap.Error(err),
			)
			continue
		}
	}

	return nil
}

// fetchPendingEntries fetches pending outbox entries.
func (w *OutboxWorker) fetchPendingEntries(ctx context.Context) ([]OutboxEntry, error) {
	query := `
		UPDATE service_outbox
		SET status = $1, attempts = attempts + 1
		WHERE id IN (
			SELECT id FROM service_outbox
			WHERE status = $2 OR (status = $3 AND attempts < 5)
			ORDER BY created_at ASC
			LIMIT $4
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, topic, entity, entity_id, payload, headers, status, attempts, last_error, created_at, processed_at
	`

	rows, err := w.db.QueryContext(ctx, query,
		OutboxStatusProcessing,
		OutboxStatusPending,
		OutboxStatusFailed,
		w.cfg.BatchSize,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []OutboxEntry
	for rows.Next() {
		var e OutboxEntry
		err := rows.Scan(
			&e.ID, &e.Topic, &e.Entity, &e.EntityID, &e.Payload, &e.Headers,
			&e.Status, &e.Attempts, &e.LastError, &e.CreatedAt, &e.ProcessedAt,
		)
		if err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}

	return entries, rows.Err()
}

// processEntry processes a single outbox entry.
func (w *OutboxWorker) processEntry(ctx context.Context, entry OutboxEntry) error {
	// Parse headers
	var headers map[string]string
	if len(entry.Headers) > 0 {
		if err := json.Unmarshal(entry.Headers, &headers); err != nil {
			headers = make(map[string]string)
		}
	}

	// One Kafka message per outbox row: key must be unique so downstream consumers
	// (e.g. notification inbox idempotency) do not collapse distinct payloads that share
	// the same entity/entity_id (in_app + push for the same token_request).
	kafkaKey := entry.ID

	// Publish to Kafka
	err := w.producer.Publish(ctx, Message{
		Topic:   entry.Topic,
		Key:     kafkaKey,
		Payload: entry.Payload,
		Headers: headers,
	})
	if err != nil {
		errStr := err.Error()

		// Check if we should send to DLQ (max retries exceeded)
		if w.dlq.ShouldSendToDLQ(entry.Attempts) {
			dlqMsg := DLQMessage{
				OriginalTopic:   entry.Topic,
				OriginalKey:     kafkaKey,
				OriginalPayload: entry.Payload,
				OriginalHeaders: headers,
				FailureReason:   errStr,
				Attempts:        entry.Attempts,
				FirstAttempt:    entry.CreatedAt,
				LastAttempt:     time.Now(),
				OutboxID:        entry.ID,
				Source:          "outbox-worker",
			}

			if dlqErr := w.dlq.Publish(ctx, dlqMsg); dlqErr != nil {
				w.logger.Error("failed to publish to DLQ",
					zap.String("outbox_id", entry.ID),
					zap.Error(dlqErr),
				)
			}

			// Mark as dead-lettered
			_, updateErr := w.db.ExecContext(ctx, `
				UPDATE service_outbox
				SET status = $1, last_error = $2, processed_at = NOW()
				WHERE id = $3
			`, OutboxStatusDeadLettered, errStr, entry.ID)
			if updateErr != nil {
				w.logger.Error("failed to update outbox entry status", zap.Error(updateErr))
			}

			return err
		}

		// Mark as failed (will retry)
		_, updateErr := w.db.ExecContext(ctx, `
			UPDATE service_outbox
			SET status = $1, last_error = $2
			WHERE id = $3
		`, OutboxStatusFailed, errStr, entry.ID)
		if updateErr != nil {
			w.logger.Error("failed to update outbox entry status", zap.Error(updateErr))
		}
		return err
	}

	// Mark as completed
	_, err = w.db.ExecContext(ctx, `
		UPDATE service_outbox
		SET status = $1, processed_at = NOW()
		WHERE id = $2
	`, OutboxStatusCompleted, entry.ID)

	return err
}
