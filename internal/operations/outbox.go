package operations

import (
	"context"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// EventOutbox appends event payloads to the outbox table within a transaction.
// The composition root (e.g. cmd/api) provides an implementation (e.g. kafka.Outbox).
// Operations must not import kafka; this interface keeps the dependency one-way.
type EventOutbox interface {
	Append(ctx context.Context, tx *postgres.Tx, topic, entity, entityID string, payload interface{}, headers map[string]string) error
}
