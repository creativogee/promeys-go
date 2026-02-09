package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/nyaruka/phonenumbers"
	"github.com/pgvector/pgvector-go"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/banking/businessaccount"
	"github.com/promeys/promeys-go/internal/banking/customeraccount"
	"github.com/promeys/promeys-go/internal/banking/journal"
	"github.com/promeys/promeys-go/internal/banking/lien"
	"github.com/promeys/promeys-go/internal/banking/notifytemplate"
	"github.com/promeys/promeys-go/internal/banking/pocket"
	"github.com/promeys/promeys-go/internal/banking/points"
	"github.com/promeys/promeys-go/internal/banking/posting"
	"github.com/promeys/promeys-go/internal/banking/schedule"
	"github.com/promeys/promeys-go/internal/banking/sponsor"
	"github.com/promeys/promeys-go/internal/banking/statement"
	"github.com/promeys/promeys-go/internal/banking/wallet"
	"github.com/promeys/promeys-go/internal/operations/notification"
	"github.com/promeys/promeys-go/internal/operations/product"
	"github.com/promeys/promeys-go/internal/platform/embedding"
	"github.com/promeys/promeys-go/internal/platform/email"
	"github.com/promeys/promeys-go/internal/platform/kafka"
	"github.com/promeys/promeys-go/internal/platform/pdf"
	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/promeys/promeys-go/internal/platform/push"
	"github.com/promeys/promeys-go/internal/platform/redis"
	"github.com/promeys/promeys-go/internal/platform/sms"
)

// ConsumerRegistry holds all consumer handlers and their dependencies.
type ConsumerRegistry struct {
	consumer               *kafka.Consumer
	inbox                  *kafka.Inbox
	db                     *postgres.DB
	redis                  *redis.Client
	notificationService    *notification.Service
	pocketService          *pocket.Service
	scheduleService        *schedule.Service
	productService         *product.Service
	pointsService          *points.Service
	sponsorService         *sponsor.Service
	journalService         *journal.Service
	postingService         *posting.Service
	walletService          *wallet.Service
	lienService            *lien.Service
	customerAccountService *customeraccount.Service
	businessAccountService *businessaccount.Service
	embed                  embedding.Provider
	outbox                 *kafka.Outbox
	emailProvider          email.Provider
	smsProvider            sms.Provider
	logger                 *zap.Logger
}

// NewConsumerRegistry creates a new consumer registry.
func NewConsumerRegistry(
	consumer *kafka.Consumer,
	inbox *kafka.Inbox,
	db *postgres.DB,
	redisClient *redis.Client,
	notificationService *notification.Service,
	pocketService *pocket.Service,
	scheduleService *schedule.Service,
	productService *product.Service,
	pointsService *points.Service,
	sponsorService *sponsor.Service,
	journalService *journal.Service,
	postingService *posting.Service,
	walletService *wallet.Service,
	lienService *lien.Service,
	customerAccountService *customeraccount.Service,
	businessAccountService *businessaccount.Service,
	embed embedding.Provider,
	outbox *kafka.Outbox,
	emailProvider email.Provider,
	smsProvider sms.Provider,
	logger *zap.Logger,
) *ConsumerRegistry {
	if embed == nil {
		embed = embedding.NewNoop()
	}
	if emailProvider == nil {
		emailProvider = email.NewNoopProvider()
	}
	if smsProvider == nil {
		smsProvider = sms.NewNoopProvider()
	}
	return &ConsumerRegistry{
		consumer:               consumer,
		inbox:                  inbox,
		db:                     db,
		redis:                  redisClient,
		notificationService:    notificationService,
		pocketService:          pocketService,
		scheduleService:        scheduleService,
		productService:         productService,
		pointsService:          pointsService,
		sponsorService:         sponsorService,
		journalService:         journalService,
		postingService:         postingService,
		walletService:          walletService,
		lienService:            lienService,
		customerAccountService: customerAccountService,
		businessAccountService: businessAccountService,
		embed:                  embed,
		outbox:                 outbox,
		emailProvider:          emailProvider,
		smsProvider:            smsProvider,
		logger:                 logger,
	}
}

// enqueueSystemPlainInApp queues an in_app notification via the transactional outbox (same path as transfer/cron).
func (r *ConsumerRegistry) enqueueSystemPlainInApp(ctx context.Context, country, recipientID, recipientType, entity, entityID, subject, body string, extraMeta map[string]interface{}) error {
	if r.notificationService == nil || r.outbox == nil {
		return nil
	}
	if recipientID == "" {
		return nil
	}
	if country == "" {
		country = "NG"
	}
	meta := map[string]interface{}{
		"subject": subject,
		"body":    body,
	}
	for k, v := range extraMeta {
		meta[k] = v
	}
	return notification.EnqueueInApp(ctx, r.notificationService, r.outbox, nil, notification.InAppEnqueueParams{
		TemplateName:  "system_plain",
		Country:       country,
		RecipientID:   recipientID,
		RecipientType: recipientType,
		Metadata:      meta,
		Entity:        entity,
		EntityID:      entityID,
	})
}

// RegisterAll registers all consumer handlers.
func (r *ConsumerRegistry) RegisterAll() {
	r.consumer.Subscribe(kafka.TopicNotification, r.handleNotification)
	r.consumer.Subscribe(kafka.TopicDocument, r.handleDocument)
	r.consumer.Subscribe(kafka.TopicWallet, r.handleWallet)
	r.consumer.Subscribe(kafka.TopicToken, r.handleToken)
	r.consumer.Subscribe(kafka.TopicCustomerCreated, r.handleCustomerCreated)
	r.consumer.Subscribe(kafka.TopicBusinessCreated, r.handleBusinessCreated)
	r.consumer.Subscribe(kafka.TopicInquiryCreated, r.handleInquiryCreated)
	r.consumer.Subscribe(kafka.TopicCustomerKYCUpdated, r.handleCustomerKYCUpdated)
	r.consumer.Subscribe(kafka.TopicScheduleTriggered, r.handleScheduleTriggered)
	r.consumer.Subscribe(kafka.TopicProduct, r.handleProduct)
	r.consumer.Subscribe(kafka.TopicPoints, r.handlePoints)
	r.consumer.Subscribe(kafka.TopicSponsor, r.handleSponsor)
}

// Start begins consuming messages.
func (r *ConsumerRegistry) Start(ctx context.Context) error {
	return r.consumer.Start(ctx)
}

// getIdempotencyKey extracts the idempotency key from a message.
func getIdempotencyKey(msg *kafka.ReceivedMessage) string {
	if msg.Key != "" {
		return msg.Key
	}
	return fmt.Sprintf("%s-%d-%d", msg.Topic, msg.Partition, msg.Offset)
}

// isProcessed checks if a message has already been processed.
func (r *ConsumerRegistry) isProcessed(ctx context.Context, key string) bool {
	entry, err := r.inbox.Get(ctx, key)
	if err != nil {
		r.logger.Error("failed to check inbox", zap.Error(err))
		return false
	}
	return entry != nil && entry.Status == kafka.InboxStatusProcessed
}

// recordInbox records a message in the inbox.
func (r *ConsumerRegistry) recordInbox(ctx context.Context, topic, key string, payload []byte, status kafka.InboxStatus, err error) {
	var errStr *string
	if err != nil {
		s := err.Error()
		errStr = &s
	}

	if appendErr := r.inbox.Append(ctx, kafka.AppendParams{
		Topic:          topic,
		IdempotencyKey: key,
		Payload:        payload,
		Status:         status,
		Error:          errStr,
	}); appendErr != nil {
		r.logger.Error("failed to append to inbox", zap.Error(appendErr))
	}
}

// =============================================================================
// Notification Consumer
// =============================================================================

