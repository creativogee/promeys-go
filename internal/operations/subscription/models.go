package subscription

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// SubscriptionType represents the type of subscription.
type SubscriptionType string

const (
	SubscriptionTypeGeoPay    SubscriptionType = "geopay"
	SubscriptionTypeAPIAccess SubscriptionType = "api_access"
)

// SubscriptionFeature represents subscription feature tiers.
type SubscriptionFeature string

const (
	FeatureGeoBasic     SubscriptionFeature = "geo_basic"
	FeatureGeoPremium   SubscriptionFeature = "geo_premium"
	FeatureGeoExclusive SubscriptionFeature = "geo_exclusive"
)

// SubscriptionStatus represents the subscription status.
type SubscriptionStatus string

const (
	SubscriptionStatusActive    SubscriptionStatus = "active"
	SubscriptionStatusInactive  SubscriptionStatus = "inactive"
	SubscriptionStatusCancelled SubscriptionStatus = "cancelled"
	SubscriptionStatusSuspended SubscriptionStatus = "suspended"
)

// BillingCycle represents the billing cycle.
type BillingCycle string

const (
	BillingCycleMonthly BillingCycle = "monthly"
	BillingCycleYearly  BillingCycle = "yearly"
)

// InvoiceType represents the invoice type.
type InvoiceType string

const (
	InvoiceTypeSubscription InvoiceType = "subscription"
)

// InvoiceStatus represents the invoice status.
type InvoiceStatus string

const (
	InvoiceStatusPending       InvoiceStatus = "pending"
	InvoiceStatusPartiallyPaid InvoiceStatus = "partially_paid"
	InvoiceStatusPaid          InvoiceStatus = "paid"
	InvoiceStatusInCollections InvoiceStatus = "in_collections"
)

// Subscription represents a business subscription.
type Subscription struct {
	ID                string               `json:"id"`
	BusinessID        string               `json:"business_id"`
	Type              SubscriptionType     `json:"type"`
	Feature           *SubscriptionFeature `json:"feature,omitempty"`
	PolygonID         *string              `json:"polygon_id,omitempty"`
	PricingTierID     *string              `json:"pricing_tier_id,omitempty"`
	Status            SubscriptionStatus   `json:"status"`
	BaseMonthlyFee    decimal.Decimal      `json:"base_monthly_fee"`
	BillingCycle      BillingCycle         `json:"billing_cycle"`
	BillingCycleStart time.Time            `json:"billing_cycle_start"`
	ExpiresAt         time.Time            `json:"expires_at"`
	NextBillingDate   time.Time            `json:"next_billing_date"`
	LastBilledAt      *time.Time           `json:"last_billed_at,omitempty"`
	PointsBalance     decimal.Decimal      `json:"points_balance"`
	PointsConvertedAt *time.Time           `json:"points_converted_at,omitempty"`
	CreatedAt         time.Time            `json:"created_at"`
	UpdatedAt         time.Time            `json:"updated_at"`
}

// Invoice represents a billing invoice.
type Invoice struct {
	ID                   string          `json:"id"`
	BusinessID           string          `json:"business_id"`
	Type                 InvoiceType     `json:"type"`
	SubscriptionID       *string         `json:"subscription_id,omitempty"`
	Status               InvoiceStatus   `json:"status"`
	BillingPeriodStart   time.Time       `json:"billing_period_start"`
	BillingPeriodEnd     time.Time       `json:"billing_period_end"`
	AmountDue            decimal.Decimal `json:"amount_due"`
	AmountPaid           decimal.Decimal `json:"amount_paid"`
	AmountUnpaid         decimal.Decimal `json:"amount_unpaid"`
	URL                  string          `json:"url"`
	Currency             string          `json:"currency"`
	DueAt                time.Time       `json:"due_at"`
	PaidAt               *time.Time      `json:"paid_at,omitempty"`
	LastPaymentAttemptAt *time.Time      `json:"last_payment_attempt_at,omitempty"`
	LastPaymentAt        *time.Time      `json:"last_payment_at,omitempty"`
	PaymentAttempts      int             `json:"payment_attempts"`
	EscalatedAt          *time.Time      `json:"escalated_at,omitempty"`
	Metadata             json.RawMessage `json:"metadata,omitempty"`
	CreatedAt            time.Time       `json:"created_at"`
	UpdatedAt            time.Time       `json:"updated_at"`
}

