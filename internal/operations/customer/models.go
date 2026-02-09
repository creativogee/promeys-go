package customer

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// Status represents the customer account status.
type Status string

const (
	StatusActive   Status = "active"
	StatusInactive Status = "inactive"
	StatusDeleted  Status = "deleted"
)

// KYCLevel represents the customer KYC verification level.
type KYCLevel int

const (
	KYCLevelTier1 KYCLevel = 1
	KYCLevelTier2 KYCLevel = 2
	KYCLevelTier3 KYCLevel = 3
)

// Customer represents a customer entity.
type Customer struct {
	ID          string          `json:"id"`
	ExternalID  *string         `json:"external_id,omitempty"`
	BusinessID  *string         `json:"business_id,omitempty"`
	Email       *string         `json:"email,omitempty"`
	PhoneNumber string          `json:"phone_number"`
	FirstName   *string         `json:"first_name,omitempty"`
	LastName    *string         `json:"last_name,omitempty"`
	Country     string          `json:"country"`
	BVN         *string         `json:"-"` // Argon2id hash, never exposed
	NIN         *string         `json:"-"` // Argon2id hash, never exposed
	KYCLevel    KYCLevel        `json:"kyc_level"`
	Status      Status          `json:"status"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// TopicCustomerCreated is the Kafka topic for customer.created events (used by outbox writer).
const TopicCustomerCreated = "customer.created"

// CustomerCreatedPayload is the outbox/Kafka payload for customer.created.
type CustomerCreatedPayload struct {
	CustomerID  string  `json:"customer_id"`
	PhoneNumber string  `json:"phone_number"`
	Country     string  `json:"country"`
	Email       *string `json:"email,omitempty"`
	FirstName   *string `json:"first_name,omitempty"`
	LastName    *string `json:"last_name,omitempty"`
	KYCLevel    int     `json:"kyc_level"`
}

// CustomerUpdatedPayload is the outbox/Kafka payload for customer.updated.
type CustomerUpdatedPayload struct {
	CustomerID string `json:"customer_id"`
}

// CustomerKYCUpdatedPayload is the outbox/Kafka payload for customer.kyc_updated.
type CustomerKYCUpdatedPayload struct {
	CustomerID string `json:"customer_id"`
	KYCLevel   int    `json:"kyc_level"`
}

// CustomerStatusChangedPayload is the outbox/Kafka payload for customer.status_changed.
type CustomerStatusChangedPayload struct {
	CustomerID string `json:"customer_id"`
	Status     string `json:"status"`
}

// CustomerDeletedPayload is the outbox/Kafka payload for customer.deleted.
type CustomerDeletedPayload struct {
	CustomerID string `json:"customer_id"`
}

// CreateParams contains parameters for creating a customer.
type CreateParams struct {
	ExternalID  *string         `json:"external_id,omitempty"`
	BusinessID  *string         `json:"business_id,omitempty"`
	Email       *string         `json:"email" validate:"omitempty,email"`
	PhoneNumber string          `json:"phone_number" validate:"required,e164"`
	FirstName   *string         `json:"first_name,omitempty"`
	LastName    *string         `json:"last_name,omitempty"`
	Country     string          `json:"country" validate:"required,len=2"`
	Password    string          `json:"password" validate:"required,password"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
}

// UpdateParams contains parameters for updating a customer.
type UpdateParams struct {
	FirstName *string         `json:"first_name,omitempty"`
	LastName  *string         `json:"last_name,omitempty"`
	Email     *string         `json:"email,omitempty" validate:"omitempty,email"`
	Metadata  json.RawMessage `json:"metadata,omitempty"`
}

// UpdateKYCParams contains parameters for updating customer KYC data.
type UpdateKYCParams struct {
	BVN      *string  `json:"bvn,omitempty"` // Will be hashed before storage
	NIN      *string  `json:"nin,omitempty"` // Will be hashed before storage
	KYCLevel KYCLevel `json:"kyc_level,omitempty" validate:"omitempty,oneof=1 2 3"`
}

