package lien

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// LienType represents the type of lien.
type LienType string

const (
	LienTypeHold   LienType = "hold"   // Temporary hold (e.g., pending transaction)
	LienTypeFreeze LienType = "freeze" // Full account freeze (e.g., compliance)
)

// LienStatus represents the status of a lien.
type LienStatus string

const (
	LienStatusActive    LienStatus = "active"
	LienStatusReleased  LienStatus = "released"
	LienStatusExpired   LienStatus = "expired"
	LienStatusCancelled LienStatus = "cancelled"
)

// OwnerType represents the type of lien owner.
type OwnerType string

const (
	OwnerTypeCustomer OwnerType = "customer"
	OwnerTypeBusiness OwnerType = "business"
)

// Lien represents a wallet lien/hold.
type Lien struct {
	ID                int64           `json:"id"`
	LienReference     string          `json:"lien_reference"`
	OwnerID           string          `json:"owner_id"`
	OwnerType         OwnerType       `json:"owner_type"`
	WalletID          int64           `json:"wallet_id"`
	Amount            decimal.Decimal `json:"amount"`
	Country           string          `json:"country"`
	Currency          string          `json:"currency"`
	Status            LienStatus      `json:"status"`
	Reason            string          `json:"reason"`
	Description       *string         `json:"description,omitempty"`
	PlacedBy          *string         `json:"placed_by,omitempty"`
	PlacedAt          *time.Time      `json:"placed_at,omitempty"`
	ReleasedBy        *string         `json:"released_by,omitempty"`
	ReleasedAt        *time.Time      `json:"released_at,omitempty"`
	ExpiresAt         *time.Time      `json:"expires_at,omitempty"`
	ConsumerReference *string         `json:"consumer_reference,omitempty"`
	Metadata          json.RawMessage `json:"metadata,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

// CreateParams contains parameters for placing a lien.
type CreateParams struct {
	OwnerID           string          `json:"owner_id" validate:"required"`
	OwnerType         OwnerType       `json:"owner_type" validate:"required,oneof=customer business"`
	Amount            decimal.Decimal `json:"amount" validate:"required,gt=0"`
	Currency          string          `json:"currency" validate:"required,len=3"`
	Country           string          `json:"country" validate:"required"`
	Reason            string          `json:"reason" validate:"required"`
	Description       *string         `json:"description,omitempty"`
	PlacedBy          *string         `json:"placed_by,omitempty"`
	ExpiresAt         *time.Time      `json:"expires_at,omitempty"`
	ConsumerReference *string         `json:"consumer_reference,omitempty"`
	Metadata          json.RawMessage `json:"metadata,omitempty"`
}

// ReleaseParams contains parameters for releasing a lien.
type ReleaseParams struct {
	ReleasedBy    string  `json:"released_by" validate:"required"`
	ReleaseReason *string `json:"release_reason,omitempty"`
}

// ExtendParams contains parameters for extending a lien's expiration.
type ExtendParams struct {
	ExpiresAt  time.Time `json:"expires_at" validate:"required"`
	ExtendedBy string    `json:"extended_by" validate:"required"`
}

// Filter contains filters for listing liens.
type Filter struct {
	OwnerID   *string     `json:"owner_id,omitempty"`
	OwnerType *OwnerType  `json:"owner_type,omitempty"`
	WalletID  *int64      `json:"wallet_id,omitempty"`
	Status    *LienStatus `json:"status,omitempty"`
	Currency  *string     `json:"currency,omitempty"`
	FromDate  *time.Time  `json:"from_date,omitempty"`
	ToDate    *time.Time  `json:"to_date,omitempty"`
	Page      int         `json:"page"`
	PerPage   int         `json:"per_page"`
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

// LienSummary provides aggregate lien information for a wallet.
type LienSummary struct {
	WalletID       int64           `json:"wallet_id"`
	OwnerID        string          `json:"owner_id"`
	OwnerType      OwnerType       `json:"owner_type"`
	Currency       string          `json:"currency"`
	TotalLiens     decimal.Decimal `json:"total_liens"`
	ActiveCount    int             `json:"active_count"`
	HasActiveLiens bool            `json:"has_active_liens"`
}

// GlobalSummary provides cross-wallet lien summary statistics (admin).
type GlobalSummary struct {
	TotalActiveLiens      int64           `json:"total_active_liens"`
	TotalReleasedLiens    int64           `json:"total_released_liens"`
	TotalExpiredLiens     int64           `json:"total_expired_liens"`
	TotalLienAmount       decimal.Decimal `json:"total_lien_amount"`
	TotalLienAmountNGN    decimal.Decimal `json:"total_lien_amount_ngn"`
	TotalLienAmountUSD    decimal.Decimal `json:"total_lien_amount_usd"`
	TotalLienAmountEUR    decimal.Decimal `json:"total_lien_amount_eur"`
	TotalLienAmountGBP    decimal.Decimal `json:"total_lien_amount_gbp"`
	CustomerLienCount     int64           `json:"customer_lien_count"`
	BusinessLienCount     int64           `json:"business_lien_count"`
	ExpiringSoonCount     int64           `json:"expiring_soon_count"` // Expires within 24 hours
	RecentlyPlacedCount   int64           `json:"recently_placed_count"` // Placed in last 24 hours
	Timestamp             time.Time       `json:"timestamp"`
}

// GlobalFilter contains filters for global lien queries (admin).
type GlobalFilter struct {
	OwnerType *OwnerType `json:"owner_type,omitempty"`
	Status    *LienStatus `json:"status,omitempty"`
	Currency  *string    `json:"currency,omitempty"`
	FromDate  *time.Time `json:"from_date,omitempty"`
	ToDate    *time.Time `json:"to_date,omitempty"`
	Page      int        `json:"page"`
	PerPage   int        `json:"per_page"`
}

// DefaultGlobalFilter returns a global filter with default pagination values.
func DefaultGlobalFilter() GlobalFilter {
	return GlobalFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f GlobalFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f GlobalFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}