// NotificationPayload is the outbox/Kafka message: template identity + metadata only.
// The consumer loads body_template/subject from notification_template and renders Mustache before INSERT.
type NotificationPayload struct {
	Channel        string                 `json:"channel"`
	TemplateID     string                 `json:"template_id,omitempty"`
	TemplateName   string                 `json:"template_name,omitempty"`
	TemplateType   string                 `json:"template_type,omitempty"` // push | in_app | email | sms (default from channel when empty)
	RecipientID    string                 `json:"recipient_id"`
	RecipientType  string                 `json:"recipient_type"`
	RecipientEmail string                 `json:"recipient_email,omitempty"`
	RecipientPhone string                 `json:"recipient_phone,omitempty"`
	Country        string                 `json:"country"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

func (r *ConsumerRegistry) handleNotification(ctx context.Context, msg *kafka.ReceivedMessage) error {
	key := getIdempotencyKey(msg)

	if r.isProcessed(ctx, key) {
		r.logger.Debug("notification already processed", zap.String("key", key))
		return nil
	}

	// Outbox publishes flat JSON; some producers may nest under "payload".
	var payload NotificationPayload
	var nested struct {
		Payload NotificationPayload `json:"payload"`
	}
	if err := json.Unmarshal(msg.Value, &nested); err == nil && nested.Payload.Channel != "" {
		payload = nested.Payload
	} else if err := json.Unmarshal(msg.Value, &payload); err != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return err
	}

	// Route by channel
	var handleErr error
	switch payload.Channel {
	case "in_app":
		handleErr = r.handleInAppNotification(ctx, payload)
	case "email":
		handleErr = r.handleEmailNotification(ctx, payload)
	case "sms":
		handleErr = r.handleSMSNotification(ctx, payload)
	case "push":
		handleErr = r.handlePushNotification(ctx, payload)
	default:
		r.logger.Warn("unknown notification channel", zap.String("channel", payload.Channel))
	}

	if handleErr != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, handleErr)
		return handleErr
	}

	r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
	return nil
}

// handleDocument renders a document template to PDF (chromedp), then enqueues an email on the notification topic
// with the PDF as a base64 attachment (same shape as Nest document.consumer.ts).
func (r *ConsumerRegistry) handleDocument(ctx context.Context, msg *kafka.ReceivedMessage) error {
	key := getIdempotencyKey(msg)

	if r.isProcessed(ctx, key) {
		r.logger.Debug("document message already processed", zap.String("key", key))
		return nil
	}

	docPayload, err := parseDocumentTopicPayload(msg.Value)
	if err != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return err
	}

	if r.notificationService == nil {
		err = fmt.Errorf("notification service not configured")
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return err
	}

	doc := docPayload.Document
	meta := docPayload.Metadata
	if meta == nil {
		meta = map[string]interface{}{}
	}

	docTpl, err := r.notificationService.GetTemplateByName(ctx, doc.TemplateName, notification.TemplateTypeDocument, doc.Country)
	if err != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return fmt.Errorf("load document template: %w", err)
	}

	_, html, err := notification.RenderEmail("", docTpl.BodyTemplate, meta)
	if err != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return fmt.Errorf("render document html: %w", err)
	}

	pdfBytes, err := pdf.HTMLToPDF(ctx, html)
	if err != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return fmt.Errorf("html to pdf: %w", err)
	}

	ref := ""
	if v, ok := meta["reference"].(string); ok {
		ref = v
	}
	if ref == "" {
		ref = doc.Name
	}

	if docPayload.Notification != nil && r.outbox != nil {
		n := docPayload.Notification
		notifTpl, err := r.notificationService.GetTemplateByName(ctx, n.TemplateName, notification.TemplateTypeEmail, n.Country)
		if err != nil {
			r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
			return fmt.Errorf("load statement email template: %w", err)
		}

		emailMeta := make(map[string]interface{}, len(meta)+1)
		for k, v := range meta {
			emailMeta[k] = v
		}
		emailMeta["attachment"] = []map[string]interface{}{
			{
				"data":        base64.StdEncoding.EncodeToString(pdfBytes),
				"filename":    doc.Name,
				"contentType": doc.ContentType,
			},
		}

		recipientID, _ := meta["recipient_id"].(string)
		recipientType, _ := meta["recipient_type"].(string)
		recipientEmail, _ := meta["recipient_email"].(string)
		country, _ := meta["country"].(string)
		if country == "" {
			country = n.Country
		}

		emailPayload := NotificationPayload{
			Channel:        "email",
			TemplateID:     notifTpl.ID,
			TemplateName:   notifTpl.TemplateName,
			TemplateType:   string(notifTpl.TemplateType),
			RecipientID:    recipientID,
			RecipientType:  recipientType,
			RecipientEmail: recipientEmail,
			Country:        country,
			Metadata:       emailMeta,
		}

		if err := r.outbox.Append(ctx, nil, kafka.TopicNotification, "statement", ref, emailPayload, nil); err != nil {
			r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
			return fmt.Errorf("enqueue statement email notification: %w", err)
		}

		r.logger.Info("queued statement email with PDF attachment",
			zap.String("reference", ref),
			zap.String("recipient_email", recipientEmail),
		)
	} else if docPayload.Notification != nil && r.outbox == nil {
		r.logger.Warn("document job has notification but outbox is nil; skipping email enqueue")
	}

	r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
	return nil
}

func parseDocumentTopicPayload(raw []byte) (statement.DocumentTopicPayload, error) {
	var nested struct {
		Payload statement.DocumentTopicPayload `json:"payload"`
	}
	if err := json.Unmarshal(raw, &nested); err == nil && nested.Payload.Document.TemplateName != "" {
		return nested.Payload, nil
	}
	var direct statement.DocumentTopicPayload
	if err := json.Unmarshal(raw, &direct); err != nil {
		return direct, err
	}
	if direct.Document.TemplateName == "" {
		return direct, fmt.Errorf("document payload missing document.template_name")
	}
	return direct, nil
}

// renderNotification loads notification_template by ID or (name+type+country), renders subject and body with Mustache.
func (r *ConsumerRegistry) renderNotification(ctx context.Context, payload NotificationPayload, channel string) (body string, subject string, resolvedTemplateID *string, err error) {
	meta := payload.Metadata

	if meta == nil {
		meta = map[string]interface{}{}
	}
	var tt notification.TemplateType
	switch channel {
	case "email":
		if payload.TemplateType != "" {
			tt = notification.TemplateType(payload.TemplateType)
		} else {
			tt = notification.TemplateTypeEmail
		}
	case "push":
		if payload.TemplateType != "" {
			tt = notification.TemplateType(payload.TemplateType)
		} else {
			tt = notification.TemplateTypePush
		}
	case "in_app":
		if payload.TemplateType != "" {
			tt = notification.TemplateType(payload.TemplateType)
		} else {
			tt = notification.TemplateTypeInApp
		}
	default:
		if payload.TemplateType != "" {
			tt = notification.TemplateType(payload.TemplateType)
		} else {
			tt = notification.TemplateTypeInApp
		}
	}

	var tpl *notification.Template
	if payload.TemplateID != "" {
		tpl, err = r.notificationService.GetTemplate(ctx, payload.TemplateID)

		if err != nil {
			return "", "", nil, fmt.Errorf("load notification template by id: %w", err)
		}
	} else if payload.TemplateName != "" && payload.Country != "" {
		tpl, err = r.notificationService.GetTemplateByName(ctx, payload.TemplateName, tt, payload.Country)

		if err != nil {
			return "", "", nil, fmt.Errorf("load notification template by name: %w", err)
		}
	} else {
		return "", "", nil, fmt.Errorf("notification payload requires template_id or (template_name and country)")
	}

	tid := tpl.ID
	subjectTpl := ""

	if tpl.Subject != nil {
		subjectTpl = *tpl.Subject
	}

	subject, body, err = notification.RenderEmail(subjectTpl, tpl.BodyTemplate, meta)

	if err != nil {
		return "", "", nil, err
	}
	return body, subject, &tid, nil
}

func (r *ConsumerRegistry) handleInAppNotification(ctx context.Context, payload NotificationPayload) error {
	body, subjectStr, tplID, err := r.renderNotification(ctx, payload, "in_app")
	if err != nil {
		return err
	}

	// Convert metadata to JSON
	var metadata json.RawMessage
	if payload.Metadata != nil {
		var err error
		metadata, err = json.Marshal(payload.Metadata)
		if err != nil {
			return fmt.Errorf("marshal metadata: %w", err)
		}
	}

	// Prepare pointers
	var templateID, recipientID, subject *string
	var recipientType *notification.RecipientType
	if tplID != nil {
		templateID = tplID
	}
	if payload.RecipientID != "" {
		recipientID = &payload.RecipientID
	}
	if subjectStr != "" {
		subject = &subjectStr
	}
	if payload.RecipientType != "" {
		rt := notification.RecipientType(payload.RecipientType)
		recipientType = &rt
	}

	_, err = r.notificationService.Create(ctx, notification.CreateParams{
		TemplateID:    templateID,
		RecipientID:   recipientID,
		RecipientType: recipientType,
		Channel:       notification.ChannelInApp,
		Priority:      notification.PriorityNormal,
		Country:       payload.Country,
		Subject:       subject,
		Content:       body,
		ContentType:   notification.ContentTypeHTML,
		Metadata:      metadata,
	})
	if err != nil {
		return fmt.Errorf("create in-app notification: %w", err)
	}

	r.logger.Info("created in-app notification",
		zap.String("recipient_id", payload.RecipientID),
	)
	return nil
}

func (r *ConsumerRegistry) handleEmailNotification(ctx context.Context, payload NotificationPayload) error {
	body, subjectStr, tplID, err := r.renderNotification(ctx, payload, "email")
	if err != nil {
		return err
	}

	// Send email via configured provider
	emailMsg := &email.Message{
		To:      payload.RecipientEmail,
		Subject: subjectStr,
		HTML:    body,
	}

	if err := r.emailProvider.Send(ctx, emailMsg); err != nil {
		r.logger.Error("failed to send email",
			zap.String("to", payload.RecipientEmail),
			zap.String("subject", subjectStr),
			zap.Error(err),
		)
		return fmt.Errorf("send email: %w", err)
	}

	r.logger.Info("email sent successfully",
		zap.String("to", payload.RecipientEmail),
		zap.String("subject", subjectStr),
		zap.String("provider", r.emailProvider.Name()),
	)

	// Create notification record for tracking
	var metadata json.RawMessage
	if payload.Metadata != nil {
		metadata, _ = json.Marshal(payload.Metadata)
	}

	var templateID, recipientID, subject *string
	var recipientType *notification.RecipientType
	if tplID != nil {
		templateID = tplID
	} else if payload.TemplateID != "" {
		templateID = &payload.TemplateID
	}
	if payload.RecipientID != "" {
		recipientID = &payload.RecipientID
	}
	if subjectStr != "" {
		subject = &subjectStr
	}
	if payload.RecipientType != "" {
		rt := notification.RecipientType(payload.RecipientType)
		recipientType = &rt
	}

	_, err = r.notificationService.Create(ctx, notification.CreateParams{
		TemplateID:    templateID,
		RecipientID:   recipientID,
		RecipientType: recipientType,
		Channel:       notification.ChannelEmail,
		Priority:      notification.PriorityNormal,
		Country:       payload.Country,
		Subject:       subject,
		Content:       body,
		ContentType:   notification.ContentTypeHTML,
		Metadata:      metadata,
	})
	if err != nil {
		return fmt.Errorf("create email notification record: %w", err)
	}

	return nil
}

func (r *ConsumerRegistry) handleSMSNotification(ctx context.Context, payload NotificationPayload) error {
	body, _, tplID, err := r.renderNotification(ctx, payload, "sms")
	if err != nil {
		return err
	}

	if payload.RecipientPhone == "" {
		return fmt.Errorf("SMS notification requires recipient_phone")
	}

	// Send SMS via configured provider
	smsMsg := &sms.Message{
		To:   payload.RecipientPhone,
		Text: body,
		Type: "plain",
	}

	if err := r.smsProvider.Send(ctx, smsMsg); err != nil {
		r.logger.Error("failed to send SMS",
			zap.String("to", payload.RecipientPhone),
			zap.Error(err),
		)
		return fmt.Errorf("send SMS: %w", err)
	}

	r.logger.Info("SMS sent successfully",
		zap.String("to", payload.RecipientPhone),
		zap.String("provider", r.smsProvider.Name()),
	)

	// Create notification record for tracking
	var metadata json.RawMessage
	if payload.Metadata != nil {
		metadata, _ = json.Marshal(payload.Metadata)
	}

	var templateID, recipientID *string
	var recipientType *notification.RecipientType
	if tplID != nil {
		templateID = tplID
	} else if payload.TemplateID != "" {
		templateID = &payload.TemplateID
	}
	if payload.RecipientID != "" {
		recipientID = &payload.RecipientID
	}
	if payload.RecipientType != "" {
		rt := notification.RecipientType(payload.RecipientType)
		recipientType = &rt
	}

	_, err = r.notificationService.Create(ctx, notification.CreateParams{
		TemplateID:    templateID,
		RecipientID:   recipientID,
		RecipientType: recipientType,
		Channel:       notification.ChannelSMS,
		Priority:      notification.PriorityNormal,
		Country:       payload.Country,
		Content:       body,
		ContentType:   notification.ContentTypePlain,
		Metadata:      metadata,
	})
	if err != nil {
		return fmt.Errorf("create SMS notification record: %w", err)
	}

	return nil
}

func (r *ConsumerRegistry) handlePushNotification(ctx context.Context, payload NotificationPayload) error {
	body, subjectStr, tplID, err := r.renderNotification(ctx, payload, "push")
	if err != nil {
		return err
	}

	// Get recipient's active push tokens
	if payload.RecipientID == "" || payload.RecipientType == "" {
		return fmt.Errorf("push notification requires recipient_id and recipient_type")
	}

	rt := notification.RecipientType(payload.RecipientType)
	tokens, err := r.notificationService.GetActivePushTokensForRecipient(ctx, payload.RecipientID, rt)
	if err != nil {
		return fmt.Errorf("get push tokens: %w", err)
	}

	if len(tokens) == 0 {
		r.logger.Info("no active push tokens for recipient",
			zap.String("recipient_id", payload.RecipientID),
			zap.String("recipient_type", payload.RecipientType),
		)
		// Still create notification record, but mark as failed
		var metadata json.RawMessage
		if payload.Metadata != nil {
			meta := payload.Metadata
			meta["error"] = "no active push tokens"
			metadata, _ = json.Marshal(meta)
		}

		_, _ = r.notificationService.Create(ctx, notification.CreateParams{
			TemplateID:    tplID,
			RecipientID:   &payload.RecipientID,
			RecipientType: &rt,
			Channel:       notification.ChannelPush,
			Priority:      notification.PriorityNormal,
			Country:       payload.Country,
			Subject:       &subjectStr,
			Content:       body,
			ContentType:   notification.ContentTypePlain,
			Metadata:      metadata,
		})
		return fmt.Errorf("no active push tokens for recipient %s", payload.RecipientID)
	}

	// Group tokens by provider
	tokensByProvider := make(map[string][]string)
	for _, t := range tokens {
		provider := string(t.Provider)
		tokensByProvider[provider] = append(tokensByProvider[provider], t.Token)
	}

	// Build push message
	msg := &push.Message{
		Title:    subjectStr,
		Body:     body,
		Data:     payload.Metadata,
		Priority: "normal",
	}

	// Send via each provider
	var deliveredCount int
	var failedTokens []string
	for providerName, providerTokens := range tokensByProvider {
		provider, err := push.New(push.Config{Provider: providerName})
		if err != nil {
			r.logger.Error("failed to create push provider",
				zap.String("provider", providerName),
				zap.Error(err),
			)
			continue
		}

		delivered, errs := provider.Send(ctx, msg, providerTokens)
		deliveredCount += len(delivered)

		// Handle invalid tokens
		for _, e := range errs {
			if invalidErr, ok := e.(*push.InvalidTokenError); ok {
				// Find and deactivate the token
				for _, t := range tokens {
					if t.Token == invalidErr.Token {
						if err := r.notificationService.DeactivateInvalidToken(ctx, t.ID); err != nil {
							r.logger.Error("failed to deactivate invalid token",
								zap.String("token_id", t.ID),
								zap.Error(err),
							)
						}
					}
				}
				failedTokens = append(failedTokens, invalidErr.Token)
			}
		}
	}

	r.logger.Info("push notification sent",
		zap.String("recipient_id", payload.RecipientID),
		zap.Int("tokens_total", len(tokens)),
		zap.Int("delivered", deliveredCount),
		zap.Int("failed", len(failedTokens)),
	)

	// Create notification record
	var metadata json.RawMessage
	if payload.Metadata != nil {
		metadata, _ = json.Marshal(payload.Metadata)
	}

	_, err = r.notificationService.Create(ctx, notification.CreateParams{
		TemplateID:    tplID,
		RecipientID:   &payload.RecipientID,
		RecipientType: &rt,
		Channel:       notification.ChannelPush,
		Priority:      notification.PriorityNormal,
		Country:       payload.Country,
		Subject:       &subjectStr,
		Content:       body,
		ContentType:   notification.ContentTypePlain,
		Metadata:      metadata,
	})
	if err != nil {
		return fmt.Errorf("create push notification record: %w", err)
	}

	if deliveredCount == 0 {
		return fmt.Errorf("push notification failed to deliver to any token")
	}

	return nil
}

// =============================================================================
// Wallet Consumer
// =============================================================================

// TokenExpiredPayload represents the payload for token expiration events.
// TokenExpiredPayload is used for the old wallet topic events (kept for backward compatibility during transition).
type TokenExpiredPayload struct {
	Type           string  `json:"type"`
	TokenID        string  `json:"token_id"`
	TokenCode      string  `json:"token_code"`
	SenderID       string  `json:"sender_id"`
	SenderWalletID int64   `json:"sender_wallet_id"`
	Amount         float64 `json:"amount"`
	Currency       string  `json:"currency"`
	Country        string  `json:"country"`
}

// TokenEventPayload is used for the new token topic events (pure-lien model).
// Amount is a decimal string for precision.
type TokenEventPayload struct {
	EventType      string `json:"event_type"`
	TokenID        string `json:"token_id"`
	TokenCode      string `json:"token_code"`
	SenderID       string `json:"sender_id"`
	SenderWalletID int64  `json:"sender_wallet_id"`
	Amount         string `json:"amount"` // Decimal string
	Currency       string `json:"currency"`
	Country        string `json:"country"`
	LienReference  string `json:"lien_reference"`
	ExpiredAt      string `json:"expired_at"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (r *ConsumerRegistry) handleWallet(ctx context.Context, msg *kafka.ReceivedMessage) error {
	key := getIdempotencyKey(msg)

	if r.isProcessed(ctx, key) {
		r.logger.Debug("wallet message already processed", zap.String("key", key))
		return nil
	}

	var wrapper struct {
		Type    string          `json:"type"`
		Payload json.RawMessage `json:"payload,omitempty"`
	}
	if err := json.Unmarshal(msg.Value, &wrapper); err != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return err
	}

	var handleErr error
	switch wrapper.Type {
	case "TOKEN_EXPIRED":
		// Legacy wallet topic handling - redirect to token topic handler for lien release
		var payload TokenExpiredPayload
		if wrapper.Payload != nil {
			if err := json.Unmarshal(wrapper.Payload, &payload); err != nil {
				handleErr = err
				break
			}
		} else {
			if err := json.Unmarshal(msg.Value, &payload); err != nil {
				handleErr = err
				break
			}
		}
		handleErr = r.handleTokenExpiredLegacy(ctx, payload)
	default:
		r.logger.Debug("unhandled wallet message type", zap.String("type", wrapper.Type))
	}

	if handleErr != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, handleErr)
		return handleErr
	}

	r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
	return nil
}

