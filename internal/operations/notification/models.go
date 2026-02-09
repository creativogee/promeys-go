package notification

import (
	"encoding/json"
	"time"
)

// Channel represents a notification delivery channel.
type Channel string

const (
	ChannelEmail Channel = "email"
	ChannelSMS   Channel = "sms"
	ChannelPush  Channel = "push"
	ChannelInApp Channel = "in_app"
)

// Priority represents notification priority.
type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityNormal Priority = "normal"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"
)

// Status represents notification delivery status.
type Status string

const (
	StatusPending   Status = "pending"
	StatusSent      Status = "sent"
	StatusDelivered Status = "delivered"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
	StatusFulfilled Status = "fulfilled"
)

// ContentType represents notification content type.
type ContentType string

const (
	ContentTypePlain ContentType = "text/plain"
	ContentTypeHTML  ContentType = "text/html"
)

// RecipientType represents the notification recipient type.
type RecipientType string

const (
	RecipientCustomer RecipientType = "customer"
	RecipientBusiness RecipientType = "business"
	RecipientAdmin    RecipientType = "admin"
	RecipientExternal RecipientType = "external"
)

// TemplateType represents the notification template type.
type TemplateType string

const (
	TemplateTypeEmail    TemplateType = "email"
	TemplateTypeSMS      TemplateType = "sms"
	TemplateTypePush     TemplateType = "push"
	TemplateTypeInApp    TemplateType = "in_app"
	TemplateTypeDocument TemplateType = "document"
)

