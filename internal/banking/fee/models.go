package fee

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// FeeType represents the fee type (match fee_config.fee_type values).
type FeeType string

const (
	FeeTypeFunding                  FeeType = "funding"
	FeeTypeWithdrawal               FeeType = "withdrawal"
	FeeTypeGeoZone                  FeeType = "geo_zone"
	FeeTypeCustomerOutboundTransfer FeeType = "customer_outbound_transfer"
	FeeTypeBusinessOutboundTransfer FeeType = "business_outbound_transfer"
	FeeTypeBusinessInboundTransfer  FeeType = "business_inbound_transfer"
	FeeTypeCustomerInboundTransfer  FeeType = "customer_inbound_transfer"
	FeeTypeStampDuty FeeType = "stamp_duty"
)

// CalculationMethod is how the fee is calculated.
type CalculationMethod string

const (
	CalculationMethodStatic     CalculationMethod = "static"
	CalculationMethodPercentage CalculationMethod = "percentage"
	CalculationMethodTiered     CalculationMethod = "tiered"
	CalculationMethodFormula    CalculationMethod = "formula"
)

// activeFeeConfig is the row returned by get_active_fee_config().
type activeFeeConfig struct {
	ID                string
	FeeType           string
	FeeName           string
	CalculationMethod CalculationMethod
	StaticAmount      *decimal.Decimal
	PercentageRate    *decimal.Decimal
	MinimumFee        *decimal.Decimal
	MaximumFee        *decimal.Decimal
	FormulaExpression *string
	TierConfig        *json.RawMessage
}

// TierConfiguration holds tier-based fee configuration.
type TierConfiguration struct {
	Tiers []Tier `json:"tiers"`
}

// Tier represents a single fee tier bracket. MaxAmount nil means no upper bound.
type Tier struct {
	MinAmount      decimal.Decimal  `json:"min_amount"`
	MaxAmount      *decimal.Decimal `json:"max_amount"`
	FeeType        string           `json:"fee_type"`
	FeeAmount      decimal.Decimal  `json:"fee_amount"`
	PercentageRate decimal.Decimal  `json:"percentage_rate"`
}

// TransferFees holds computed fees for a wallet transfer.
type TransferFees struct {
	SenderCustomerFeeAmount    decimal.Decimal
	SenderBusinessFeeAmount    decimal.Decimal
	RecipientCustomerFeeAmount decimal.Decimal
	RecipientBusinessFeeAmount decimal.Decimal
}