// handleToken processes token lifecycle events from the token topic.
func (r *ConsumerRegistry) handleToken(ctx context.Context, msg *kafka.ReceivedMessage) error {
	key := getIdempotencyKey(msg)

	if r.isProcessed(ctx, key) {
		r.logger.Debug("token message already processed", zap.String("key", key))
		return nil
	}

	var payload TokenEventPayload
	if err := json.Unmarshal(msg.Value, &payload); err != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return err
	}

	var handleErr error
	switch payload.EventType {
	case "TOKEN_EXPIRED":
		handleErr = r.handleTokenExpired(ctx, payload)
	default:
		r.logger.Debug("unhandled token event type", zap.String("type", payload.EventType))
	}

	if handleErr != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, handleErr)
		return handleErr
	}

	r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
	return nil
}

// handleTokenExpired processes TOKEN_EXPIRED events from the token topic.
// In the pure-lien model, this releases the lien (no refund journal needed).
func (r *ConsumerRegistry) handleTokenExpired(ctx context.Context, payload TokenEventPayload) error {
	r.logger.Info("processing token expiration lien release",
		zap.String("token_id", payload.TokenID),
		zap.String("token_code", payload.TokenCode),
		zap.String("sender_id", payload.SenderID),
		zap.String("amount", payload.Amount),
		zap.String("currency", payload.Currency),
		zap.String("lien_reference", payload.LienReference),
	)

	// Parse amount from decimal string
	amount, err := decimal.NewFromString(payload.Amount)
	if err != nil {
		return fmt.Errorf("parse amount: %w", err)
	}

	// Idempotency: Check if lien was already released
	// The token service's ReleaseLien is idempotent - if already released, it returns success
	if payload.LienReference == "" {
		r.logger.Warn("token expired without lien reference - nothing to release",
			zap.String("token_id", payload.TokenID),
		)
		return nil
	}

	// Release the lien - this is idempotent
	releaseReason := "Token expired - lien released by async processor"
	if err := r.lienService.ReleaseLien(ctx, payload.LienReference, lien.OwnerTypeCustomer, lien.ReleaseParams{
		ReleasedBy:    "system",
		ReleaseReason: &releaseReason,
	}); err != nil {
		// Check for specific error types
		if strings.Contains(err.Error(), "not found") {
			r.logger.Info("lien already released or not found (idempotent)",
				zap.String("token_id", payload.TokenID),
				zap.String("lien_reference", payload.LienReference),
			)
			// Continue to notification - no hard error
		} else if strings.Contains(err.Error(), "already released") {
			r.logger.Info("lien already released (idempotent)",
				zap.String("token_id", payload.TokenID),
				zap.String("lien_reference", payload.LienReference),
			)
			// Continue to notification - no hard error
		} else {
			// Log and alert for SLO breach (>2 minutes from expiry to lien release)
			r.logger.Error("failed to release lien for expired token",
				zap.String("token_id", payload.TokenID),
				zap.String("lien_reference", payload.LienReference),
				zap.Error(err),
			)
			return fmt.Errorf("release lien: %w", err)
		}
	}

	r.logger.Info("lien released for expired token",
		zap.String("token_id", payload.TokenID),
		zap.String("lien_reference", payload.LienReference),
		zap.String("amount", amount.String()),
	)

	// Notify sender (push) that the token expired and the hold was released
	if payload.SenderID != "" {
		amount, _ := decimal.NewFromString(payload.Amount)
		country := payload.Country
		if country == "" {
			country = "NG"
		}

		meta := map[string]interface{}{
			"token_id":         payload.TokenID,
			"token_code":       payload.TokenCode,
			"amount":           payload.Amount, // Decimal string
			"amount_formatted": notifytemplate.AmountDisplay(amount, payload.Currency),
			"currency":         payload.Currency,
			"expired_at":       payload.ExpiredAt,
		}

		if err := notification.EnqueuePush(ctx, r.notificationService, r.outbox, nil, notification.PushEnqueueParams{
			TemplateName:  "token_expired",
			Country:       country,
			RecipientID:   payload.SenderID,
			RecipientType: "customer",
			Metadata:      meta,
			Entity:        "token",
			EntityID:      payload.TokenID,
			Priority:      "normal",
		}); err != nil {
			r.logger.Warn("failed to enqueue token expired push notification",
				zap.String("token_id", payload.TokenID),
				zap.Error(err),
			)
		}
	}

	r.logger.Info("token expiration lien release processed with notification",
		zap.String("token_id", payload.TokenID),
	)

	return nil
}

