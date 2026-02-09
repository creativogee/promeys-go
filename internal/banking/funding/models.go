package funding

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// Channel represents a funding channel type.
type Channel string

const (
	ChannelVirtualAccount Channel = "virtual_account"
	ChannelCard           Channel = "card"
	ChannelBankAccount    Channel = "bank_account"
	ChannelUSSD           Channel = "ussd"
	ChannelMobileMoney    Channel = "mobile_money"
	ChannelBankTransfer   Channel = "bank_transfer"
)

// Status represents the status of a funding request.
type Status string

const (
	StatusInitiated           Status = "initiated"
	StatusPendingVerification Status = "pending_verification"
	StatusVerified            Status = "verified"
	StatusSettled             Status = "settled"
	StatusFailed              Status = "failed"
	StatusReversed            Status = "reversed"
	StatusExpired             Status = "expired"
)

// Method represents a saved funding method.
type Method struct {
	ID                int64           `json:"id"`
	CustomerID        *string         `json:"customer_id,omitempty"`
	BusinessID        *string         `json:"business_id,omitempty"`
	Channel           Channel         `json:"channel"`
	ProviderID        string          `json:"provider_id"`
	AuthorizationCode string          `json:"authorization_code"`
	Details           json.RawMessage `json:"details"`
	IsActive          bool            `json:"is_active"`
	IsDefault         bool            `json:"is_default"`
	ExpiresAt         *time.Time      `json:"expires_at,omitempty"`
	Nickname          *string         `json:"nickname,omitempty"`
	Metadata          json.RawMessage `json:"metadata,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
	LastUsedAt        *time.Time      `json:"last_used_at,omitempty"`
}

// CreateMethodParams contains parameters for creating a funding method.
type CreateMethodParams struct {
	CustomerID        *string        `json:"customer_id,omitempty"`
	BusinessID        *string        `json:"business_id,omitempty"`
	Channel           Channel        `json:"channel" validate:"required"`
	ProviderID        string         `json:"provider_id" validate:"required"`
	AuthorizationCode string         `json:"authorization_code" validate:"required"`
	Details           map[string]any `json:"details" validate:"required"`
	ExpiresAt         *time.Time     `json:"expires_at,omitempty"`
	Nickname          *string        `json:"nickname,omitempty"`
	Metadata          map[string]any `json:"metadata,omitempty"`
}

// UpdateMethodParams contains parameters for updating a funding method.
type UpdateMethodParams struct {
	Nickname *string `json:"nickname,omitempty"`
}

// InitiateParams contains parameters for initiating a funding request.
// FundingMethodID is required; wallet_id, channel, provider, currency, country are derived from it.
type InitiateParams struct {
	WalletID          int64           `json:"wallet_id,omitempty"` // set by resolveParamsFromFundingMethod
	CustomerID        *string         `json:"customer_id,omitempty"`
	BusinessID        *string         `json:"business_id,omitempty"`
	Amount            decimal.Decimal `json:"amount" validate:"required,gt=0"`
	Currency          string          `json:"currency,omitempty"`
	Country           string          `json:"country,omitempty"`
	Channel           Channel         `json:"channel,omitempty"`
	Provider          *string         `json:"provider,omitempty"`
	FundingMethodID   string          `json:"funding_method_id"`
	ConsumerReference *string         `json:"consumer_reference,omitempty"`
	Metadata          map[string]any  `json:"metadata,omitempty"`
	// VirtualAccountID: set when reusing dynamic VA, stored in transaction metadata
	VirtualAccountID *int64 `json:"-"`
	// FundingMethodVA: when true, VA details come from funding method; do not create virtual_account record
	FundingMethodVA bool `json:"-"`
}

// InitiateResult contains the result of initiating a funding request.
type InitiateResult struct {
	Reference         string                 `json:"reference"`
	ProviderReference *string                `json:"provider_reference,omitempty"`
	Status            Status                 `json:"status"`
	VirtualAccount    *VirtualAccountDetails `json:"virtual_account,omitempty"`
	RedirectURL       *string                `json:"redirect_url,omitempty"`
	PaymentCode       *string                `json:"payment_code,omitempty"`
	FailureReason     *string                `json:"failure_reason,omitempty"`
	Metadata          map[string]any         `json:"metadata,omitempty"`
}

// VirtualAccountDetails contains virtual account information.
type VirtualAccountDetails struct {
	AccountNumber  string          `json:"account_number"`
	AccountName    string          `json:"account_name"`
	BankName       string          `json:"bank_name"`
	BankCode       string          `json:"bank_code,omitempty"`
	ExpectedAmount decimal.Decimal `json:"expected_amount"`
	Permanent      bool            `json:"permanent"`
	ExpiresAt      *time.Time      `json:"expires_at,omitempty"`
	WalletID       int64           `json:"wallet_id"`
	Provider       string          `json:"provider"`
}

// FundingDetailsResult is the response for GET funding details (reference).
// Includes status so the client can show "Settled" vs "Pay to this account".
type FundingDetailsResult struct {
	Status         Status                 `json:"status"`
	VirtualAccount *VirtualAccountDetails `json:"virtual_account,omitempty"`
}

// StatusResult contains the status of a funding request.
type StatusResult struct {
	Reference string          `json:"reference"`
	Status    Status          `json:"status"`
	Amount    decimal.Decimal `json:"amount,omitempty"`
	Currency  string          `json:"currency,omitempty"`
	UpdatedAt *time.Time      `json:"updated_at,omitempty"`
	Metadata  map[string]any  `json:"metadata,omitempty"`
}

// SettleFundingResult is the result of settling a funding transaction (journal posted, status updated).
type SettleFundingResult struct {
	Reference       string          `json:"reference"`
	JournalEntryID  int64           `json:"journal_entry_id"`
	TransactionType string          `json:"transaction_type"`
	Amount          decimal.Decimal `json:"amount"`
}

// VerificationResult contains the result of verifying a funding request.
type VerificationResult struct {
	Verified          bool             `json:"verified"`
	Status            Status           `json:"status"`
	AmountReceived    *decimal.Decimal `json:"amount_received,omitempty"`
	SettledAt         *time.Time       `json:"settled_at,omitempty"`
	ProviderReference *string          `json:"provider_reference,omitempty"`
	FailureReason     *string          `json:"failure_reason,omitempty"`
	Metadata          map[string]any   `json:"metadata,omitempty"`
}

// VirtualAccount represents a virtual account record in the database.
type VirtualAccount struct {
	ID              int64           `json:"id"`
	FundingMethodID *string         `json:"funding_method_id,omitempty"` // NULL for wallet-level permanent VAs
	OwnerType       string          `json:"owner_type"`
	WalletID        int64           `json:"wallet_id"`
	AccountNumber   string          `json:"account_number"`
	AccountName     string          `json:"account_name"`
	BankName        string          `json:"bank_name"`
	BankCode        *string         `json:"bank_code,omitempty"`
	ExpectedAmount  decimal.Decimal `json:"expected_amount"`
	Permanent       bool            `json:"permanent"`
	Provider        string          `json:"provider"`
	ExpiresAt       *time.Time      `json:"expires_at,omitempty"`
	DeletedAt       *time.Time      `json:"deleted_at,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// CreateVirtualAccountParams contains parameters for creating a virtual account record.
type CreateVirtualAccountParams struct {
	FundingMethodID *string         `json:"funding_method_id,omitempty"`
	OwnerType       string          `json:"owner_type"`
	WalletID        int64           `json:"wallet_id"`
	AccountNumber   string          `json:"account_number"`
	AccountName     string          `json:"account_name"`
	BankName        string          `json:"bank_name"`
	BankCode        *string         `json:"bank_code,omitempty"`
	ExpectedAmount  decimal.Decimal `json:"expected_amount"`
	Permanent       bool            `json:"permanent"`
	Provider        string          `json:"provider"`
	ExpiresAt       *time.Time      `json:"expires_at,omitempty"`
}

// MethodFilter contains filters for listing funding methods.
type MethodFilter struct {
	CustomerID *string  `json:"customer_id,omitempty"`
	BusinessID *string  `json:"business_id,omitempty"`
	Channel    *Channel `json:"channel,omitempty"`
	IsActive   *bool    `json:"is_active,omitempty"`
	Page       int      `json:"page"`
	PerPage    int      `json:"per_page"`
}

// DefaultMethodFilter returns a filter with default pagination values.
func DefaultMethodFilter() MethodFilter {
	return MethodFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f MethodFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f MethodFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// StreamEvent represents a single SSE event for funding status streaming.
type StreamEvent struct {
	ID        string          `json:"id"`        // Event ID (reference or transaction ID)
	Event     string          `json:"event"`     // Event type (e.g., "status_update", "settled", "failed")
	Timestamp time.Time       `json:"timestamp"` // When the event was emitted
	Data      json.RawMessage `json:"data"`      // Status payload as JSON
}

// StreamStatusPayload represents the data payload for funding status stream events.
type StreamStatusPayload struct {
	Reference       string          `json:"reference"`
	Status          Status          `json:"status"`
	PreviousStatus  *Status         `json:"previous_status,omitempty"`
	Amount          decimal.Decimal `json:"amount,omitempty"`
	Currency        string          `json:"currency,omitempty"`
	Channel         Channel         `json:"channel,omitempty"`
	UpdatedAt       *time.Time      `json:"updated_at,omitempty"`
	SettledAt       *time.Time      `json:"settled_at,omitempty"`
	FailureReason   *string         `json:"failure_reason,omitempty"`
	Metadata        map[string]any  `json:"metadata,omitempty"`
}