// Filter contains filters for listing customers.
type Filter struct {
	BusinessID *string `json:"business_id,omitempty"`
	Status     *Status `json:"status,omitempty"`
	KYCLevel   *int    `json:"kyc_level,omitempty"`
	Country    *string `json:"country,omitempty"`
	Search     *string `json:"search,omitempty"` // Searches email, phone, first_name, last_name
	Page       int     `json:"page"`
	PerPage    int     `json:"per_page"`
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

// Values for customer_activity.activity_type.
const (
	ActivityAccountCreated     = "account_created"
	ActivityProfileUpdated     = "profile_updated"
	ActivityKYCUpdated         = "kyc_updated"
	ActivityStatusChanged      = "status_changed"
	ActivityAccountDeleted     = "account_deleted"
	ActivityLogin              = "login"
	ActivityDocumentsRequested = "documents_requested"
)

// Track inserts one row into customer_activity.
type Track struct {
	CustomerID   string
	ActivityType string
	Description  string
	Metadata     json.RawMessage
	IPAddress    *string
	UserAgent    *string
}

// Activity represents a customer activity record.
type Activity struct {
	ID           string          `json:"id"`
	CustomerID   string          `json:"customer_id"`
	ActivityType string          `json:"activity_type"`
	Description  string          `json:"description"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
	IPAddress    *string         `json:"ip_address,omitempty"`
	UserAgent    *string         `json:"user_agent,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
}

// ActivityFilter contains filters for listing activities.
type ActivityFilter struct {
	CustomerID   *string    `json:"customer_id,omitempty"`
	ActivityType *string    `json:"activity_type,omitempty"`
	FromDate     *time.Time `json:"from_date,omitempty"`
	ToDate       *time.Time `json:"to_date,omitempty"`
	Page         int        `json:"page"`
	PerPage      int        `json:"per_page"`
}

func DefaultActivityFilter() ActivityFilter {
	return ActivityFilter{
		Page:    1,
		PerPage: 20,
	}
}

func (f ActivityFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

func (f ActivityFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// CustomerWalletInfo contains wallet info for a customer.
type CustomerWalletInfo struct {
	ID       int64           `json:"id"`
	Currency string          `json:"currency"`
	Status   string          `json:"status"`
	Balance  decimal.Decimal `json:"balance"`
}

// KYCStatus represents detailed KYC status for a customer.
type KYCStatus struct {
	CustomerID         string          `json:"customer_id"`
	KYCLevel           KYCLevel        `json:"kyc_level"`
	Status             string          `json:"status"`
	DocumentsRequired  []string        `json:"documents_required,omitempty"`
	DocumentsSubmitted []string        `json:"documents_submitted,omitempty"`
	PendingSince       *time.Time      `json:"pending_since,omitempty"`
	VerifiedAt         *time.Time      `json:"verified_at,omitempty"`
	UpdatedAt          time.Time       `json:"updated_at"`
	TierLimits         json.RawMessage `json:"tier_limits"` // from get_kyc_tier_requirements(kyc_level); always present (COALESCE to tier 1 in SQL)
}

// KYCPendingSummary represents a summary of pending KYC verifications.
type KYCPendingSummary struct {
	TotalPending   int64 `json:"total_pending"`
	Tier1Pending   int64 `json:"tier1_pending"`
	Tier2Pending   int64 `json:"tier2_pending"`
	Tier3Pending   int64 `json:"tier3_pending"`
	OverdueCount   int64 `json:"overdue_count"`
	SubmittedToday int64 `json:"submitted_today"`
}

// RequestDocumentsParams contains parameters for requesting documents.
type RequestDocumentsParams struct {
	CustomerID    string   `json:"customer_id" validate:"required"`
	DocumentTypes []string `json:"document_types" validate:"required"`
	Reason        string   `json:"reason" validate:"required"`
	RequestedBy   string   `json:"requested_by" validate:"required"`
}

// CustomerTransaction represents a transaction for a customer.
type CustomerTransaction struct {
	ID              string          `json:"id"`
	TransactionType string          `json:"transaction_type"`
	Amount          decimal.Decimal `json:"amount"`
	Currency        string          `json:"currency"`
	Status          string          `json:"status"`
	Description     *string         `json:"description,omitempty"`
	Reference       string          `json:"reference"`
	AnchorReference *string         `json:"anchor_reference,omitempty"` // set for satellite legs (fees, stamp duty, etc.)
	CreatedAt       time.Time       `json:"created_at"`
}

// CustomerTransactionCurrencyStats aggregates completed/confirmed CBS transactions for one currency.
type CustomerTransactionCurrencyStats struct {
	Currency        string          `json:"currency"`
	CompletedCount  int64           `json:"completed_count"`
	CompletedVolume decimal.Decimal `json:"completed_volume"`
	OutboundVolume  decimal.Decimal `json:"outbound_volume"` // customer is sender
	InboundVolume   decimal.Decimal `json:"inbound_volume"`  // customer is recipient
}

// CustomerTransactionStats is lifetime (settled) transaction aggregates for admin Customer 360.
type CustomerTransactionStats struct {
	CompletedTransactionCount int64                              `json:"completed_transaction_count"`
	LastCompletedAt           *time.Time                         `json:"last_completed_at,omitempty"`
	ByCurrency                []CustomerTransactionCurrencyStats `json:"by_currency"`
}

// TransactionFilter for customer transactions.
type TransactionFilter struct {
	TransactionType *string    `json:"transaction_type,omitempty"`
	Status          *string    `json:"status,omitempty"`
	FromDate        *time.Time `json:"from_date,omitempty"`
	ToDate          *time.Time `json:"to_date,omitempty"`
	// ExcludeSatellites when true omits satellite legs (rows with anchor_reference set).
	ExcludeSatellites bool `json:"exclude_satellites,omitempty"`
	Page              int    `json:"page"`
	PerPage           int    `json:"per_page"`
}

func DefaultTransactionFilter() TransactionFilter {
	return TransactionFilter{
		Page:    1,
		PerPage: 20,
	}
}

func (f TransactionFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

func (f TransactionFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}