// handleTokenExpiredLegacy handles TOKEN_EXPIRED events from the old wallet topic.
// This provides backward compatibility during the transition to the pure-lien model.
// Redirects to the new token topic handler.
func (r *ConsumerRegistry) handleTokenExpiredLegacy(ctx context.Context, payload TokenExpiredPayload) error {
	// Convert to new payload format
	newPayload := TokenEventPayload{
		EventType:      "TOKEN_EXPIRED",
		TokenID:        payload.TokenID,
		TokenCode:      payload.TokenCode,
		SenderID:       payload.SenderID,
		SenderWalletID: payload.SenderWalletID,
		Amount:         decimal.NewFromFloat(payload.Amount).String(),
		Currency:       payload.Currency,
		Country:        payload.Country,
	}

	return r.handleTokenExpired(ctx, newPayload)
}

// =============================================================================
// Customer KYC Updated Consumer (sync kyc_level to CBS customer_account)
// =============================================================================

// CustomerKYCUpdatedPayload is the payload for customer.kyc_updated events.
type CustomerKYCUpdatedPayload struct {
	CustomerID string `json:"customer_id"`
	KYCLevel   int    `json:"kyc_level"`
}

func (r *ConsumerRegistry) handleCustomerKYCUpdated(ctx context.Context, msg *kafka.ReceivedMessage) error {
	key := getIdempotencyKey(msg)

	if r.isProcessed(ctx, key) {
		r.logger.Debug("customer.kyc_updated already processed", zap.String("key", key))
		return nil
	}

	var payload CustomerKYCUpdatedPayload
	if err := json.Unmarshal(msg.Value, &payload); err != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return err
	}

	if payload.CustomerID == "" {
		r.logger.Debug("customer.kyc_updated missing customer_id, skipping")
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
		return nil
	}

	if err := r.customerAccountService.UpdateKYCLevel(ctx, payload.CustomerID, payload.KYCLevel); err != nil {
		r.logger.Error("failed to update customer account kyc level",
			zap.String("customer_id", payload.CustomerID),
			zap.Int("kyc_level", payload.KYCLevel),
			zap.Error(err),
		)
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return fmt.Errorf("update kyc level: %w", err)
	}

	r.logger.Info("customer account kyc level synced",
		zap.String("customer_id", payload.CustomerID),
		zap.Int("kyc_level", payload.KYCLevel),
	)

	r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
	return nil
}

// =============================================================================
// Customer Created Consumer (onboarding: create wallet)
// =============================================================================

// CustomerCreatedPayload is the payload for customer.created events (matches operations/customer.CustomerCreatedPayload).
type CustomerCreatedPayload struct {
	CustomerID  string  `json:"customer_id"`
	PhoneNumber string  `json:"phone_number"`
	Country     string  `json:"country"`
	Email       *string `json:"email,omitempty"`
	FirstName   *string `json:"first_name,omitempty"`
	LastName    *string `json:"last_name,omitempty"`
	KYCLevel    int     `json:"kyc_level"`
}

// deriveAccountNumber extracts the national number from a phone number (e.g. +2348038261380 -> 8038261380).
// Returns empty string if parsing fails; caller should fall back to CA+customerID.
func deriveAccountNumber(phone string, defaultRegion string) string {
	if phone == "" || len(phone) < 10 {
		return ""
	}

	// Skip placeholder numbers like "nophone-<id>"
	if len(phone) > 7 && phone[:7] == "nophone-" {
		return ""
	}

	if defaultRegion == "" {
		defaultRegion = "NG"
	}

	num, err := phonenumbers.Parse(phone, defaultRegion)
	if err != nil {
		return ""
	}

	national := num.GetNationalNumber()
	if national == 0 {
		return ""
	}
	return strconv.FormatUint(national, 10)
}

// currencyFromCountry returns default currency for the country (e.g. NG -> NGN).
func currencyFromCountry(country string) string {
	switch country {
	case "NG":
		return "NGN"
	case "GH":
		return "GHS"
	default:
		return "NGN"
	}
}