// Config is a fee configuration (API and CRUD).
type Config struct {
	ID                string            `json:"id"`
	FeeType           FeeType           `json:"fee_type"`
	FeeName           string            `json:"fee_name"`
	Country           string            `json:"country"`
	Currency          string            `json:"currency"`
	CalculationMethod CalculationMethod `json:"calculation_method"`
	StaticAmount      *decimal.Decimal  `json:"static_amount,omitempty"`
	PercentageRate    *decimal.Decimal  `json:"percentage_rate,omitempty"`
	MinimumFee        *decimal.Decimal  `json:"minimum_fee,omitempty"`
	MaximumFee        *decimal.Decimal  `json:"maximum_fee,omitempty"`
	FormulaExpression *string           `json:"formula_expression,omitempty"`
	TierConfig        *json.RawMessage  `json:"tier_config,omitempty"`
	IsActive          bool              `json:"is_active"`
	Description       *string           `json:"description,omitempty"`
	Version           int               `json:"version"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

// ConfigHistory is a historical fee config record.
type ConfigHistory struct {
	ID                int64             `json:"id"`
	FeeConfigID       string            `json:"fee_config_id"`
	FeeType           FeeType           `json:"fee_type"`
	FeeName           string            `json:"fee_name"`
	Country           string            `json:"country"`
	Currency          string            `json:"currency"`
	CalculationMethod CalculationMethod `json:"calculation_method"`
	StaticAmount      *decimal.Decimal  `json:"static_amount,omitempty"`
	PercentageRate    *decimal.Decimal  `json:"percentage_rate,omitempty"`
	MinimumFee        *decimal.Decimal  `json:"minimum_fee,omitempty"`
	MaximumFee        *decimal.Decimal  `json:"maximum_fee,omitempty"`
	FormulaExpression *string           `json:"formula_expression,omitempty"`
	TierConfig        *json.RawMessage  `json:"tier_config,omitempty"`
	IsActive          bool              `json:"is_active"`
	Description       *string           `json:"description,omitempty"`
	Version           int               `json:"version"`
	Metadata          *json.RawMessage  `json:"metadata,omitempty"`
	CreatedAt         time.Time         `json:"created_at"`
}

// CreateParams contains parameters for creating a fee config.
type CreateParams struct {
	FeeType           FeeType           `json:"fee_type" validate:"required"`
	FeeName           string            `json:"fee_name" validate:"required"`
	Country           string            `json:"country" validate:"required"`
	Currency          string            `json:"currency" validate:"required,len=3"`
	CalculationMethod CalculationMethod `json:"calculation_method" validate:"required,oneof=static percentage tiered formula"`
	StaticAmount      *decimal.Decimal  `json:"static_amount,omitempty"`
	PercentageRate    *decimal.Decimal  `json:"percentage_rate,omitempty"`
	MinimumFee        *decimal.Decimal  `json:"minimum_fee,omitempty"`
	MaximumFee        *decimal.Decimal  `json:"maximum_fee,omitempty"`
	FormulaExpression *string           `json:"formula_expression,omitempty"`
	TierConfig        *json.RawMessage  `json:"tier_config,omitempty"`
	Description       *string           `json:"description,omitempty"`
}

// UpdateParams contains parameters for updating a fee config.
type UpdateParams struct {
	FeeName           *string            `json:"fee_name,omitempty"`
	CalculationMethod *CalculationMethod `json:"calculation_method,omitempty" validate:"omitempty,oneof=static percentage tiered formula"`
	StaticAmount      *decimal.Decimal   `json:"static_amount,omitempty"`
	PercentageRate    *decimal.Decimal   `json:"percentage_rate,omitempty"`
	MinimumFee        *decimal.Decimal   `json:"minimum_fee,omitempty"`
	MaximumFee        *decimal.Decimal   `json:"maximum_fee,omitempty"`
	FormulaExpression *string            `json:"formula_expression,omitempty"`
	TierConfig        *json.RawMessage   `json:"tier_config,omitempty"`
	IsActive          *bool              `json:"is_active,omitempty"`
	Description       *string            `json:"description,omitempty"`
}

// Filter contains filters for listing fee configs.
type Filter struct {
	FeeType  *FeeType `json:"fee_type,omitempty"`
	Country  *string  `json:"country,omitempty"`
	Currency *string  `json:"currency,omitempty"`
	IsActive *bool    `json:"is_active,omitempty"`
	Page     int      `json:"page"`
	PerPage  int      `json:"per_page"`
}

// DefaultFilter returns a filter with default pagination.
func DefaultFilter() Filter { return Filter{Page: 1, PerPage: 20} }

// Offset returns the pagination offset.
func (f Filter) Offset() int { return (f.Page - 1) * f.PerPage }

// Limit returns the pagination limit (capped 1–100).
func (f Filter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// CalculateFeeInput is input for fee calculation.
type CalculateFeeInput struct {
	FeeType  FeeType         `json:"fee_type" validate:"required"`
	Amount   decimal.Decimal `json:"amount" validate:"required"`
	Country  string          `json:"country" validate:"required"`
	Currency string          `json:"currency" validate:"required,len=3"`
}

// CalculateFeeResult is the result of a fee calculation.
type CalculateFeeResult struct {
	FeeAmount decimal.Decimal   `json:"fee_amount"`
	FeeType   FeeType           `json:"fee_type"`
	FeeName   string            `json:"fee_name"`
	Method    CalculationMethod `json:"calculation_method"`
}
