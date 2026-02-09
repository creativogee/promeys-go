package business

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// Status represents the business account status.
type Status string

const (
	StatusActive   Status = "active"
	StatusInactive Status = "inactive"
	StatusDeleted  Status = "deleted"
)

// KYBLevel represents the business KYB verification level.
type KYBLevel int

const (
	KYBLevelTier1 KYBLevel = 1
	KYBLevelTier2 KYBLevel = 2
	KYBLevelTier3 KYBLevel = 3
)

// Category represents the business category.
type Category string

const (
	CategoryGeneral       Category = "general"
	CategoryRestaurant    Category = "restaurant"
	CategoryCafe          Category = "cafe"
	CategoryRetail        Category = "retail"
	CategoryGrocery       Category = "grocery"
	CategoryFitness       Category = "fitness"
	CategoryFinancial     Category = "financial"
	CategoryEntertainment Category = "entertainment"
	CategoryHealth        Category = "health"
	CategoryEducation     Category = "education"
	CategoryTransport     Category = "transport"
	CategoryBeauty        Category = "beauty"
	CategoryTechnology    Category = "technology"
	CategoryServices      Category = "services"
)

// TopicBusinessCreated is the Kafka topic for business.created events (used by outbox writer).
const TopicBusinessCreated = "business.created"

// BusinessCreatedPayload is the outbox/Kafka payload for business.created.
type BusinessCreatedPayload struct {
	BusinessID  string `json:"business_id"`
	PhoneNumber string `json:"phone_number"`
	Country     string `json:"country"`
	Email       string `json:"email"`
	Name        string `json:"name"`
	Address     string `json:"address"`
	Location    string `json:"location"`
	Category    string `json:"category"`
	KYBLevel    int    `json:"kyb_level"`
}

// Business represents a business entity.
type Business struct {
	ID                 string          `json:"id"`
	ExternalID         *string         `json:"external_id,omitempty"`
	HoldingID          *string         `json:"holding_id,omitempty"`
	Email              string          `json:"email"`
	Name               string          `json:"name"`
	Address            string          `json:"address"`
	Country            string          `json:"country"`
	Location           string          `json:"location"`
	RegistrationNumber *string         `json:"registration_number,omitempty"`
	RCNumber           *string         `json:"-"` // Argon2id hash, never exposed
	PhoneNumber        string          `json:"phone_number"`
	Status             Status          `json:"status"`
	KYBLevel           KYBLevel        `json:"kyb_level"`
	Category           Category        `json:"category"`
	Zone               *string         `json:"zone,omitempty"`
	Metadata           json.RawMessage `json:"metadata,omitempty"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

// CreateParams contains parameters for creating a business.
type CreateParams struct {
	ExternalID         *string         `json:"external_id,omitempty"`
	HoldingID          *string         `json:"holding_id,omitempty"`
	Email              string          `json:"email" validate:"required,email"`
	Name               string          `json:"name" validate:"required"`
	Address            string          `json:"address" validate:"required"`
	Country            string          `json:"country" validate:"required,len=2"`
	Location           string          `json:"location" validate:"required"`
	RegistrationNumber *string         `json:"registration_number,omitempty"`
	PhoneNumber        string          `json:"phone_number" validate:"required,e164"`
	Password           string          `json:"password" validate:"required,password"`
	Category           Category        `json:"category,omitempty"`
	Zone               *string         `json:"zone,omitempty"`
	Metadata           json.RawMessage `json:"metadata,omitempty"`
}

// UpdateParams contains parameters for updating a business.
type UpdateParams struct {
	Name     *string         `json:"name,omitempty"`
	Address  *string         `json:"address,omitempty"`
	Location *string         `json:"location,omitempty"`
	Category *Category       `json:"category,omitempty"`
	Zone     *string         `json:"zone,omitempty"`
	Metadata json.RawMessage `json:"metadata,omitempty"`
}

// UpdateKYBParams contains parameters for updating business KYB data.
type UpdateKYBParams struct {
	RCNumber           *string  `json:"rc_number,omitempty"`           // Will be hashed before storage
	RegistrationNumber *string  `json:"registration_number,omitempty"` // Plain text for display
	KYBLevel           KYBLevel `json:"kyb_level,omitempty" validate:"omitempty,oneof=1 2 3"`
}

// Filter contains filters for listing businesses.
type Filter struct {
	HoldingID *string   `json:"holding_id,omitempty"`
	Status    *Status   `json:"status,omitempty"`
	KYBLevel  *int      `json:"kyb_level,omitempty"`
	Country   *string   `json:"country,omitempty"`
	Category  *Category `json:"category,omitempty"`
	Search    *string   `json:"search,omitempty"` // Searches name, email, phone
	Page      int       `json:"page"`
	PerPage   int       `json:"per_page"`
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

// BusinessWalletInfo is admin wallet row for Business 360 (balances via CBS function).
type BusinessWalletInfo struct {
	ID       int64           `json:"id"`
	Currency string          `json:"currency"`
	Status   string          `json:"status"`
	Balance  decimal.Decimal `json:"balance"`
}

// BusinessKYBStatus is KYB tier + CBS tier limits for admin Business 360.
type BusinessKYBStatus struct {
	BusinessID string          `json:"business_id"`
	KYBLevel   KYBLevel        `json:"kyb_level"`
	Status     string          `json:"status"`
	UpdatedAt  time.Time       `json:"updated_at"`
	TierLimits json.RawMessage `json:"tier_limits"`
}

// BusinessTransaction is a CBS transaction row where the party is this business.
type BusinessTransaction struct {
	ID              string          `json:"id"`
	TransactionType string          `json:"transaction_type"`
	Amount          decimal.Decimal `json:"amount"`
	Currency        string          `json:"currency"`
	Status          string          `json:"status"`
	Description     *string         `json:"description,omitempty"`
	Reference       string          `json:"reference"`
	AnchorReference *string         `json:"anchor_reference,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

// BusinessTransactionCurrencyStats aggregates completed/confirmed CBS transactions per currency.
type BusinessTransactionCurrencyStats struct {
	Currency        string          `json:"currency"`
	CompletedCount  int64           `json:"completed_count"`
	CompletedVolume decimal.Decimal `json:"completed_volume"`
	OutboundVolume  decimal.Decimal `json:"outbound_volume"`
	InboundVolume   decimal.Decimal `json:"inbound_volume"`
}

// BusinessTransactionStats is lifetime settled aggregates for admin Business 360.
type BusinessTransactionStats struct {
	CompletedTransactionCount int64                              `json:"completed_transaction_count"`
	LastCompletedAt           *time.Time                         `json:"last_completed_at,omitempty"`
	ByCurrency                []BusinessTransactionCurrencyStats `json:"by_currency"`
}

// TransactionFilter for business transactions (admin list).
type TransactionFilter struct {
	TransactionType   *string    `json:"transaction_type,omitempty"`
	Status            *string    `json:"status,omitempty"`
	FromDate          *time.Time `json:"from_date,omitempty"`
	ToDate            *time.Time `json:"to_date,omitempty"`
	ExcludeSatellites bool       `json:"exclude_satellites,omitempty"`
	Page              int        `json:"page"`
	PerPage           int        `json:"per_page"`
}

// DefaultTransactionFilter returns default pagination for transaction lists.
func DefaultTransactionFilter() TransactionFilter {
	return TransactionFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns pagination offset.
func (f TransactionFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns pagination limit (max 100).
func (f TransactionFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}
