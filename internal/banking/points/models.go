package points

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// Constants
const (
	// PointConversionRate is the rate at which points convert to currency.
	// 1 point = 1 NGN
	PointConversionRate = 1

	// PointAwardPerTransaction is the default points awarded per transaction.
	PointAwardPerTransaction = 1
)

// TransactionType represents the type of points transaction.
type TransactionType string

const (
	TransactionTypeEarn   TransactionType = "earn"
	TransactionTypeRedeem TransactionType = "redeem"
	TransactionTypeExpire TransactionType = "expire"
	TransactionTypeAdjust TransactionType = "adjust"
)

// OwnerType represents the type of points owner.
type OwnerType string

const (
	OwnerTypeCustomer OwnerType = "customer"
	OwnerTypeBusiness OwnerType = "business"
)

// PointsBalance represents a points balance for a customer or business.
type PointsBalance struct {
	ID                int64           `json:"id"`
	OwnerID           string          `json:"owner_id"`
	OwnerType         OwnerType       `json:"owner_type"`
	TotalEarned       decimal.Decimal `json:"total_earned"`
	TotalRedeemed     decimal.Decimal `json:"total_redeemed"`
	TotalExpired      decimal.Decimal `json:"total_expired"`
	CurrentBalance    decimal.Decimal `json:"current_balance"`
	LifetimeValue     decimal.Decimal `json:"lifetime_value"`
	Tier              *string         `json:"tier,omitempty"`
	TierExpiresAt     *time.Time      `json:"tier_expires_at,omitempty"`
	LastActivityAt    *time.Time      `json:"last_activity_at,omitempty"`
	PointsConvertedAt *time.Time      `json:"points_converted_at,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

// PointsTransaction represents a points transaction.
type PointsTransaction struct {
	ID            int64           `json:"id"`
	TransactionID string          `json:"transaction_id"`
	OwnerID       string          `json:"owner_id"`
	OwnerType     OwnerType       `json:"owner_type"`
	Type          TransactionType `json:"type"`
	Points        decimal.Decimal `json:"points"`
	BalanceBefore decimal.Decimal `json:"balance_before"`
	BalanceAfter  decimal.Decimal `json:"balance_after"`
	Reference     *string         `json:"reference,omitempty"`
	RuleID        *int64          `json:"rule_id,omitempty"`
	Description   string          `json:"description"`
	ExpiresAt     *time.Time      `json:"expires_at,omitempty"`
	Metadata      json.RawMessage `json:"metadata,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
}

// EarnRule represents a points earning rule.
type EarnRule struct {
	ID              int64            `json:"id"`
	Name            string           `json:"name"`
	Description     *string          `json:"description,omitempty"`
	TransactionType string           `json:"transaction_type"`
	PointsAmount    decimal.Decimal  `json:"points_amount"`
	Multiplier      decimal.Decimal  `json:"multiplier"`
	MinAmount       *decimal.Decimal `json:"min_amount,omitempty"`
	MaxAmount       *decimal.Decimal `json:"max_amount,omitempty"`
	IsActive        bool             `json:"is_active"`
	StartsAt        *time.Time       `json:"starts_at,omitempty"`
	EndsAt          *time.Time       `json:"ends_at,omitempty"`
	Metadata        json.RawMessage  `json:"metadata,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

// EarnParams contains parameters for earning points.
type EarnParams struct {
	OwnerID     string          `json:"owner_id" validate:"required"`
	OwnerType   OwnerType       `json:"owner_type" validate:"required,oneof=customer business"`
	Points      decimal.Decimal `json:"points" validate:"required,gt=0"`
	Reference   *string         `json:"reference,omitempty"`
	RuleID      *int64          `json:"rule_id,omitempty"`
	Description string          `json:"description"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
}

// RedeemParams contains parameters for redeeming points.
type RedeemParams struct {
	OwnerID   string          `json:"owner_id" validate:"required"`
	OwnerType OwnerType       `json:"owner_type" validate:"required,oneof=customer business"`
	Points    decimal.Decimal `json:"points" validate:"required,gt=0"`
	Narration *string         `json:"narration,omitempty"`
	Metadata  json.RawMessage `json:"metadata,omitempty"`
}

// AdjustParams contains parameters for adjusting points (admin only).
type AdjustParams struct {
	OwnerID     string          `json:"owner_id" validate:"required"`
	OwnerType   OwnerType       `json:"owner_type" validate:"required,oneof=customer business"`
	Points      decimal.Decimal `json:"points" validate:"required"`
	Description string          `json:"description" validate:"required"`
	AdjustedBy  string          `json:"adjusted_by" validate:"required"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
}

// CreateRuleParams contains parameters for creating an earn rule.
type CreateRuleParams struct {
	Name            string           `json:"name" validate:"required"`
	Description     *string          `json:"description,omitempty"`
	TransactionType string           `json:"transaction_type" validate:"required"`
	PointsAmount    decimal.Decimal  `json:"points_amount"`
	Multiplier      decimal.Decimal  `json:"multiplier"`
	MinAmount       *decimal.Decimal `json:"min_amount,omitempty"`
	MaxAmount       *decimal.Decimal `json:"max_amount,omitempty"`
	StartsAt        *time.Time       `json:"starts_at,omitempty"`
	EndsAt          *time.Time       `json:"ends_at,omitempty"`
	Metadata        json.RawMessage  `json:"metadata,omitempty"`
}

// UpdateRuleParams contains parameters for updating an earn rule.
type UpdateRuleParams struct {
	Name         *string          `json:"name,omitempty"`
	Description  *string          `json:"description,omitempty"`
	PointsAmount *decimal.Decimal `json:"points_amount,omitempty"`
	Multiplier   *decimal.Decimal `json:"multiplier,omitempty"`
	MinAmount    *decimal.Decimal `json:"min_amount,omitempty"`
	MaxAmount    *decimal.Decimal `json:"max_amount,omitempty"`
	IsActive     *bool            `json:"is_active,omitempty"`
	StartsAt     *time.Time       `json:"starts_at,omitempty"`
	EndsAt       *time.Time       `json:"ends_at,omitempty"`
	Metadata     json.RawMessage  `json:"metadata,omitempty"`
}

// TransactionFilter contains filters for listing points transactions.
type TransactionFilter struct {
	OwnerID   *string          `json:"owner_id,omitempty"`
	OwnerType *OwnerType       `json:"owner_type,omitempty"`
	Type      *TransactionType `json:"type,omitempty"`
	FromDate  *time.Time       `json:"from_date,omitempty"`
	ToDate    *time.Time       `json:"to_date,omitempty"`
	Page      int              `json:"page"`
	PerPage   int              `json:"per_page"`
}

// DefaultTransactionFilter returns a filter with default pagination values.
func DefaultTransactionFilter() TransactionFilter {
	return TransactionFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f TransactionFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f TransactionFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// RuleFilter contains filters for listing earn rules.
type RuleFilter struct {
	TransactionType *string `json:"transaction_type,omitempty"`
	IsActive        *bool   `json:"is_active,omitempty"`
	Page            int     `json:"page"`
	PerPage         int     `json:"per_page"`
}

// DefaultRuleFilter returns a filter with default pagination values.
func DefaultRuleFilter() RuleFilter {
	return RuleFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f RuleFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f RuleFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}
