package kafka

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// InboxStatus represents the processing status of an inbox entry.
type InboxStatus string

const (
	InboxStatusPending   InboxStatus = "pending"
	InboxStatusProcessed InboxStatus = "processed"
	InboxStatusFailed    InboxStatus = "failed"
)

// InboxEntry represents a message in the inbox table (for idempotency).
type InboxEntry struct {
	ID             string          `json:"id"`
	Topic          string          `json:"topic"`
	IdempotencyKey string          `json:"idempotency_key"`
	Payload        json.RawMessage `json:"payload,omitempty"`
	Status         InboxStatus     `json:"status"`
	Error          *string         `json:"error,omitempty"`
	ProcessedAt    *time.Time      `json:"processed_at,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}

// Inbox provides idempotency for message processing.
type Inbox struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewInbox creates a new inbox service.
func NewInbox(db *postgres.DB, logger *zap.Logger) *Inbox {
	return &Inbox{
		db:     db,
		logger: logger,
	}
}

// IsProcessed checks if a message has already been processed by idempotency key.
func (i *Inbox) IsProcessed(ctx context.Context, idempotencyKey string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM service_inbox WHERE idempotency_key = $1)`

	var exists bool
	err := i.db.QueryRowContext(ctx, query, idempotencyKey).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check inbox: %w", err)
	}

	return exists, nil
}

// MarkProcessed marks a message as processed by idempotency key.
func (i *Inbox) MarkProcessed(ctx context.Context, idempotencyKey, topic string) error {
	query := `
		INSERT INTO service_inbox (id, idempotency_key, topic, payload, status, processed_at)
		VALUES ($1, $2, $3, '{}', 'processed', NOW())
		ON CONFLICT (idempotency_key) DO NOTHING
	`

	_, err := i.db.ExecContext(ctx, query, idgen.New(), idempotencyKey, topic)
	if err != nil {
		return fmt.Errorf("mark processed: %w", err)
	}

	return nil
}

// MarkProcessedTx marks a message as processed within a transaction.
func (i *Inbox) MarkProcessedTx(ctx context.Context, tx *postgres.Tx, idempotencyKey, topic string) error {
	query := `
		INSERT INTO service_inbox (id, idempotency_key, topic, payload, status, processed_at)
		VALUES ($1, $2, $3, '{}', 'processed', NOW())
		ON CONFLICT (idempotency_key) DO NOTHING
	`

	_, err := tx.ExecContext(ctx, query, idgen.New(), idempotencyKey, topic)
	if err != nil {
		return fmt.Errorf("mark processed: %w", err)
	}

	return nil
}

// ProcessOnce ensures a message is processed exactly once by idempotency key.
func (i *Inbox) ProcessOnce(ctx context.Context, idempotencyKey, topic string, fn func() error) error {
	processed, err := i.IsProcessed(ctx, idempotencyKey)
	if err != nil {
		return err
	}
	if processed {
		i.logger.Debug("message already processed",
			zap.String("idempotency_key", idempotencyKey),
			zap.String("topic", topic),
		)
		return nil
	}
	if err := fn(); err != nil {
		return err
	}
	return i.MarkProcessed(ctx, idempotencyKey, topic)
}

// CleanupOldEntries removes old inbox entries.
func (i *Inbox) CleanupOldEntries(ctx context.Context, olderThan time.Duration) (int64, error) {
	query := `DELETE FROM service_inbox WHERE processed_at < $1`

	result, err := i.db.ExecContext(ctx, query, time.Now().Add(-olderThan))
	if err != nil {
		return 0, fmt.Errorf("cleanup inbox: %w", err)
	}

	return result.RowsAffected()
}

// CheckProcessed is a helper to check inbox by idempotency key within a transaction.
func CheckProcessed(ctx context.Context, tx *sql.Tx, idempotencyKey string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM service_inbox WHERE idempotency_key = $1)`

	var exists bool
	err := tx.QueryRowContext(ctx, query, idempotencyKey).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check inbox: %w", err)
	}

	return exists, nil
}

// MarkProcessedSQL marks a message as processed by idempotency key within a sql.Tx.
func MarkProcessedSQL(ctx context.Context, tx *sql.Tx, idempotencyKey, topic string) error {
	query := `
		INSERT INTO service_inbox (id, idempotency_key, topic, payload, status, processed_at)
		VALUES ($1, $2, $3, '{}', 'processed', NOW())
		ON CONFLICT (idempotency_key) DO NOTHING
	`

	_, err := tx.ExecContext(ctx, query, idgen.New(), idempotencyKey, topic)
	if err != nil {
		return fmt.Errorf("mark processed: %w", err)
	}

	return nil
}

// AppendParams contains parameters for appending an inbox entry.
type AppendParams struct {
	Topic          string
	IdempotencyKey string
	Payload        json.RawMessage
	Status         InboxStatus
	Error          *string
}

// Get retrieves an inbox entry by idempotency key.
func (i *Inbox) Get(ctx context.Context, idempotencyKey string) (*InboxEntry, error) {
	query := `
		SELECT id, topic, idempotency_key, payload, status, last_error, processed_at, created_at
		FROM service_inbox
		WHERE idempotency_key = $1
	`

	var entry InboxEntry
	err := i.db.QueryRowContext(ctx, query, idempotencyKey).Scan(
		&entry.ID,
		&entry.Topic,
		&entry.IdempotencyKey,
		&entry.Payload,
		&entry.Status,
		&entry.Error,
		&entry.ProcessedAt,
		&entry.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get inbox entry: %w", err)
	}

	return &entry, nil
}

// Append appends an inbox entry with status.
func (i *Inbox) Append(ctx context.Context, params AppendParams) error {
	var processedAt *time.Time
	if params.Status == InboxStatusProcessed {
		now := time.Now()
		processedAt = &now
	}

	query := `
		INSERT INTO service_inbox (id, topic, idempotency_key, payload, status, last_error, processed_at, attempts, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 1, NOW())
		ON CONFLICT (idempotency_key) DO UPDATE SET
			status = EXCLUDED.status,
			last_error = EXCLUDED.last_error,
			processed_at = EXCLUDED.processed_at,
			attempts = service_inbox.attempts + 1
	`

	_, err := i.db.ExecContext(ctx, query,
		idgen.New(),
		params.Topic,
		params.IdempotencyKey,
		params.Payload,
		params.Status,
		params.Error,
		processedAt,
	)
	if err != nil {
		return fmt.Errorf("append inbox entry: %w", err)
	}

	return nil
}

// AppendTx appends an inbox entry within a transaction.
func (i *Inbox) AppendTx(ctx context.Context, tx *postgres.Tx, params AppendParams) error {
	var processedAt *time.Time
	if params.Status == InboxStatusProcessed {
		now := time.Now()
		processedAt = &now
	}

	query := `
		INSERT INTO service_inbox (id, topic, idempotency_key, payload, status, last_error, processed_at, attempts, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 1, NOW())
		ON CONFLICT (idempotency_key) DO UPDATE SET
			status = EXCLUDED.status,
			last_error = EXCLUDED.last_error,
			processed_at = EXCLUDED.processed_at,
			attempts = service_inbox.attempts + 1
	`

	_, err := tx.ExecContext(ctx, query,
		idgen.New(),
		params.Topic,
		params.IdempotencyKey,
		params.Payload,
		params.Status,
		params.Error,
		processedAt,
	)
	if err != nil {
		return fmt.Errorf("append inbox entry: %w", err)
	}

	return nil
}