func (r *ConsumerRegistry) handleCustomerCreated(ctx context.Context, msg *kafka.ReceivedMessage) error {
	key := getIdempotencyKey(msg)

	if r.isProcessed(ctx, key) {
		r.logger.Debug("customer.created already processed", zap.String("key", key))
		return nil
	}

	var payload CustomerCreatedPayload
	if err := json.Unmarshal(msg.Value, &payload); err != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return err
	}

	if payload.CustomerID == "" {
		r.logger.Debug("customer.created missing customer_id, skipping")
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
		return nil
	}

	currency := currencyFromCountry(payload.Country)

	_, err := r.walletService.CreateCustomerWallet(ctx, wallet.CreateParams{
		OwnerID:  payload.CustomerID,
		Currency: currency,
	})
	if err != nil {
		if errors.Is(err, wallet.ErrAlreadyExists) {
			r.logger.Info("customer wallet already exists (idempotent)",
				zap.String("customer_id", payload.CustomerID),
				zap.String("currency", currency),
			)
		} else {
			r.logger.Error("failed to create customer wallet",
				zap.String("customer_id", payload.CustomerID),
				zap.Error(err),
			)
			r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
			return fmt.Errorf("create customer wallet: %w", err)
		}
	} else {
		r.logger.Info("customer wallet created",
			zap.String("customer_id", payload.CustomerID),
			zap.String("currency", currency),
		)
	}

	// Create CBS customer account (idempotent).
	email, firstName, lastName := "", "", ""
	if payload.Email != nil {
		email = *payload.Email
	}

	if email == "" {
		email = "noemail-" + payload.CustomerID
	}

	if payload.FirstName != nil {
		firstName = *payload.FirstName
	}

	if payload.LastName != nil {
		lastName = *payload.LastName
	}

	if payload.Country == "" {
		payload.Country = "NG"
	}

	phoneNumber := payload.PhoneNumber
	if phoneNumber == "" {
		phoneNumber = "nophone-" + payload.CustomerID
	}

	accountNumber := deriveAccountNumber(phoneNumber, payload.Country)
	// If derivation fails (e.g. nophone placeholder), service will fall back to CA+customerID

	if err := r.customerAccountService.Create(ctx, customeraccount.CreateParams{
		CustomerID:    payload.CustomerID,
		Email:         email,
		PhoneNumber:   phoneNumber,
		Country:       payload.Country,
		AccountNumber: accountNumber,
		FirstName:     firstName,
		LastName:      lastName,
		KYCLevel:      payload.KYCLevel,
	}); err != nil {
		r.logger.Error("failed to create customer account",
			zap.String("customer_id", payload.CustomerID),
			zap.Error(err),
		)
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return fmt.Errorf("create customer account: %w", err)
	}

	r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
	return nil
}

// =============================================================================
// Business Consumer
// =============================================================================

// BusinessCreatedPayload is the Kafka payload for business.created events.
type BusinessCreatedPayload struct {
	BusinessID  string `json:"business_id"`
	PhoneNumber string `json:"phone_number"`
	Country     string `json:"country"`
	Email       string `json:"email"`
	Name        string `json:"name"`
	Address     string `json:"address"`
	Location    string `json:"location"`
	Category    string `json:"category"`
	KYBLevel    int    `json:"kyb_level"`
}

func (r *ConsumerRegistry) handleBusinessCreated(ctx context.Context, msg *kafka.ReceivedMessage) error {
	key := getIdempotencyKey(msg)

	if r.isProcessed(ctx, key) {
		r.logger.Debug("business.created already processed", zap.String("key", key))
		return nil
	}

	var payload BusinessCreatedPayload
	if err := json.Unmarshal(msg.Value, &payload); err != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return err
	}

	if payload.BusinessID == "" {
		r.logger.Debug("business.created missing business_id, skipping")
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
		return nil
	}

	currency := currencyFromCountry(payload.Country)

	_, err := r.walletService.CreateBusinessWallet(ctx, wallet.CreateParams{
		OwnerID:  payload.BusinessID,
		Currency: currency,
	})
	if err != nil {
		if errors.Is(err, wallet.ErrAlreadyExists) {
			r.logger.Info("business wallet already exists (idempotent)",
				zap.String("business_id", payload.BusinessID),
				zap.String("currency", currency),
			)
		} else {
			r.logger.Error("failed to create business wallet",
				zap.String("business_id", payload.BusinessID),
				zap.Error(err),
			)
			r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
			return fmt.Errorf("create business wallet: %w", err)
		}
	} else {
		r.logger.Info("business wallet created",
			zap.String("business_id", payload.BusinessID),
			zap.String("currency", currency),
		)
	}

	phoneNumber := payload.PhoneNumber
	if phoneNumber == "" {
		phoneNumber = "nophone-" + payload.BusinessID
	}

	accountNumber := deriveAccountNumber(phoneNumber, payload.Country)

	if err := r.businessAccountService.Create(ctx, businessaccount.CreateParams{
		BusinessID:    payload.BusinessID,
		Email:         payload.Email,
		PhoneNumber:   phoneNumber,
		Country:       payload.Country,
		AccountNumber: accountNumber,
		Name:          payload.Name,
		Address:       payload.Address,
		Location:      payload.Location,
		Category:      payload.Category,
		KYBLevel:      payload.KYBLevel,
	}); err != nil {
		r.logger.Error("failed to create business account",
			zap.String("business_id", payload.BusinessID),
			zap.Error(err),
		)
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return fmt.Errorf("create business account: %w", err)
	}

	if err := r.upsertBusinessEmbedding(ctx, payload.BusinessID); err != nil {
		r.logger.Warn("failed to upsert business embedding",
			zap.String("business_id", payload.BusinessID),
			zap.Error(err),
		)
	}

	r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
	return nil
}

// InquiryCreatedPayload is the Kafka payload for inquiry.created events.
type InquiryCreatedPayload struct {
	InquiryID        string  `json:"inquiry_id"`
	RequesterID      string  `json:"requester_id"`
	RequesterType    string  `json:"requester_type"`
	TargetBusinessID string  `json:"target_business_id"`
	Title            string  `json:"title"`
	Amount           *string `json:"amount,omitempty"`
	Currency         string  `json:"currency"`
}

func (r *ConsumerRegistry) handleInquiryCreated(ctx context.Context, msg *kafka.ReceivedMessage) error {
	key := getIdempotencyKey(msg)

	if r.isProcessed(ctx, key) {
		r.logger.Debug("inquiry.created already processed", zap.String("key", key))
		return nil
	}

	var payload InquiryCreatedPayload
	if err := json.Unmarshal(msg.Value, &payload); err != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return err
	}

	if payload.TargetBusinessID == "" {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
		return nil
	}

	subj := "New inquiry: " + payload.Title
	body := fmt.Sprintf("You have a new inquiry from a %s: %s", payload.RequesterType, payload.Title)
	if payload.Amount != nil && *payload.Amount != "" {
		cur := payload.Currency
		if cur == "" {
			cur = "NGN"
		}
		body = fmt.Sprintf("%s (amount %s %s)", body, *payload.Amount, cur)
	}

	err := r.enqueueSystemPlainInApp(ctx, "NG", payload.TargetBusinessID, "business", "inquiry", payload.InquiryID,
		subj, body, map[string]interface{}{
			"inquiry_id":         payload.InquiryID,
			"requester_id":       payload.RequesterID,
			"requester_type":     payload.RequesterType,
			"target_business_id": payload.TargetBusinessID,
		})
	if err != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return fmt.Errorf("notify inquiry: %w", err)
	}

	r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
	return nil
}

