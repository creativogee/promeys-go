package token

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// Status represents the token status.
type Status string

const (
	StatusPending   Status = "pending"
	StatusApproved  Status = "approved"
	StatusExpired   Status = "expired"
	StatusCancelled Status = "cancelled"
	StatusRedeemed  Status = "redeemed"
	StatusRevoked   Status = "revoked"
)

// SenderType represents the type of token sender.
type SenderType string

const (
	SenderTypeIndividual SenderType = "individual"
	SenderTypeBusiness   SenderType = "business"
)

// RequestStatus represents the token request status.
type RequestStatus string

const (
	RequestStatusPending   RequestStatus = "pending"
	RequestStatusApproved  RequestStatus = "approved"
	RequestStatusRejected  RequestStatus = "rejected"
	RequestStatusExpired   RequestStatus = "expired"
	RequestStatusCancelled RequestStatus = "cancelled"
)

// ActorType represents who performed an action on a token.
type ActorType string

const (
	ActorTypeSender    ActorType = "sender"
	ActorTypeRecipient ActorType = "recipient"
	ActorTypeSystem    ActorType = "system"
)

// Method represents how the token action was performed.
type Method string

const (
	MethodScan Method = "scan"
	MethodUSSD Method = "ussd"
	MethodCode Method = "code"
)

// Token represents a payment token.
type Token struct {
	ID                string          `json:"id"`
	Code              string          `json:"code"`
	Amount            decimal.Decimal `json:"amount"`
	SenderID          string          `json:"sender_id"`
	SenderWalletID    int64           `json:"sender_wallet_id"`
	SenderType        SenderType      `json:"sender_type"`
	RecipientID       *string         `json:"recipient_id,omitempty"`
	RecipientWalletID *int64          `json:"recipient_wallet_id,omitempty"`
	Country           string          `json:"country"`
	Currency          *string         `json:"currency,omitempty"`
	Conditional       bool            `json:"conditional"`
	Directed          bool            `json:"directed"`
	Status            Status          `json:"status"`
	ApprovedAt        *time.Time      `json:"approved_at,omitempty"`
	TransactionID     *string         `json:"transaction_id,omitempty"`
	QRImageURL        *string         `json:"qr_image_url,omitempty"`
	ExpiresAt         time.Time       `json:"expires_at"`
	Reference         string          `json:"reference"`
	ConsumerReference *string         `json:"consumer_reference,omitempty"`
	LienReference     *string         `json:"lien_reference,omitempty"`
	LienStatus        *string         `json:"lien_status,omitempty"`
	LienReleasedAt    *time.Time      `json:"lien_released_at,omitempty"`
	Metadata          json.RawMessage `json:"metadata,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

// History represents a token status change history entry.
type History struct {
	ID         string          `json:"id"`
	TokenID    string          `json:"token_id"`
	FromStatus Status          `json:"from_status"`
	ToStatus   Status          `json:"to_status"`
	Country    string          `json:"country"`
	ActorID    *string         `json:"actor_id,omitempty"`
	ActorType  *ActorType      `json:"actor_type,omitempty"`
	Method     *Method         `json:"method,omitempty"`
	Reason     *string         `json:"reason,omitempty"`
	IPAddress  *string         `json:"ip_address,omitempty"`
	DeviceInfo json.RawMessage `json:"device_info,omitempty"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
	ChangedAt  time.Time       `json:"changed_at"`
	CreatedAt  time.Time       `json:"created_at"`
}

