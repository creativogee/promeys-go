package fundingmethod

import (
	"encoding/json"
	"time"
)

// MethodType represents the type of funding method.
type MethodType string

const (
	MethodTypeCard           MethodType = "card"
	MethodTypeBankAccount    MethodType = "bank_account"
	MethodTypeDirectDebit    MethodType = "direct_debit"
	MethodTypeVirtualAccount MethodType = "virtual_account"
)

// MethodStatus represents the status of a funding method.
type MethodStatus string

const (
	MethodStatusActive   MethodStatus = "active"
	MethodStatusInactive MethodStatus = "inactive"
	MethodStatusExpired  MethodStatus = "expired"
	MethodStatusFailed   MethodStatus = "failed"
)

// OwnerType represents the type of owner.
type OwnerType string

const (
	OwnerTypeCustomer OwnerType = "customer"
	OwnerTypeBusiness OwnerType = "business"
)

// FundingMethod represents a saved payment method.
type FundingMethod struct {
	ID            string          `json:"id"`
	OwnerID       string          `json:"owner_id"`
	OwnerType     OwnerType       `json:"owner_type"`
	Type          MethodType      `json:"type"`
	Provider      string          `json:"provider"`
	Status        MethodStatus    `json:"status"`
	IsDefault     bool            `json:"is_default"`
	Label         *string         `json:"label,omitempty"`
	Last4         *string         `json:"last4,omitempty"`
	ExpiryMonth   *int            `json:"expiry_month,omitempty"`
	ExpiryYear    *int            `json:"expiry_year,omitempty"`
	CardBrand     *string         `json:"card_brand,omitempty"`
	BankName      *string         `json:"bank_name,omitempty"`
	BankCode      *string         `json:"bank_code,omitempty"`
	AccountNumber *string         `json:"account_number,omitempty"`
	AccountName   *string         `json:"account_name,omitempty"`
	Currency      string          `json:"currency"`
	Country       string          `json:"country"`
	LastUsedAt    *time.Time      `json:"last_used_at,omitempty"`
	UsageCount    int             `json:"usage_count"`
	Metadata      json.RawMessage `json:"metadata,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// CreateFundingMethodParams contains parameters for creating a funding method.
// OwnerID and OwnerType are set by the handler from auth context; do not send in request.
type CreateFundingMethodParams struct {
	OwnerID       string          `json:"-"` // Set from auth in handler
	OwnerType     OwnerType       `json:"-"` // Set from auth in handler
	Type          MethodType      `json:"type" validate:"required"`
	Provider      string          `json:"provider" validate:"required"`
	Permanent     *bool           `json:"permanent,omitempty"` // For virtual_account: true = partner bank issues account, false/nil = dynamic VA per initiate (default)
	Label         *string         `json:"label,omitempty"`
	Last4         *string         `json:"last4,omitempty"`
	ExpiryMonth   *int            `json:"expiry_month,omitempty"`
	ExpiryYear    *int            `json:"expiry_year,omitempty"`
	CardBrand     *string         `json:"card_brand,omitempty"`
	BankName      *string         `json:"bank_name,omitempty"`
	BankCode      *string         `json:"bank_code,omitempty"`
	AccountNumber *string         `json:"account_number,omitempty"`
	AccountName   *string         `json:"account_name,omitempty"`
	Currency      string          `json:"currency" validate:"required,len=3"`
	Country       string          `json:"country" validate:"required"`
	Metadata      json.RawMessage `json:"metadata,omitempty"`
}

// UpdateFundingMethodParams contains parameters for updating a funding method.
type UpdateFundingMethodParams struct {
	Label         *string       `json:"label,omitempty"`
	IsDefault     *bool         `json:"is_default,omitempty"`
	Status        *MethodStatus `json:"status,omitempty"`
	AccountNumber *string       `json:"account_number,omitempty"` // VA details from partner bank
	AccountName   *string       `json:"account_name,omitempty"`
	BankName      *string       `json:"bank_name,omitempty"`
	BankCode      *string       `json:"bank_code,omitempty"`
}

// Filter contains filter options for listing funding methods.
type Filter struct {
	OwnerID   *string
	OwnerType *OwnerType
	Type      *MethodType
	Status    *MethodStatus
	IsDefault *bool
	Page      int
	PerPage   int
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