func (r *ConsumerRegistry) upsertBusinessEmbedding(ctx context.Context, businessID string) error {
	if !r.embed.Enabled() {
		return nil
	}

	var name, cat, desc, tagsStr, addr, loc sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT coalesce(name::text,''), coalesce(category::text,''), coalesce(description,''),
			coalesce(array_to_string(tags, ' '), ''), coalesce(address,''), coalesce(location,'')
		FROM business WHERE id = $1`, businessID).Scan(&name, &cat, &desc, &tagsStr, &addr, &loc)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}

	parts := make([]string, 0, 6)
	for _, s := range []sql.NullString{name, cat, desc, tagsStr, addr, loc} {
		if s.Valid && strings.TrimSpace(s.String) != "" {
			parts = append(parts, strings.TrimSpace(s.String))
		}
	}
	text := strings.Join(parts, " ")
	if text == "" {
		return nil
	}

	vec, err := r.embed.Embed(ctx, text)
	if err != nil {
		return fmt.Errorf("embed business: %w", err)
	}
	if len(vec) == 0 {
		return nil
	}

	v := pgvector.NewVector(vec)
	_, err = r.db.ExecContext(ctx, `UPDATE business SET embedding = $1 WHERE id = $2`, v, businessID)
	if err != nil {
		return fmt.Errorf("update business embedding: %w", err)
	}
	return nil
}

// =============================================================================
// Schedule Consumer
// =============================================================================

// ScheduleTriggeredPayload represents a triggered schedule event.
type ScheduleTriggeredPayload struct {
	ScheduleID       string                 `json:"schedule_id"`
	Category         string                 `json:"category"`
	ScheduleType     string                 `json:"schedule_type"`
	CustomerID       string                 `json:"customer_id,omitempty"`
	BusinessID       string                 `json:"business_id,omitempty"`
	PocketID         string                 `json:"pocket_id,omitempty"`
	CalculatedAmount float64                `json:"calculated_amount"`
	IdempotencyKey   string                 `json:"idempotency_key"`
	TriggerContext   map[string]interface{} `json:"trigger_context,omitempty"`
}

func (r *ConsumerRegistry) handleScheduleTriggered(ctx context.Context, msg *kafka.ReceivedMessage) error {
	key := getIdempotencyKey(msg)

	if r.isProcessed(ctx, key) {
		r.logger.Debug("schedule already processed", zap.String("key", key))
		return nil
	}

	var payload ScheduleTriggeredPayload
	if err := json.Unmarshal(msg.Value, &payload); err != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
		return err
	}

	var handleErr error
	switch payload.Category {
	case "pocket":
		// Pocket schedules handle inbox recording atomically inside executePocketSchedule
		handleErr = r.executePocketSchedule(ctx, payload)
		if handleErr != nil {
			r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, handleErr)
		}
		// Success inbox recording is handled atomically inside executePocketSchedule
		return handleErr
	default:
		r.logger.Warn("unknown schedule category", zap.String("category", payload.Category))
	}

	if handleErr != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, handleErr)
		return handleErr
	}

	r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
	return nil
}

func (r *ConsumerRegistry) executePocketSchedule(ctx context.Context, payload ScheduleTriggeredPayload) error {
	r.logger.Info("executing pocket schedule",
		zap.String("schedule_id", payload.ScheduleID),
		zap.String("schedule_type", payload.ScheduleType),
		zap.String("customer_id", payload.CustomerID),
		zap.Float64("amount", payload.CalculatedAmount),
	)

	// Parse schedule ID
	scheduleID, err := strconv.ParseInt(payload.ScheduleID, 10, 64)
	if err != nil {
		return fmt.Errorf("parse schedule id: %w", err)
	}

	// Get pocket ID from trigger context
	pocketIDStr, ok := payload.TriggerContext["pocket_id"].(string)
	if !ok {
		// Try float64 (JSON numbers)
		if pocketIDFloat, ok := payload.TriggerContext["pocket_id"].(float64); ok {
			pocketIDStr = strconv.FormatInt(int64(pocketIDFloat), 10)
		} else {
			return fmt.Errorf("pocket_id not found in trigger context")
		}
	}

	pocketID, err := strconv.ParseInt(pocketIDStr, 10, 64)
	if err != nil {
		return fmt.Errorf("parse pocket id: %w", err)
	}

	// Layer 1: Redis distributed lock to prevent concurrent execution
	lockKey := redis.Key("schedule", "lock", payload.IdempotencyKey)
	acquired, err := r.redis.SetNX(ctx, lockKey, "1", 5*time.Minute)
	if err != nil {
		r.logger.Error("failed to acquire redis lock", zap.Error(err))
		// Continue without lock — layers 2 & 3 still protect us
	} else if !acquired {
		r.logger.Info("schedule already being executed (redis lock)",
			zap.String("idempotency_key", payload.IdempotencyKey),
		)
		return nil
	}

	// Convert amount to decimal
	amount := decimal.NewFromFloat(payload.CalculatedAmount)

	// Create execution record
	now := time.Now()
	execution := &schedule.Execution{
		ScheduleID:    scheduleID,
		ExecutionTime: now,
		Amount:        amount,
		Status:        schedule.ExecutionStatusRunning,
		Attempts:      1,
	}

	if err := r.scheduleService.RecordExecution(ctx, execution); err != nil {
		r.logger.Error("failed to record execution", zap.Error(err))
		// Continue anyway - execution tracking shouldn't block the operation
	}

	// Execute the pocket operation based on schedule type
	// Fund/Withdraw now handle their own serializable transactions internally
	var execErr error
	var fundRes *pocket.FundPocketResult
	var withdrawRes *pocket.WithdrawPocketResult
	switch payload.ScheduleType {
	case "fund", "auto_save":
		narration := fmt.Sprintf("Scheduled pocket funding - %s", payload.IdempotencyKey)
		fundRes, execErr = r.pocketService.Fund(ctx, pocketID, payload.CustomerID, pocket.FundParams{
			Amount:    amount,
			Narration: &narration,
		})
	case "withdraw":
		narration := fmt.Sprintf("Scheduled pocket withdrawal - %s", payload.IdempotencyKey)
		withdrawRes, execErr = r.pocketService.Withdraw(ctx, pocketID, payload.CustomerID, pocket.WithdrawParams{
			Amount:    amount,
			Narration: &narration,
		})
	default:
		execErr = fmt.Errorf("unknown pocket schedule type: %s", payload.ScheduleType)
	}

	// Update execution status
	if execErr != nil {
		failureReason := execErr.Error()
		if err := r.scheduleService.UpdateExecution(ctx, execution.ID, schedule.ExecutionStatusFailed, &failureReason); err != nil {
			r.logger.Error("failed to update execution status", zap.Error(err))
		}
		return fmt.Errorf("execute pocket operation: %w", execErr)
	}

	if r.notificationService != nil && r.outbox != nil {
		switch payload.ScheduleType {
		case "fund", "auto_save":
			if fundRes != nil {
				_ = pocket.EnqueuePocketFundingSuccessPush(ctx, r.notificationService, r.outbox, &pocket.PocketFundingNotifParams{
					Reference:          fundRes.Reference,
					Amount:             fundRes.Amount,
					Currency:           fundRes.Currency,
					Country:            "NG",
					PocketName:         fundRes.PocketName,
					PocketBalanceAfter: fundRes.PocketBalanceAfter,
					WalletBalanceAfter: fundRes.WalletBalanceAfter,
					CustomerID:         fundRes.CustomerID,
					Narration:          fundRes.Narration,
				})
			}
		case "withdraw":
			if withdrawRes != nil {
				_ = pocket.EnqueuePocketWithdrawalSuccessPush(ctx, r.notificationService, r.outbox, &pocket.PocketWithdrawalNotifParams{
					Reference:          withdrawRes.Reference,
					Amount:             withdrawRes.Amount,
					Currency:           withdrawRes.Currency,
					Country:            "NG",
					PocketName:         withdrawRes.PocketName,
					PocketBalanceAfter: withdrawRes.PocketBalanceAfter,
					WalletBalanceAfter: withdrawRes.WalletBalanceAfter,
					CustomerID:         withdrawRes.CustomerID,
					Narration:          withdrawRes.Narration,
				})
			}
		}
	}

	// Layer 2: Atomically update execution status + record inbox in a single transaction
	// This prevents duplicate operations on redelivery after a crash between success and inbox recording
	if err := r.db.WithTx(ctx, nil, func(tx *postgres.Tx) error {
		// Update execution status to completed
		if err := r.scheduleService.UpdateExecution(ctx, execution.ID, schedule.ExecutionStatusCompleted, nil); err != nil {
			r.logger.Error("failed to update execution status", zap.Error(err))
			// Non-critical, continue
		}

		// Record inbox atomically within this tx
		if err := r.inbox.AppendTx(ctx, tx, kafka.AppendParams{
			Topic:          kafka.TopicScheduleTriggered,
			IdempotencyKey: payload.IdempotencyKey,
			Payload:        nil,
			Status:         kafka.InboxStatusProcessed,
		}); err != nil {
			return fmt.Errorf("record inbox: %w", err)
		}

		return nil
	}); err != nil {
		r.logger.Error("failed to atomically record inbox", zap.Error(err))
		// The pocket operation succeeded but inbox recording failed.
		// Layer 3 (uq_je_reference) will prevent duplicate journal entries on redelivery.
	}

	// Best-effort: update schedule's next execution time
	if err := r.scheduleService.MarkExecuted(ctx, scheduleID, schedule.OwnerTypeCustomer); err != nil {
		r.logger.Error("failed to mark schedule executed", zap.Error(err))
	}

	r.logger.Info("pocket schedule executed successfully",
		zap.String("schedule_id", payload.ScheduleID),
		zap.Int64("pocket_id", pocketID),
		zap.String("amount", amount.String()),
	)

	return nil
}

// =============================================================================
// Product Consumer
// =============================================================================

// ProductMovementPayload represents a product movement event.
type ProductMovementPayload struct {
	Reference   string  `json:"reference"`
	BusinessID  string  `json:"business_id"`
	ProductID   string  `json:"product_id"`
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	CompletedAt string  `json:"completed_at"`
}

func (r *ConsumerRegistry) handleProduct(ctx context.Context, msg *kafka.ReceivedMessage) error {
	key := getIdempotencyKey(msg)

	if r.isProcessed(ctx, key) {
		r.logger.Debug("product message already processed", zap.String("key", key))
		return nil
	}

	// Parse the message - could be wrapped or direct
	var wrapper struct {
		Type    string                 `json:"type"`
		Payload ProductMovementPayload `json:"payload,omitempty"`
	}
	if err := json.Unmarshal(msg.Value, &wrapper); err != nil {
		// Try direct parsing
		var payload ProductMovementPayload
		if err := json.Unmarshal(msg.Value, &payload); err != nil {
			r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
			return err
		}
		wrapper.Payload = payload
		wrapper.Type = "sale" // Default to sale if not specified
	}

	payload := wrapper.Payload
	if payload.ProductID == "" {
		r.logger.Debug("product message missing product_id, skipping")
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
		return nil
	}

	r.logger.Info("recording product movement",
		zap.String("type", wrapper.Type),
		zap.String("product_id", payload.ProductID),
		zap.String("reference", payload.Reference),
		zap.Float64("amount", payload.Amount),
	)

	// Parse completed_at timestamp
	var completedAt *time.Time
	if payload.CompletedAt != "" {
		t, err := time.Parse(time.RFC3339, payload.CompletedAt)
		if err == nil {
			completedAt = &t
		}
	}
	if completedAt == nil {
		now := time.Now()
		completedAt = &now
	}

	// Convert amount to decimal
	amount := decimal.NewFromFloat(payload.Amount)
	ref := payload.Reference

	// Track the movement + record inbox atomically
	trackErr := r.db.WithTx(ctx, nil, func(tx *postgres.Tx) error {
		switch wrapper.Type {
		case "sale", "SALE":
			if err := r.productService.TrackSaleTx(ctx, tx, product.TrackMovementParams{
				BusinessID: payload.BusinessID,
				ProductID:  payload.ProductID,
				Reference:  &ref,
				Quantity:   1,
				Amount:     amount,
				Currency:   payload.Currency,
				OccurredAt: completedAt,
			}); err != nil {
				return fmt.Errorf("track sale: %w", err)
			}
		case "refund", "REFUND":
			if err := r.productService.TrackRefundTx(ctx, tx, product.TrackMovementParams{
				BusinessID: payload.BusinessID,
				ProductID:  payload.ProductID,
				Reference:  &ref,
				Quantity:   1,
				Amount:     amount,
				Currency:   payload.Currency,
				OccurredAt: completedAt,
			}); err != nil {
				return fmt.Errorf("track refund: %w", err)
			}
		default:
			r.logger.Debug("unknown product movement type", zap.String("type", wrapper.Type))
			return nil
		}

		return r.inbox.AppendTx(ctx, tx, kafka.AppendParams{
			Topic:          kafka.TopicProduct,
			IdempotencyKey: key,
			Status:         kafka.InboxStatusProcessed,
		})
	})

	if trackErr != nil {
		r.logger.Error("failed to track product movement",
			zap.String("product_id", payload.ProductID),
			zap.Error(trackErr),
		)
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, trackErr)
		return trackErr
	}

	r.logger.Info("product movement tracked successfully",
		zap.String("product_id", payload.ProductID),
		zap.String("reference", payload.Reference),
	)

	return nil
}

// =============================================================================
// Points Consumer
// =============================================================================

// PointsPayload represents the points message payload.
type PointsPayload struct {
	Type        string          `json:"type"`
	OwnerID     string          `json:"owner_id"`
	OwnerType   string          `json:"owner_type"`
	Points      float64         `json:"points"`
	Reference   string          `json:"reference,omitempty"`
	RuleID      *int64          `json:"rule_id,omitempty"`
	Description string          `json:"description,omitempty"`
	Narration   string          `json:"narration,omitempty"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
}

