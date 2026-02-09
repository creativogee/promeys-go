package transaction

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// Status represents the status of a transaction.
type Status string

const (
	StatusPending    Status = "pending"
	StatusProcessing Status = "processing"
	StatusConfirmed  Status = "confirmed"
	StatusCompleted  Status = "completed"
	StatusFailed     Status = "failed"
	StatusReversed   Status = "reversed"
	StatusExpired    Status = "expired"
)

// OwnerType represents the type of transaction participant.
type OwnerType string

const (
	OwnerTypeCustomer OwnerType = "customer"
	OwnerTypeBusiness OwnerType = "business"
)

// Transaction represents a transaction record.
type Transaction struct {
	ID                     int64            `json:"id"`
	Reference              string           `json:"reference"`
	ConsumerReference      *string          `json:"consumer_reference,omitempty"`
	ProviderReference      *string          `json:"provider_reference,omitempty"`
	Provider               *string          `json:"provider,omitempty"`
	TokenID                *string          `json:"token_id,omitempty"`
	SenderID               string           `json:"sender_id"`
	SenderType             OwnerType        `json:"sender_type"`
	RecipientID            *string          `json:"recipient_id,omitempty"`
	RecipientType          *OwnerType       `json:"recipient_type,omitempty"`
	TransactionType        string           `json:"transaction_type"`
	Amount                 decimal.Decimal  `json:"amount"`
	SenderFeeAmount        decimal.Decimal  `json:"sender_fee_amount"`
	RecipientFeeAmount     decimal.Decimal  `json:"recipient_fee_amount"`
	TotalAmount            decimal.Decimal  `json:"total_amount"`
	Currency               string           `json:"currency"`
	Country                string           `json:"country"`
	ExchangeRate           *decimal.Decimal `json:"exchange_rate,omitempty"`
	Status                 Status           `json:"status"`
	InitiatedAt            time.Time        `json:"initiated_at"`
	ConfirmedAt            *time.Time       `json:"confirmed_at,omitempty"`
	CompletedAt            *time.Time       `json:"completed_at,omitempty"`
	FailedAt               *time.Time       `json:"failed_at,omitempty"`
	ExpiredAt              *time.Time       `json:"expired_at,omitempty"`
	IsInternal             bool             `json:"is_internal"`
	RecipientAccountNumber *string          `json:"recipient_account_number,omitempty"`
	RecipientAccountName   *string          `json:"recipient_account_name,omitempty"`
	RecipientBankCode      *string          `json:"recipient_bank_code,omitempty"`
	SponsorInstructionID   *string          `json:"sponsor_instruction_id,omitempty"`
	Channel                *string          `json:"channel,omitempty"`
	IsGeopay               bool             `json:"is_geopay"`
	GeopayLocation         json.RawMessage  `json:"geopay_location,omitempty"`
	JournalEntryID         *int64           `json:"journal_entry_id,omitempty"`
	AnchorReference        *string          `json:"anchor_reference,omitempty"`
	Narration              *string          `json:"narration,omitempty"`
	FailureReason          *string          `json:"failure_reason,omitempty"`
	Metadata               json.RawMessage  `json:"metadata,omitempty"`
	CreatedAt              time.Time        `json:"created_at"`
	UpdatedAt              time.Time        `json:"updated_at"`
}

// History represents a transaction state change history entry.
type History struct {
	ID             int64           `json:"id"`
	TransactionRef string          `json:"transaction_id"` // transaction.reference (FK)
	FromState      *Status         `json:"from_state,omitempty"`
	ToState        Status          `json:"to_state"`
	TransitionAt   time.Time       `json:"transition_at"`
	Reason         *string         `json:"reason,omitempty"`
	Metadata       json.RawMessage `json:"metadata,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}

// CreateParams contains parameters for creating a transaction.
type CreateParams struct {
	Reference              string          `json:"reference" validate:"required"`
	ConsumerReference      *string         `json:"consumer_reference,omitempty"`
	ProviderReference      *string         `json:"provider_reference,omitempty"`
	Provider               *string         `json:"provider,omitempty"`
	SenderID               string          `json:"sender_id" validate:"required"`
	SenderType             OwnerType       `json:"sender_type" validate:"required"`
	RecipientID            *string         `json:"recipient_id,omitempty"`
	RecipientType          *OwnerType      `json:"recipient_type,omitempty"`
	TransactionType        string          `json:"transaction_type" validate:"required"`
	Amount                 decimal.Decimal `json:"amount" validate:"required"`
	SenderFeeAmount        decimal.Decimal `json:"sender_fee_amount"`
	RecipientFeeAmount     decimal.Decimal `json:"recipient_fee_amount"`
	Currency               string          `json:"currency" validate:"required,len=3"`
	Country                string          `json:"country" validate:"required"`
	IsInternal             bool            `json:"is_internal"`
	RecipientAccountNumber *string         `json:"recipient_account_number,omitempty"`
	RecipientAccountName   *string         `json:"recipient_account_name,omitempty"`
	RecipientBankCode      *string         `json:"recipient_bank_code,omitempty"`
	Channel                *string         `json:"channel,omitempty"`
	Narration              *string         `json:"narration,omitempty"`
	Metadata               map[string]any  `json:"metadata,omitempty"`
	IsGeopay               bool            `json:"is_geopay"`
	GeopayLocation         map[string]any  `json:"geopay_location,omitempty"`
	Status                 *Status         `json:"status,omitempty"` // Optional; defaults to "pending" when nil
	AnchorReference        *string         `json:"anchor_reference,omitempty"`
	JournalEntryID         *int64          `json:"journal_entry_id,omitempty"`
}

// UpdateStatusParams contains parameters for updating transaction status.
type UpdateStatusParams struct {
	Status        Status  `json:"status" validate:"required"`
	FailureReason *string `json:"failure_reason,omitempty"`
	Reason        *string `json:"reason,omitempty"`
}

// Filter contains filters for listing transactions.
type Filter struct {
	PartyID         *string    `json:"party_id,omitempty"`
	PartyType       *OwnerType `json:"party_type,omitempty"`
	SenderID        *string    `json:"sender_id,omitempty"`
	SenderType      *OwnerType `json:"sender_type,omitempty"`
	RecipientID     *string    `json:"recipient_id,omitempty"`
	TransactionType *string    `json:"transaction_type,omitempty"`
	Status          *Status    `json:"status,omitempty"`
	FromDate        *time.Time `json:"from_date,omitempty"`
	ToDate          *time.Time `json:"to_date,omitempty"`
	Currency          *string    `json:"currency,omitempty"`
	Page              int        `json:"page"`
	PerPage           int        `json:"per_page"`
	IncludeSatellites bool       `json:"include_satellites,omitempty"`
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

// AdminFilter contains filters for admin listing of all transactions.
type AdminFilter struct {
	TransactionType *string    `json:"transaction_type,omitempty"`
	Status          *Status    `json:"status,omitempty"`
	FromDate        *time.Time `json:"from_date,omitempty"`
	ToDate          *time.Time `json:"to_date,omitempty"`
	Currency        *string    `json:"currency,omitempty"`
	Page            int        `json:"page"`
	PerPage         int        `json:"per_page"`
}

// DefaultAdminFilter returns an admin filter with default pagination values.
func DefaultAdminFilter() AdminFilter {
	return AdminFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f AdminFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f AdminFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// TodayCountResult represents the result of counting today's transactions.
type TodayCountResult struct {
	Count  int64 `json:"count"`
	Amount decimal.Decimal `json:"amount"`
}