// Template represents a notification template.
type Template struct {
	ID           string          `json:"id"`
	TemplateName string          `json:"template_name"`
	TemplateType TemplateType    `json:"template_type"`
	Country      string          `json:"country"`
	Subject      *string         `json:"subject,omitempty"`
	BodyTemplate string          `json:"body_template"`
	Variables    json.RawMessage `json:"variables,omitempty"`
	IsActive     bool            `json:"is_active"`
	CreatedBy    *string         `json:"created_by,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// Notification represents a notification record.
type Notification struct {
	ID             string          `json:"id"`
	TemplateID     *string         `json:"template_id,omitempty"`
	Template       *Template       `json:"template,omitempty"`
	RecipientID    *string         `json:"recipient_id,omitempty"`
	RecipientType  *RecipientType  `json:"recipient_type,omitempty"`
	RecipientEmail *string         `json:"recipient_email,omitempty"`
	Channel        Channel         `json:"channel"`
	Priority       Priority        `json:"priority"`
	Country        string          `json:"country"`
	Subject        *string         `json:"subject,omitempty"`
	Content        string          `json:"content"`
	ContentType    ContentType     `json:"content_type"`
	Status         Status          `json:"status"`
	ScheduledAt    *time.Time      `json:"scheduled_at,omitempty"`
	SentAt         *time.Time      `json:"sent_at,omitempty"`
	DeliveredAt    *time.Time      `json:"delivered_at,omitempty"`
	ExpiresAt      *time.Time      `json:"expires_at,omitempty"`
	FailedReason   *string         `json:"failed_reason,omitempty"`
	Metadata       json.RawMessage `json:"metadata,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// CreateParams contains parameters for creating a notification.
type CreateParams struct {
	TemplateID     *string         `json:"template_id,omitempty"`
	RecipientID    *string         `json:"recipient_id,omitempty"`
	RecipientType  *RecipientType  `json:"recipient_type,omitempty"`
	RecipientEmail *string         `json:"recipient_email,omitempty"`
	Channel        Channel         `json:"channel" validate:"required,oneof=email sms push in_app"`
	Priority       Priority        `json:"priority,omitempty"`
	Country        string          `json:"country" validate:"required"`
	Subject        *string         `json:"subject,omitempty"`
	Content        string          `json:"content" validate:"required"`
	ContentType    ContentType     `json:"content_type,omitempty"`
	ScheduledAt    *time.Time      `json:"scheduled_at,omitempty"`
	ExpiresAt      *time.Time      `json:"expires_at,omitempty"`
	Metadata       json.RawMessage `json:"metadata,omitempty"`
}

// UpdateParams contains parameters for updating a notification.
type UpdateParams struct {
	Status Status `json:"status" validate:"required,oneof=pending sent delivered failed cancelled fulfilled"`
}

// Filter contains filters for listing notifications.
type Filter struct {
	RecipientID   *string        `json:"recipient_id,omitempty"`
	RecipientType *RecipientType `json:"recipient_type,omitempty"`
	Channel       *Channel       `json:"channel,omitempty"`
	Status        *Status        `json:"status,omitempty"`
	FromDate      *time.Time     `json:"from_date,omitempty"`
	ToDate        *time.Time     `json:"to_date,omitempty"`
	Page          int            `json:"page"`
	PerPage       int            `json:"per_page"`
}

// DefaultFilter returns a filter with default pagination values.
func DefaultFilter() Filter {
	return Filter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f Filter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f Filter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// TemplateFilter contains filters for listing templates.
type TemplateFilter struct {
	TemplateName *string       `json:"template_name,omitempty"`
	TemplateType *TemplateType `json:"template_type,omitempty"`
	Country      *string       `json:"country,omitempty"`
	IsActive     *bool         `json:"is_active,omitempty"`
	Page         int           `json:"page"`
	PerPage      int           `json:"per_page"`
}

// DefaultTemplateFilter returns a filter with default pagination values.
func DefaultTemplateFilter() TemplateFilter {
	return TemplateFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f TemplateFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f TemplateFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// StreamFilter contains filters for streaming notifications.
type StreamFilter struct {
	RecipientID   *string        `json:"recipient_id,omitempty"`
	RecipientType *RecipientType `json:"recipient_type,omitempty"`
	Channel       *Channel       `json:"channel,omitempty"`
	Status        *Status        `json:"status,omitempty"`
	Since         *time.Time     `json:"since,omitempty"` // Cursor timestamp for incremental fetch
	SinceID       *string        `json:"since_id,omitempty"` // Cursor ID for tie-breaking when timestamps match
	Limit         int            `json:"limit"`
}

// DefaultStreamFilter returns a stream filter with safe defaults.
func DefaultStreamFilter() StreamFilter {
	channel := ChannelInApp
	return StreamFilter{
		Channel: &channel,
		Limit:   100,
	}
}

// StreamEvent represents a single SSE event for notification streaming.
type StreamEvent struct {
	ID        string          `json:"id"`        // Event ID (last notification ID)
	Event     string          `json:"event"`     // Event type (e.g., "notification", "connected")
	Timestamp time.Time       `json:"timestamp"` // When the event was emitted
	Data      json.RawMessage `json:"data"`      // Notification payload as JSON
}

// =====================================================
// Push Token Models
// =====================================================

// Platform represents the device platform.
type Platform string

const (
	PlatformIOS     Platform = "ios"
	PlatformAndroid Platform = "android"
	PlatformWeb     Platform = "web"
)

// PushProvider represents the push notification provider.
type PushProvider string

const (
	PushProviderExpo PushProvider = "expo"
	PushProviderFCM  PushProvider = "fcm"
)

// PushToken represents a registered device push token.
type PushToken struct {
	ID           string       `json:"id"`
	RecipientID  string       `json:"recipient_id"`
	RecipientType RecipientType `json:"recipient_type"`
	DeviceID     string       `json:"device_id"`
	Platform     Platform     `json:"platform"`
	Provider     PushProvider `json:"provider"`
	Token        string       `json:"token"` // The actual provider token (Expo/FCM)
	AppVersion   *string      `json:"app_version,omitempty"`
	DeviceModel  *string      `json:"device_model,omitempty"`
	IsActive     bool         `json:"is_active"`
	LastSeenAt   *time.Time   `json:"last_seen_at,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// RegisterPushTokenParams contains parameters for registering a push token.
type RegisterPushTokenParams struct {
	RecipientID  string       `json:"recipient_id"`
	RecipientType RecipientType `json:"recipient_type"`
	DeviceID     string       `json:"device_id" validate:"required"`
	Platform     Platform     `json:"platform" validate:"required,oneof=ios android web"`
	Provider     PushProvider `json:"provider" validate:"required,oneof=expo fcm"`
	Token        string       `json:"token" validate:"required"`
	AppVersion   *string      `json:"app_version,omitempty"`
	DeviceModel  *string      `json:"device_model,omitempty"`
}

// UnregisterPushTokenParams contains parameters for unregistering a push token.
type UnregisterPushTokenParams struct {
	RecipientID  string `json:"recipient_id"`
	RecipientType string `json:"recipient_type"`
	DeviceID     string `json:"device_id" validate:"required"`
	Provider     string `json:"provider" validate:"required,oneof=expo fcm"`
}

// PushTokenFilter contains filters for listing push tokens.
type PushTokenFilter struct {
	RecipientID   *string
	RecipientType *RecipientType
	Provider      *PushProvider
	IsActive      *bool
	Page          int
	PerPage       int
}

// DefaultPushTokenFilter returns a filter with default pagination values.
func DefaultPushTokenFilter() PushTokenFilter {
	return PushTokenFilter{
		Page:    1,
		PerPage: 50,
	}
}

// Offset returns the pagination offset.
func (f PushTokenFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f PushTokenFilter) Limit() int {
	if f.PerPage <= 0 {
		return 50
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}
