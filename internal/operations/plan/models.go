package plan

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// PlanType represents the type of plan.
type PlanType string

const (
	PlanTypeGeoPay    PlanType = "geopay"
	PlanTypeAPIAccess PlanType = "api_access"
)

// PlanCode represents predefined plan codes.
type PlanCode string

const (
	PlanCodeGeoBasic     PlanCode = "geo_basic"
	PlanCodeGeoPremium   PlanCode = "geo_premium"
	PlanCodeGeoExclusive PlanCode = "geo_exclusive"
)

// Plan represents a subscription plan.
type Plan struct {
	ID           string          `json:"id"`
	Type         PlanType        `json:"type"`
	Code         PlanCode        `json:"code"`
	Name         string          `json:"name"`
	Description  *string         `json:"description,omitempty"`
	MonthlyPrice decimal.Decimal `json:"monthly_price"`
	YearlyPrice  decimal.Decimal `json:"yearly_price"`
	Currency     string          `json:"currency"`
	Features     json.RawMessage `json:"features,omitempty"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
	CTAText      *string         `json:"cta_text,omitempty"`
	CTALink      *string         `json:"cta_link,omitempty"`
	DisplayOrder int             `json:"display_order"`
	IsActive     bool            `json:"is_active"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// SupportLevel represents the type of support included in a plan.
type SupportLevel string

const (
	SupportEmail            SupportLevel = "email"
	SupportPriorityChat     SupportLevel = "priority_chat"
	SupportDedicatedManager SupportLevel = "dedicated_manager"
)

// NumberOrUnlimited represents a value that can be a number or "unlimited".
type NumberOrUnlimited struct {
	Value     int64
	Unlimited bool
}

// MarshalJSON implements json.Marshaler.
func (n NumberOrUnlimited) MarshalJSON() ([]byte, error) {
	if n.Unlimited {
		return json.Marshal("unlimited")
	}
	return json.Marshal(n.Value)
}

// UnmarshalJSON implements json.Unmarshaler.
func (n *NumberOrUnlimited) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		if s == "unlimited" {
			n.Unlimited = true
			return nil
		}
		return fmt.Errorf("unexpected string value: %q", s)
	}

	var v float64
	if err := json.Unmarshal(data, &v); err != nil {
		return fmt.Errorf("expected number or \"unlimited\", got %s", string(data))
	}
	n.Value = int64(v)
	n.Unlimited = false
	return nil
}

// PlanMetadata represents the typed metadata for a subscription plan.
type PlanMetadata struct {
	DailyWithdrawalLimit       NumberOrUnlimited `json:"daily_withdrawal_limit"`
	DailyWithdrawalLimitMaxKYB *int64            `json:"daily_withdrawal_limit_max_kyb,omitempty"`
	CycleEditLimit             NumberOrUnlimited `json:"cycle_edit_limit"`
	Support                    SupportLevel      `json:"support"`
	SLA                        *string           `json:"sla,omitempty"`
	RequiresApplication        *bool             `json:"requires_application,omitempty"`
	MinimumCommitmentMonths    *int              `json:"minimum_commitment_months,omitempty"`
}

// ParseMetadata parses the plan's raw metadata into a typed PlanMetadata struct.
func (p *Plan) ParseMetadata() (*PlanMetadata, error) {
	if p.Metadata == nil {
		return nil, nil
	}
	var meta PlanMetadata
	if err := json.Unmarshal(p.Metadata, &meta); err != nil {
		return nil, fmt.Errorf("parse plan metadata: %w", err)
	}
	return &meta, nil
}

// PlanFeatures represents the features included in a plan.
type PlanFeatures struct {
	DailyTransactionLimit   decimal.Decimal `json:"daily_transaction_limit,omitempty"`
	MonthlyTransactionLimit decimal.Decimal `json:"monthly_transaction_limit,omitempty"`
	SupportLevel            string          `json:"support_level,omitempty"`
	SLAResponseHours        int             `json:"sla_response_hours,omitempty"`
	CustomBranding          bool            `json:"custom_branding,omitempty"`
	APIAccess               bool            `json:"api_access,omitempty"`
	WebhookSupport          bool            `json:"webhook_support,omitempty"`
	PrioritySupport         bool            `json:"priority_support,omitempty"`
}

// CreatePlanParams contains parameters for creating a plan.
type CreatePlanParams struct {
	Type         PlanType        `json:"type" validate:"required"`
	Code         PlanCode        `json:"code" validate:"required"`
	Name         string          `json:"name" validate:"required"`
	Description  *string         `json:"description,omitempty"`
	MonthlyPrice decimal.Decimal `json:"monthly_price" validate:"required,gte=0"`
	YearlyPrice  decimal.Decimal `json:"yearly_price" validate:"required,gte=0"`
	Currency     string          `json:"currency" validate:"required,len=3"`
	Features     json.RawMessage `json:"features,omitempty"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
	CTAText      *string         `json:"cta_text,omitempty"`
	CTALink      *string         `json:"cta_link,omitempty"`
	DisplayOrder int             `json:"display_order"`
}

// UpdatePlanParams contains parameters for updating a plan.
type UpdatePlanParams struct {
	Name         *string          `json:"name,omitempty"`
	Description  *string          `json:"description,omitempty"`
	MonthlyPrice *decimal.Decimal `json:"monthly_price,omitempty"`
	YearlyPrice  *decimal.Decimal `json:"yearly_price,omitempty"`
	Features     json.RawMessage  `json:"features,omitempty"`
	Metadata     json.RawMessage  `json:"metadata,omitempty"`
	CTAText      *string          `json:"cta_text,omitempty"`
	CTALink      *string          `json:"cta_link,omitempty"`
	DisplayOrder *int             `json:"display_order,omitempty"`
	IsActive     *bool            `json:"is_active,omitempty"`
}

// Filter contains filter options for listing plans.
type Filter struct {
	Type     *PlanType
	Code     *PlanCode
	IsActive *bool
	Page     int
	PerPage  int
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