// InvoiceMetadata contains additional invoice details.
type InvoiceMetadata struct {
	ZoneFee     decimal.Decimal `json:"zone_fee,omitempty"`
	TierFee     decimal.Decimal `json:"tier_fee,omitempty"`
	ZoneID      string          `json:"zone_id,omitempty"`
	PolygonArea decimal.Decimal `json:"polygon_area,omitempty"`
}

// SubscribeParams contains parameters for creating a subscription.
type SubscribeParams struct {
	BusinessID   string               `json:"business_id"` // Set from auth; omit from request
	Type         SubscriptionType     `json:"type" validate:"required"`
	Feature      *SubscriptionFeature `json:"feature,omitempty"`
	PolygonID    *string              `json:"polygon_id,omitempty"`
	BillingCycle BillingCycle         `json:"billing_cycle" validate:"required"`
}

// UpdateSubscriptionParams contains parameters for updating a subscription.
type UpdateSubscriptionParams struct {
	Status  *SubscriptionStatus  `json:"status,omitempty"`
	Feature *SubscriptionFeature `json:"feature,omitempty"`
}

// SubscriptionFilter contains filter options for listing subscriptions.
type SubscriptionFilter struct {
	BusinessID *string
	Type       *SubscriptionType
	Status     *SubscriptionStatus
	Page       int
	PerPage    int
}

// DefaultSubscriptionFilter returns a filter with default values.
func DefaultSubscriptionFilter() SubscriptionFilter {
	return SubscriptionFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the limit for pagination.
func (f SubscriptionFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the offset for pagination.
func (f SubscriptionFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// InvoiceFilter contains filter options for listing invoices.
type InvoiceFilter struct {
	BusinessID     *string
	SubscriptionID *string
	Status         *InvoiceStatus
	FromDate       *time.Time
	ToDate         *time.Time
	Page           int
	PerPage        int
}

// DefaultInvoiceFilter returns a filter with default values.
func DefaultInvoiceFilter() InvoiceFilter {
	return InvoiceFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the limit for pagination.
func (f InvoiceFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the offset for pagination.
func (f InvoiceFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// InvoiceEstimate represents a calculated invoice estimate.
type InvoiceEstimate struct {
	AmountDue          decimal.Decimal `json:"amount_due"`
	AmountPaid         decimal.Decimal `json:"amount_paid"`
	AmountUnpaid       decimal.Decimal `json:"amount_unpaid"`
	Currency           string          `json:"currency"`
	BillingPeriodStart time.Time       `json:"billing_period_start"`
	BillingPeriodEnd   time.Time       `json:"billing_period_end"`
	DueAt              time.Time       `json:"due_at"`
	ZoneFee            decimal.Decimal `json:"zone_fee"`
	TierFee            decimal.Decimal `json:"tier_fee"`
	BaseMonthlyFee     decimal.Decimal `json:"base_monthly_fee"`
}

// CreateSubscriptionParams contains internal parameters for creating a subscription.
type CreateSubscriptionParams struct {
	BusinessID        string
	Type              SubscriptionType
	Feature           *SubscriptionFeature
	PolygonID         *string
	PricingTierID     *string
	BaseMonthlyFee    decimal.Decimal
	BillingCycle      BillingCycle
	BillingCycleStart time.Time
	ExpiresAt         time.Time
	NextBillingDate   time.Time
}

// Tier fee constants.
var tierFees = map[SubscriptionFeature]decimal.Decimal{
	FeatureGeoBasic:     decimal.Zero,
	FeatureGeoPremium:   decimal.NewFromInt(10000), // ₦10,000
	FeatureGeoExclusive: decimal.NewFromInt(30000), // ₦30,000
}

// GetTierFee returns the fixed tier fee for a feature.
func GetTierFee(feature *SubscriptionFeature) decimal.Decimal {
	if feature == nil {
		return decimal.Zero
	}
	if fee, ok := tierFees[*feature]; ok {
		return fee
	}
	return decimal.Zero
}

// CreateInvoiceParams contains parameters for creating an invoice.
type CreateInvoiceParams struct {
	BusinessID         string
	Type               InvoiceType
	SubscriptionID     *string
	BillingPeriodStart time.Time
	BillingPeriodEnd   time.Time
	AmountDue          decimal.Decimal
	URL                string
	Currency           string
	DueAt              time.Time
	Metadata           json.RawMessage
}

// UpdateInvoiceParams contains parameters for updating an invoice.
type UpdateInvoiceParams struct {
	Status               *InvoiceStatus
	AmountPaid           *decimal.Decimal
	PaidAt               *time.Time
	LastPaymentAttemptAt *time.Time
	EscalatedAt          *time.Time
}