func (r *ConsumerRegistry) handlePoints(ctx context.Context, msg *kafka.ReceivedMessage) error {
	key := getIdempotencyKey(msg)

	if r.isProcessed(ctx, key) {
		r.logger.Debug("points message already processed", zap.String("key", key))
		return nil
	}

	// Parse the message - could be wrapped or direct
	var wrapper struct {
		Type    string        `json:"type"`
		Payload PointsPayload `json:"payload,omitempty"`
	}
	if err := json.Unmarshal(msg.Value, &wrapper); err != nil {
		// Try direct parsing
		var payload PointsPayload
		if err := json.Unmarshal(msg.Value, &payload); err != nil {
			r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
			return err
		}
		wrapper.Payload = payload
		wrapper.Type = payload.Type
	}

	if wrapper.Type == "" {
		wrapper.Type = wrapper.Payload.Type
	}

	payload := wrapper.Payload
	if payload.OwnerID == "" {
		r.logger.Debug("points message missing owner_id, skipping")
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
		return nil
	}

	var handleErr error
	switch wrapper.Type {
	case "earn", "EARN":
		// Earn uses atomic inbox recording internally
		handleErr = r.handlePointsEarn(ctx, key, payload)
		if handleErr != nil {
			r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, handleErr)
		}
		return handleErr
	case "redeem", "REDEEM":
		// Redeem uses atomic inbox recording internally
		handleErr = r.handlePointsRedeem(ctx, key, payload)
		if handleErr != nil {
			r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, handleErr)
		}
		return handleErr
	case "expire", "EXPIRE":
		handleErr = r.handlePointsExpire(ctx)
	default:
		r.logger.Debug("unknown points message type", zap.String("type", wrapper.Type))
	}

	if handleErr != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, handleErr)
		return handleErr
	}

	r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
	return nil
}

func (r *ConsumerRegistry) handlePointsEarn(ctx context.Context, key string, payload PointsPayload) error {
	r.logger.Info("processing points earn",
		zap.String("owner_id", payload.OwnerID),
		zap.String("owner_type", payload.OwnerType),
		zap.Float64("points", payload.Points),
	)

	// Convert points to decimal
	pointsAmount := decimal.NewFromFloat(payload.Points)

	// Prepare reference pointer
	var reference *string
	if payload.Reference != "" {
		reference = &payload.Reference
	}

	// Earn points + record inbox atomically
	return r.db.WithTx(ctx, nil, func(tx *postgres.Tx) error {
		_, err := r.pointsService.EarnTx(ctx, tx, points.EarnParams{
			OwnerID:     payload.OwnerID,
			OwnerType:   points.OwnerType(payload.OwnerType),
			Points:      pointsAmount,
			Reference:   reference,
			RuleID:      payload.RuleID,
			Description: payload.Description,
			Metadata:    payload.Metadata,
		})
		if err != nil {
			return fmt.Errorf("earn points: %w", err)
		}

		if err := r.inbox.AppendTx(ctx, tx, kafka.AppendParams{
			Topic:          kafka.TopicPoints,
			IdempotencyKey: key,
			Status:         kafka.InboxStatusProcessed,
		}); err != nil {
			return fmt.Errorf("record inbox: %w", err)
		}

		r.logger.Info("points earned successfully",
			zap.String("owner_id", payload.OwnerID),
			zap.String("points", pointsAmount.String()),
		)
		return nil
	})
}

func (r *ConsumerRegistry) handlePointsRedeem(ctx context.Context, key string, payload PointsPayload) error {
	r.logger.Info("processing points redemption",
		zap.String("owner_id", payload.OwnerID),
		zap.String("owner_type", payload.OwnerType),
		zap.Float64("points", payload.Points),
	)

	// Convert points to decimal
	pointsAmount := decimal.NewFromFloat(payload.Points)

	// Redeem points + record inbox atomically
	return r.db.WithTx(ctx, nil, func(tx *postgres.Tx) error {
		_, err := r.pointsService.RedeemTx(ctx, tx, points.RedeemParams{
			OwnerID:   payload.OwnerID,
			OwnerType: points.OwnerType(payload.OwnerType),
			Points:    pointsAmount,
			Metadata:  payload.Metadata,
		})
		if err != nil {
			return fmt.Errorf("redeem points: %w", err)
		}

		if err := r.inbox.AppendTx(ctx, tx, kafka.AppendParams{
			Topic:          kafka.TopicPoints,
			IdempotencyKey: key,
			Status:         kafka.InboxStatusProcessed,
		}); err != nil {
			return fmt.Errorf("record inbox: %w", err)
		}

		r.logger.Info("points redeemed successfully",
			zap.String("owner_id", payload.OwnerID),
			zap.String("points", pointsAmount.String()),
		)
		return nil
	})
}

func (r *ConsumerRegistry) handlePointsExpire(ctx context.Context) error {
	r.logger.Info("processing points expiration")

	count, err := r.pointsService.ExpirePoints(ctx)
	if err != nil {
		r.logger.Error("failed to expire points", zap.Error(err))
		return fmt.Errorf("expire points: %w", err)
	}

	r.logger.Info("points expired successfully",
		zap.Int64("count", count),
	)

	return nil
}

// =============================================================================
// Sponsor Consumer
// =============================================================================

// SponsorPayload represents the sponsor instruction message payload.
type SponsorPayload struct {
	Type                 string `json:"type"`
	InstructionID        int64  `json:"instruction_id"`
	InstructionReference string `json:"instruction_reference,omitempty"`
	TransactionID        string `json:"transaction_id,omitempty"`
	Status               string `json:"status,omitempty"`
	SponsorReference     string `json:"sponsor_reference,omitempty"`
	NIBSSSessionID       string `json:"nibss_session_id,omitempty"`
	ResponseCode         string `json:"response_code,omitempty"`
	ResponseMessage      string `json:"response_message,omitempty"`
	ErrorMessage         string `json:"error_message,omitempty"`
}

