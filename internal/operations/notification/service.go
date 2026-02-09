package notification

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides notification management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new notification service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// Create creates a new notification record.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Notification, error) {
	notification, err := s.create(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create notification: %w", err)
	}

	s.logger.Info("notification created",
		zap.String("notification_id", notification.ID),
		zap.String("channel", string(notification.Channel)),
		zap.Stringp("recipient_id", notification.RecipientID),
	)

	return notification, nil
}

// Get retrieves a notification by ID with template details.
func (s *Service) Get(ctx context.Context, id string) (*Notification, error) {
	notification, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get notification: %w", err)
	}
	return notification, nil
}

// List retrieves a paginated list of notifications.
func (s *Service) List(ctx context.Context, filter Filter) ([]Notification, int64, error) {
	notifications, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list notifications: %w", err)
	}

	// Truncate content for list view
	for i := range notifications {
		if len(notifications[i].Content) > 100 {
			notifications[i].Content = notifications[i].Content[:100] + "..."
		}
	}

	return notifications, total, nil
}

// Update updates a notification's status.
func (s *Service) Update(ctx context.Context, id string, params UpdateParams) (*Notification, error) {
	notification, err := s.update(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update notification: %w", err)
	}

	s.logger.Info("notification updated",
		zap.String("notification_id", notification.ID),
		zap.String("status", string(notification.Status)),
	)

	return notification, nil
}

// GetTemplate retrieves a template by ID.
func (s *Service) GetTemplate(ctx context.Context, id string) (*Template, error) {
	template, err := s.getTemplate(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get template: %w", err)
	}
	return template, nil
}

// GetTemplateByName retrieves a template by name, type, and country.
func (s *Service) GetTemplateByName(ctx context.Context, name string, templateType TemplateType, country string) (*Template, error) {
	template, err := s.getTemplateByName(ctx, name, templateType, country)
	if err != nil {
		return nil, fmt.Errorf("get template by name: %w", err)
	}
	return template, nil
}

// ListTemplates retrieves a paginated list of templates.
func (s *Service) ListTemplates(ctx context.Context, filter TemplateFilter) ([]Template, int64, error) {
	templates, total, err := s.listTemplates(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list templates: %w", err)
	}
	return templates, total, nil
}

// ValidateOwnership validates that a notification belongs to the specified user.
func (s *Service) ValidateOwnership(ctx context.Context, notificationID, userID, userType string) error {
	notification, err := s.get(ctx, notificationID)
	if err != nil {
		return fmt.Errorf("validate notification ownership: %w", err)
	}

	// Check if the notification belongs to the user
	if notification.RecipientID == nil || *notification.RecipientID != userID {
		return ErrNotificationNotOwned
	}

	// Check if the recipient type matches
	if notification.RecipientType != nil {
		rt := RecipientType(userType)
		if *notification.RecipientType != rt {
			return ErrNotificationNotOwned
		}
	}

	return nil
}

// StreamFunc is a callback function that receives streamed notifications.
// Return false to stop the stream, true to continue.
type StreamFunc func(notification Notification) bool

// StreamNotifications streams notifications to the provided callback function.
// It polls the database at regular intervals and calls the callback for each new notification.
// The stream stops when:
// - The context is cancelled
// - The callback returns false
// - An unrecoverable error occurs
func (s *Service) StreamNotifications(ctx context.Context, filter StreamFilter, pollInterval time.Duration, callback StreamFunc) error {
	if pollInterval <= 0 {
		pollInterval = 2 * time.Second
	}

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	// Track cursor for incremental fetching
	var cursorTime *time.Time
	var cursorID *string

	// Initial fetch immediately
	if err := s.fetchAndEmit(ctx, filter, cursorTime, cursorID, callback); err != nil {
		return fmt.Errorf("stream notifications: %w", err)
	}

	// Then poll at intervals
	for {
		select {
		case <-ctx.Done():
			return nil // Clean exit on context cancellation
		case <-ticker.C:
			if err := s.fetchAndEmit(ctx, filter, cursorTime, cursorID, callback); err != nil {
				s.logger.Error("stream fetch error", zap.Error(err))
				// Continue polling despite errors - don't break the stream
			}
		}
	}
}

// fetchAndEmit retrieves notifications and emits them via callback.
// Updates cursor position after successful emission.
func (s *Service) fetchAndEmit(ctx context.Context, filter StreamFilter, cursorTime *time.Time, cursorID *string, callback StreamFunc) error {
	// Update filter with current cursor position
	streamFilter := filter
	if cursorTime != nil {
		streamFilter.Since = cursorTime
	}
	if cursorID != nil {
		streamFilter.SinceID = cursorID
	}

	notifications, err := s.stream(ctx, streamFilter)
	if err != nil {
		return err
	}

	// Emit notifications and update cursor
	for _, n := range notifications {
		if !callback(n) {
			return nil // Callback requested stop
		}
		// Update cursor to this notification
		t := n.CreatedAt
		cursorTime = &t
		cursorID = &n.ID
	}

	return nil
}

// =====================================================
// Push Token Service Methods
// =====================================================

// RegisterPushToken registers or updates a device push token.
func (s *Service) RegisterPushToken(ctx context.Context, params RegisterPushTokenParams) (*PushToken, error) {
	token, err := s.registerPushToken(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("register push token: %w", err)
	}

	s.logger.Info("push token registered",
		zap.String("token_id", token.ID),
		zap.String("recipient_id", token.RecipientID),
		zap.String("provider", string(token.Provider)),
		zap.String("platform", string(token.Platform)),
	)

	return token, nil
}

// UnregisterPushToken marks a device push token as inactive.
func (s *Service) UnregisterPushToken(ctx context.Context, params UnregisterPushTokenParams) error {
	if err := s.unregisterPushToken(ctx, params); err != nil {
		return fmt.Errorf("unregister push token: %w", err)
	}

	s.logger.Info("push token unregistered",
		zap.String("recipient_id", params.RecipientID),
		zap.String("device_id", params.DeviceID),
		zap.String("provider", params.Provider),
	)

	return nil
}

// GetPushToken retrieves a push token by ID.
func (s *Service) GetPushToken(ctx context.Context, id string) (*PushToken, error) {
	token, err := s.getPushTokenByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get push token: %w", err)
	}
	return token, nil
}

// ListPushTokens retrieves a paginated list of push tokens.
func (s *Service) ListPushTokens(ctx context.Context, filter PushTokenFilter) ([]PushToken, int64, error) {
	tokens, total, err := s.listPushTokens(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list push tokens: %w", err)
	}
	return tokens, total, nil
}

// GetActivePushTokensForRecipient returns all active push tokens for a recipient.
func (s *Service) GetActivePushTokensForRecipient(ctx context.Context, recipientID string, recipientType RecipientType) ([]PushToken, error) {
	tokens, err := s.getActiveTokensForRecipient(ctx, recipientID, recipientType)
	if err != nil {
		return nil, fmt.Errorf("get active push tokens: %w", err)
	}
	return tokens, nil
}

// DeactivateInvalidToken marks a push token as inactive (called when provider reports invalid token).
func (s *Service) DeactivateInvalidToken(ctx context.Context, tokenID string) error {
	if err := s.deactivateInvalidToken(ctx, tokenID); err != nil {
		return fmt.Errorf("deactivate invalid push token: %w", err)
	}

	s.logger.Info("invalid push token deactivated",
		zap.String("token_id", tokenID),
	)

	return nil
}