// Request represents a token redemption request.
type Request struct {
	ID              string          `json:"id"`
	TokenID         string          `json:"token_id"`
	RecipientID     string          `json:"recipient_id"`
	SenderID        string          `json:"sender_id"`
	Status          RequestStatus   `json:"status"`
	RequestedAt     time.Time       `json:"requested_at"`
	ApprovedAt      *time.Time      `json:"approved_at,omitempty"`
	RejectedAt      *time.Time      `json:"rejected_at,omitempty"`
	RejectionReason *string         `json:"rejection_reason,omitempty"`
	Metadata        json.RawMessage `json:"metadata,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// TokenRequestMetadata is the JSON written to token_request.metadata when a conditional redemption request is created.
// Use this type for marshal/unmarshal — not map[string]string, which fails if any value is non-string (e.g. numbers or nested objects).
type TokenRequestMetadata struct {
	RecipientType string `json:"recipient_type"`
}

// ParseTokenRequestMetadata decodes token_request.metadata from the DB.
func ParseTokenRequestMetadata(raw json.RawMessage) (TokenRequestMetadata, error) {
	if len(raw) == 0 {
		return TokenRequestMetadata{}, fmt.Errorf("metadata is empty")
	}
	var m TokenRequestMetadata
	if err := json.Unmarshal(raw, &m); err != nil {
		return TokenRequestMetadata{}, fmt.Errorf("parse token request metadata: %w", err)
	}
	return m, nil
}

// NormalizedRecipientType returns "customer" or "business", or an error if missing/invalid.
func (m TokenRequestMetadata) NormalizedRecipientType() (string, error) {
	rt := strings.ToLower(strings.TrimSpace(m.RecipientType))
	if rt != "customer" && rt != "business" {
		return "", fmt.Errorf("recipient_type must be customer or business, got %q", m.RecipientType)
	}
	return rt, nil
}

// GenerateParams contains parameters for generating a token.
// Wallet is derived from sender_id + currency (one wallet per currency per customer).
// Reference is always generated internally (TOK- + ULID); ConsumerReference is optional for third-party correlation.
type GenerateParams struct {
	SenderID          string          `json:"sender_id"`
	Amount            decimal.Decimal `json:"amount"`
	Country           string          `json:"country"`
	Currency          string          `json:"currency"`
	Conditional       bool            `json:"conditional"`
	Directed          bool            `json:"directed"`
	RecipientID       *string         `json:"recipient_id,omitempty"`
	ExpiresAt         *time.Time      `json:"expires_at,omitempty"`
	Reference         string          `json:"reference"`                    // Set by handler; always TOK- + ULID
	ConsumerReference *string         `json:"consumer_reference,omitempty"` // Optional; for third-party idempotency/correlation
	Narration         *string         `json:"narration,omitempty"`          // Optional; stored in metadata.narration and used on redemption transaction
	Metadata          json.RawMessage `json:"metadata,omitempty"`
}

// RedeemParams contains parameters for redeeming a token.
// RecipientID and RecipientType are set from auth context in the handler, not from the request.
type RedeemParams struct {
	TokenCode     string          `json:"token_code" validate:"required"`
	RecipientID   string          `json:"-"` // Set from auth, never from request
	RecipientType string          `json:"-"` // "customer" or "business", set from auth
	Method        Method          `json:"method,omitempty"`
	IPAddress     *string         `json:"ip_address,omitempty"`
	DeviceInfo    json.RawMessage `json:"device_info,omitempty"`
	InventoryID   *string         `json:"inventory_id,omitempty"` // Optional; reserved for product/inventory flows
}

// ActionRequestParams contains parameters for actioning a token request.
// TokenRequestID and ActorID are set by the handler from path and auth, not from the request body.
type ActionRequestParams struct {
	TokenRequestID  string  `json:"-"` // Set from path param
	ActorID         string  `json:"-"` // Set from auth (token sender who approves/rejects)
	Action          string  `json:"action" validate:"required,oneof=approve reject"`
	RejectionReason *string `json:"rejection_reason,omitempty"`
}

// GenerateResult contains the result of token generation.
type GenerateResult struct {
	ID             string          `json:"id"`
	Code           string          `json:"code"`
	Amount         decimal.Decimal `json:"amount"`
	Currency       string          `json:"currency"`
	ExpiresAt      time.Time       `json:"expires_at"`
	TransactionFee decimal.Decimal `json:"transaction_fee"`
	Reference      string          `json:"reference"`
}

// RedeemResult contains the result of token redemption.
type RedeemResult struct {
	Status         string     `json:"status"`
	TokenRequestID *string    `json:"token_request_id,omitempty"`
	RequestedAt    *time.Time `json:"requested_at,omitempty"`
	Reference      *string    `json:"reference,omitempty"`
	TokenID        *string    `json:"token_id,omitempty"`
}

// Filter contains filter options for listing tokens.
type Filter struct {
	SenderID    *string
	RecipientID *string
	Status      *Status
	Country     *string
	FromDate    *time.Time
	ToDate      *time.Time
	Page        int
	PerPage     int
}

// DefaultFilter returns a filter with default values.
func DefaultFilter() Filter {
	return Filter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the limit for pagination.
func (f Filter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the offset for pagination.
func (f Filter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// CreateHistoryParams contains parameters for creating a history entry.
type CreateHistoryParams struct {
	TokenID    string
	FromStatus Status
	ToStatus   Status
	Country    string
	ActorID    *string
	ActorType  *ActorType
	Method     *Method
	Reason     *string
	IPAddress  *string
	DeviceInfo json.RawMessage
	Metadata   json.RawMessage
}

// CreateRequestParams contains parameters for creating a token request.
type CreateRequestParams struct {
	TokenID     string
	RecipientID string
	SenderID    string
	Metadata    json.RawMessage
}

// UpdateRequestParams contains parameters for updating a token request.
type UpdateRequestParams struct {
	Status          *RequestStatus
	RejectionReason *string
}

// UpdateTokenParams contains parameters for updating a token.
type UpdateTokenParams struct {
	RecipientID       *string
	RecipientWalletID *int64
	Status            *Status
	TransactionID     *string
	LienReference     *string
	LienStatus        *string
	LienReleasedAt    *time.Time
}

// Constants for token configuration.
const (
	// DefaultExpiryHours is the default token expiry time in hours.
	DefaultExpiryHours = 24

	// MaxRejectionsPerRecipient is the maximum number of rejections allowed per recipient.
	MaxRejectionsPerRecipient = 3

	// CooldownMinutes is the cooldown period between requests in minutes.
	CooldownMinutes = 5

	// ApprovalTimeoutMinutes is the timeout for approval requests in minutes.
	ApprovalTimeoutMinutes = 5

	// TokenCodeLength is the length of the token code.
	TokenCodeLength = 12

	// Tier2ThresholdNGN is the amount threshold requiring Tier 2 KYC.
	Tier2ThresholdNGN = 50000
)

// StreamEvent represents a single SSE event for token status streaming.
type StreamEvent struct {
	ID        string          `json:"id"`        // Event ID (token ID)
	Event     string          `json:"event"`     // Event type (e.g., "status_update", "redeemed", "expired")
	Timestamp time.Time       `json:"timestamp"` // When the event was emitted
	Data      json.RawMessage `json:"data"`      // Token payload as JSON
}

// StreamStatusPayload represents the data payload for token status stream events.
type StreamStatusPayload struct {
	TokenID        string          `json:"token_id"`
	Code           string          `json:"code"`
	Status         Status          `json:"status"`
	PreviousStatus *Status         `json:"previous_status,omitempty"`
	Amount         decimal.Decimal `json:"amount"`
	Currency       string          `json:"currency,omitempty"`
	SenderID       string          `json:"sender_id,omitempty"`
	RecipientID    *string         `json:"recipient_id,omitempty"`
	UpdatedAt      *time.Time      `json:"updated_at,omitempty"`
	ExpiresAt      time.Time       `json:"expires_at"`
	Metadata       map[string]any  `json:"metadata,omitempty"`
}