func (r *ConsumerRegistry) handleSponsor(ctx context.Context, msg *kafka.ReceivedMessage) error {
	key := getIdempotencyKey(msg)

	if r.isProcessed(ctx, key) {
		r.logger.Debug("sponsor message already processed", zap.String("key", key))
		return nil
	}

	// Parse the message - could be wrapped or direct
	var wrapper struct {
		Type    string         `json:"type"`
		Payload SponsorPayload `json:"payload,omitempty"`
	}
	if err := json.Unmarshal(msg.Value, &wrapper); err != nil {
		// Try direct parsing
		var payload SponsorPayload
		if err := json.Unmarshal(msg.Value, &payload); err != nil {
			r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, err)
			return err
		}
		wrapper.Payload = payload
		wrapper.Type = payload.Type
	}

	if wrapper.Type == "" {
		wrapper.Type = wrapper.Payload.Type
	}

	payload := wrapper.Payload
	if payload.InstructionID == 0 && payload.InstructionReference == "" {
		r.logger.Debug("sponsor message missing instruction identifier, skipping")
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
		return nil
	}

	var handleErr error
	switch wrapper.Type {
	case "status_update", "STATUS_UPDATE":
		handleErr = r.handleInstructionStatusUpdate(ctx, payload)
	case "process_pending", "PROCESS_PENDING":
		handleErr = r.handleProcessPendingInstructions(ctx)
	case "retry_failed", "RETRY_FAILED":
		handleErr = r.handleRetryFailedInstruction(ctx, payload)
	default:
		r.logger.Debug("unknown sponsor message type", zap.String("type", wrapper.Type))
	}

	if handleErr != nil {
		r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusFailed, handleErr)
		return handleErr
	}

	r.recordInbox(ctx, msg.Topic, key, msg.Value, kafka.InboxStatusProcessed, nil)
	return nil
}

func (r *ConsumerRegistry) handleInstructionStatusUpdate(ctx context.Context, payload SponsorPayload) error {
	r.logger.Info("processing instruction status update",
		zap.Int64("instruction_id", payload.InstructionID),
		zap.String("status", payload.Status),
	)

	// Prepare optional pointer fields
	var sponsorRef, nibssSessionID, responseCode, responseMsg, errorMsg *string
	if payload.SponsorReference != "" {
		sponsorRef = &payload.SponsorReference
	}
	if payload.NIBSSSessionID != "" {
		nibssSessionID = &payload.NIBSSSessionID
	}
	if payload.ResponseCode != "" {
		responseCode = &payload.ResponseCode
	}
	if payload.ResponseMessage != "" {
		responseMsg = &payload.ResponseMessage
	}
	if payload.ErrorMessage != "" {
		errorMsg = &payload.ErrorMessage
	}

	// Update instruction status
	err := r.sponsorService.UpdateInstructionStatus(ctx, payload.InstructionID, sponsor.UpdateInstructionStatusParams{
		Status:           payload.Status,
		SponsorReference: sponsorRef,
		NIBSSSessionID:   nibssSessionID,
		ResponseCode:     responseCode,
		ResponseMessage:  responseMsg,
		ErrorMessage:     errorMsg,
	})
	if err != nil {
		r.logger.Error("failed to update instruction status",
			zap.Int64("instruction_id", payload.InstructionID),
			zap.Error(err),
		)
		return fmt.Errorf("update instruction status: %w", err)
	}

	r.logger.Info("instruction status updated successfully",
		zap.Int64("instruction_id", payload.InstructionID),
		zap.String("status", payload.Status),
	)

	// Send notification for completed or failed instructions
	if payload.Status == sponsor.InstructionStatusCompleted || payload.Status == sponsor.InstructionStatusFailed {
		instruction, err := r.sponsorService.GetInstruction(ctx, payload.InstructionID)
		if err != nil {
			r.logger.Warn("failed to get instruction for notification",
				zap.Int64("instruction_id", payload.InstructionID),
				zap.Error(err),
			)
		} else {
			r.sendInstructionNotification(ctx, instruction, payload.Status)
		}
	}

	return nil
}

func (r *ConsumerRegistry) handleProcessPendingInstructions(ctx context.Context) error {
	r.logger.Info("processing pending instructions")

	// Get pending instructions
	instructions, err := r.sponsorService.ListPendingInstructions(ctx)
	if err != nil {
		r.logger.Error("failed to list pending instructions", zap.Error(err))
		return fmt.Errorf("list pending instructions: %w", err)
	}

	if len(instructions) == 0 {
		r.logger.Debug("no pending instructions to process")
		return nil
	}

	r.logger.Info("found pending instructions", zap.Int("count", len(instructions)))

	// Process each instruction
	for _, instruction := range instructions {
		// Mark as processing
		err := r.sponsorService.UpdateInstructionStatus(ctx, instruction.ID, sponsor.UpdateInstructionStatusParams{
			Status: sponsor.InstructionStatusProcessing,
		})
		if err != nil {
			r.logger.Error("failed to mark instruction as processing",
				zap.Int64("instruction_id", instruction.ID),
				zap.Error(err),
			)
			continue
		}

		// Increment attempt counter
		if err := r.sponsorService.IncrementInstructionAttempt(ctx, instruction.ID); err != nil {
			r.logger.Error("failed to increment instruction attempt",
				zap.Int64("instruction_id", instruction.ID),
				zap.Error(err),
			)
		}

		// TODO: Here we would integrate with the actual sponsor bank API
		// For now, we just log that the instruction is being processed
		r.logger.Info("instruction marked for processing",
			zap.Int64("instruction_id", instruction.ID),
			zap.String("transaction_id", instruction.TransactionID),
			zap.Int64("sponsor_id", instruction.SponsorID),
		)
	}

	r.logger.Info("pending instructions processed", zap.Int("count", len(instructions)))

	return nil
}

func (r *ConsumerRegistry) handleRetryFailedInstruction(ctx context.Context, payload SponsorPayload) error {
	r.logger.Info("retrying failed instruction",
		zap.Int64("instruction_id", payload.InstructionID),
	)

	// Get instruction
	instruction, err := r.sponsorService.GetInstruction(ctx, payload.InstructionID)
	if err != nil {
		r.logger.Error("failed to get instruction",
			zap.Int64("instruction_id", payload.InstructionID),
			zap.Error(err),
		)
		return fmt.Errorf("get instruction: %w", err)
	}

	// Check if we can retry
	if instruction.Attempts >= instruction.MaxAttempts {
		r.logger.Warn("instruction has reached max attempts",
			zap.Int64("instruction_id", payload.InstructionID),
			zap.Int("attempts", instruction.Attempts),
			zap.Int("max_attempts", instruction.MaxAttempts),
		)
		return nil
	}

	// Reset to pending for retry
	err = r.sponsorService.UpdateInstructionStatus(ctx, instruction.ID, sponsor.UpdateInstructionStatusParams{
		Status: sponsor.InstructionStatusPending,
	})
	if err != nil {
		r.logger.Error("failed to reset instruction for retry",
			zap.Int64("instruction_id", instruction.ID),
			zap.Error(err),
		)
		return fmt.Errorf("reset instruction status: %w", err)
	}

	r.logger.Info("instruction reset for retry",
		zap.Int64("instruction_id", instruction.ID),
		zap.Int("attempts", instruction.Attempts+1),
	)

	return nil
}

func (r *ConsumerRegistry) sendInstructionNotification(ctx context.Context, instruction *sponsor.Instruction, status string) {
	var subject, body string
	if status == sponsor.InstructionStatusCompleted {
		subject = "Payment Completed"
		body = fmt.Sprintf("Your payment (Reference: %s) has been completed successfully.",
			instruction.InstructionReference)
	} else {
		subject = "Payment Failed"
		errorMsg := "Unknown error"
		if instruction.ErrorMessage != nil {
			errorMsg = *instruction.ErrorMessage
		}
		body = fmt.Sprintf("Your payment (Reference: %s) has failed. Reason: %s",
			instruction.InstructionReference, errorMsg)
	}

	var recipientID, recipientType string
	if instruction.Metadata != nil {
		var metadata map[string]interface{}
		if err := json.Unmarshal(instruction.Metadata, &metadata); err == nil {
			if s, ok := metadata["customer_id"].(string); ok && s != "" {
				recipientID = s
				recipientType = "customer"
			} else if s, ok := metadata["business_id"].(string); ok && s != "" {
				recipientID = s
				recipientType = "business"
			}
		}
	}

	if recipientID == "" {
		r.logger.Debug("no recipient ID found for instruction notification",
			zap.Int64("instruction_id", instruction.ID),
		)
		return
	}

	country := "NG"
	if len(instruction.Currency) >= 2 {
		country = strings.ToUpper(instruction.Currency[:2])
	}

	err := r.enqueueSystemPlainInApp(ctx, country, recipientID, recipientType, "instruction",
		fmt.Sprintf("%d", instruction.ID), subject, body, map[string]interface{}{
			"instruction_id": instruction.ID,
			"status":         status,
		})
	if err != nil {
		r.logger.Warn("failed to enqueue instruction notification",
			zap.Int64("instruction_id", instruction.ID),
			zap.Error(err),
		)
	}
}
