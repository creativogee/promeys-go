package mandate

import (
	"time"
)

// Status represents the status of a mandate.
type Status string

const (
	StatusActive    Status = "active"
	StatusInactive  Status = "inactive"
	StatusExpired   Status = "expired"
	StatusCancelled Status = "cancelled"
)

// OwnerType represents the type of owner for a mandate.
type OwnerType string

const (
	OwnerTypeCustomer OwnerType = "customer"
	OwnerTypeBusiness OwnerType = "business"
)

// Mandate represents authorization to use a funding method.
// Holds provider token (card), bank mandate code, or VA reference. Bank details copied at creation for bank_account only.
type Mandate struct {
	ID                string     `json:"id"`
	FundingMethodID   string     `json:"funding_method_id"`
	CustomerID        *string    `json:"customer_id,omitempty"`
	BusinessID        *string    `json:"business_id,omitempty"`
	BankAccountNumber *string    `json:"-"` // From funding method for bank_account; nil for card/VA
	BankCode          *string    `json:"bank_code,omitempty"`
	AuthorizationCode string     `json:"-"` // Never expose (provider token, bank mandate code)
	Country           string     `json:"country"`
	Status            Status     `json:"status"`
	ExpiresAt         *time.Time `json:"expires_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// Response returns a safe response representation of the mandate.
func (m *Mandate) Response() Response {
	resp := Response{
		ID:               m.ID,
		FundingMethodID:  m.FundingMethodID,
		BankAccountLast4: maskAccountNumber(ptrToString(m.BankAccountNumber)),
		BankCode:         ptrToString(m.BankCode),
		Country:          m.Country,
		Status:           m.Status,
		ExpiresAt:        m.ExpiresAt,
		CreatedAt:        m.CreatedAt,
	}

	if m.CustomerID != nil {
		resp.OwnerType = OwnerTypeCustomer
	} else if m.BusinessID != nil {
		resp.OwnerType = OwnerTypeBusiness
	}

	return resp
}

// Response is the API response (masked account number).
type Response struct {
	ID               string     `json:"id"`
	FundingMethodID  string     `json:"funding_method_id"`
	OwnerType        OwnerType  `json:"owner_type"`
	BankAccountLast4 string     `json:"bank_account_last4"`
	BankCode         string     `json:"bank_code"`
	Country          string     `json:"country"`
	Status           Status     `json:"status"`
	ExpiresAt        *time.Time `json:"expires_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

// CreateParams contains parameters for creating a mandate.
// Bank account details are derived from the funding method for bank_account type; nil for others.
type CreateParams struct {
	OwnerID           string     `json:"-"` // Set from auth context
	OwnerType         OwnerType  `json:"-"` // Set from auth context
	FundingMethodID   string     `json:"funding_method_id" validate:"required"`
	AuthorizationCode string     `json:"authorization_code" validate:"required"`
	Country           string     `json:"country" validate:"required"`
	ExpiresAt         *time.Time `json:"expires_at,omitempty"`
	// Populated by service from funding method for bank_account/direct_debit (not from request)
	BankAccountNumber *string `json:"-"`
	BankCode          *string `json:"-"`
}

// Filter contains filter options for listing mandates.
type Filter struct {
	CustomerID      *string
	BusinessID      *string
	FundingMethodID *string
	Status          *Status
	Country         *string
	Page            int
	PerPage         int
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

// maskAccountNumber returns the last 4 digits of an account number.
func maskAccountNumber(accountNumber string) string {
	if len(accountNumber) <= 4 {
		return accountNumber
	}
	return accountNumber[len(accountNumber)-4:]
}

// ptrToString returns empty string for nil pointer.
func ptrToString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
