package notification

import (
	"context"
	"fmt"

	"github.com/promeys/promeys-go/internal/platform/kafka"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// OutboxAppender appends to the transactional outbox (e.g. *kafka.Outbox).
// Defined here so banking can enqueue notifications without importing internal/operations.
type OutboxAppender interface {
	Append(ctx context.Context, tx *postgres.Tx, topic, entity, entityID string, payload interface{}, headers map[string]string) error
}

// InAppEnqueueParams enqueues an in_app notification for async processing.
//
// Flow: API/cron → INSERT service_outbox (topic=notification) → outbox worker → Kafka topic "notification"
// → Notification consumer loads template by template_id, renders Mustache with metadata, INSERT notification.
// No HTML body is sent on the wire—only template identity + metadata.
type InAppEnqueueParams struct {
	TemplateName  string
	Country       string
	RecipientID   string
	RecipientType string
	Metadata      map[string]interface{}
	Entity        string
	EntityID      string
}

// EnqueueInApp validates the template exists, then appends a single outbox row with template_id + metadata only.
func EnqueueInApp(ctx context.Context, svc *Service, ob OutboxAppender, tx *postgres.Tx, p InAppEnqueueParams) error {
	if ob == nil {
		return nil
	}
	tpl, err := svc.GetTemplateByName(ctx, p.TemplateName, TemplateTypeInApp, p.Country)
	if err != nil {
		return fmt.Errorf("notification template %q: %w", p.TemplateName, err)
	}
	meta := p.Metadata
	if meta == nil {
		meta = map[string]interface{}{}
	}
	payload := map[string]any{
		"channel":        "in_app",
		"template_id":    tpl.ID,
		"template_name":  tpl.TemplateName,
		"template_type":  string(tpl.TemplateType),
		"country":        p.Country,
		"recipient_id":   p.RecipientID,
		"recipient_type": p.RecipientType,
		"metadata":       meta,
	}
	if err := ob.Append(ctx, tx, kafka.TopicNotification, p.Entity, p.EntityID, payload, nil); err != nil {
		return fmt.Errorf("append notification outbox: %w", err)
	}
	return nil
}

// PushEnqueueParams enqueues a push notification for async processing.
type PushEnqueueParams struct {
	TemplateName  string
	Country       string
	RecipientID   string
	RecipientType string
	Metadata      map[string]interface{}
	Entity        string
	EntityID      string
	Priority      string // "normal" or "high"
}

// EnqueuePush validates the push template exists, then appends a single outbox row with template_id + metadata.
func EnqueuePush(ctx context.Context, svc *Service, ob OutboxAppender, tx *postgres.Tx, p PushEnqueueParams) error {
	if ob == nil {
		return nil
	}
	tpl, err := svc.GetTemplateByName(ctx, p.TemplateName, TemplateTypePush, p.Country)
	if err != nil {
		return fmt.Errorf("notification template %q: %w", p.TemplateName, err)
	}
	meta := p.Metadata
	if meta == nil {
		meta = map[string]interface{}{}
	}
	if p.Priority != "" {
		meta["priority"] = p.Priority
	}
	payload := map[string]any{
		"channel":        "push",
		"template_id":    tpl.ID,
		"template_name":  tpl.TemplateName,
		"template_type":  string(tpl.TemplateType),
		"country":        p.Country,
		"recipient_id":   p.RecipientID,
		"recipient_type": p.RecipientType,
		"metadata":       meta,
	}
	if err := ob.Append(ctx, tx, kafka.TopicNotification, p.Entity, p.EntityID, payload, nil); err != nil {
		return fmt.Errorf("append push notification outbox: %w", err)
	}
	return nil
}
