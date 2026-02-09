package inquiry

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// Status is the inquiry lifecycle state.
type Status string

const (
	StatusPending   Status = "pending"
	StatusViewed    Status = "viewed"
	StatusClosed    Status = "closed"
	StatusCancelled Status = "cancelled"
	StatusExpired   Status = "expired"
)

// RequesterType identifies who created the inquiry.
type RequesterType string

const (
	RequesterCustomer RequesterType = "customer"
	RequesterBusiness RequesterType = "business"
)

// Inquiry is a purchase-intent message to a business.
type Inquiry struct {
	ID               string          `json:"id"`
	RequesterID      string          `json:"requester_id"`
	RequesterType    RequesterType   `json:"requester_type"`
	TargetBusinessID string          `json:"target_business_id"`
	Title            string          `json:"title"`
	Description      *string         `json:"description,omitempty"`
	Amount           *decimal.Decimal `json:"amount,omitempty"`
	Currency         string          `json:"currency"`
	Status           Status          `json:"status"`

	// Contact snapshot shared with target business (only visible when pending/viewed)
	RequesterPhone *string `json:"requester_phone,omitempty"`
	RequesterEmail *string `json:"requester_email,omitempty"`

	Metadata  json.RawMessage `json:"metadata,omitempty"`
	ExpiresAt *time.Time      `json:"expires_at,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// CreateParams is input for creating an inquiry.
type CreateParams struct {
	RequesterID      string          `json:"-"`
	RequesterType    RequesterType   `json:"-"`
	TargetBusinessID string          `json:"target_business_id" validate:"required"`
	Title            string          `json:"title" validate:"required"`
	Description      *string         `json:"description,omitempty"`
	Amount           *decimal.Decimal `json:"amount,omitempty"`
	Currency         string          `json:"currency,omitempty"`
	Metadata         json.RawMessage `json:"metadata,omitempty"`

	// Contact sharing toggles - at least one must be true
	SharePhone bool `json:"share_phone"`
	ShareEmail bool `json:"share_email"`
}

// PatchParams updates inquiry status (close / cancel).
type PatchParams struct {
	Status Status `json:"status" validate:"required"`
}

// ListRole filters whose inquiries to list.
type ListRole string

const (
	RoleRequester ListRole = "requester"
	RoleTarget    ListRole = "target"
)

// Filter lists inquiries for the authenticated user.
type Filter struct {
	Role   ListRole
	Status *Status
	Page   int
	PerPage int
}

// DefaultFilter returns pagination defaults.
func DefaultFilter() Filter {
	return Filter{Page: 1, PerPage: 20}
}

func (f Filter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

func (f Filter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}
