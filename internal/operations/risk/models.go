package risk

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// RiskLevel represents the risk level of a customer or transaction.
type RiskLevel string

const (
	RiskLevelLow       RiskLevel = "low"
	RiskLevelMedium    RiskLevel = "medium"
	RiskLevelHigh      RiskLevel = "high"
	RiskLevelCritical  RiskLevel = "critical"
)

// LimitType represents the type of risk limit.
type LimitType string

const (
	LimitTypeTransactionDaily   LimitType = "transaction_daily"
	LimitTypeTransactionMonthly LimitType = "transaction_monthly"
	LimitTypeAmountSingle       LimitType = "amount_single"
	LimitTypeAmountDaily        LimitType = "amount_daily"
	LimitTypeAmountMonthly      LimitType = "amount_monthly"
	LimitTypeVelocityHourly     LimitType = "velocity_hourly"
	LimitTypeVelocityDaily      LimitType = "velocity_daily"
)

// RiskLimit represents a risk limit configuration.
type RiskLimit struct {
	ID           string          `json:"id"`
	LimitType    LimitType       `json:"limit_type"`
	EntityType   string          `json:"entity_type"`   // customer, business, global
	EntityID     *string         `json:"entity_id,omitempty"`
	Currency     string          `json:"currency"`
	MaxAmount    *decimal.Decimal `json:"max_amount,omitempty"`
	MaxCount     *int            `json:"max_count,omitempty"`
	TimeWindow   string          `json:"time_window"`   // daily, monthly, hourly
	IsActive     bool            `json:"is_active"`
	Description  *string         `json:"description,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// CreateLimitParams contains parameters for creating a risk limit.
type CreateLimitParams struct {
	LimitType   LimitType        `json:"limit_type" validate:"required"`
	EntityType  string           `json:"entity_type" validate:"required"`
	EntityID    *string          `json:"entity_id,omitempty"`
	Currency    string           `json:"currency" validate:"required,len=3"`
	MaxAmount   *decimal.Decimal `json:"max_amount,omitempty"`
	MaxCount    *int             `json:"max_count,omitempty"`
	TimeWindow  string           `json:"time_window" validate:"required"`
	Description *string          `json:"description,omitempty"`
}

// UpdateLimitParams contains parameters for updating a risk limit.
type UpdateLimitParams struct {
	MaxAmount   *decimal.Decimal `json:"max_amount,omitempty"`
	MaxCount    *int             `json:"max_count,omitempty"`
	IsActive    *bool            `json:"is_active,omitempty"`
	Description *string          `json:"description,omitempty"`
}

// LimitFilter contains filters for listing risk limits.
type LimitFilter struct {
	LimitType  *LimitType `json:"limit_type,omitempty"`
	EntityType *string    `json:"entity_type,omitempty"`
	EntityID   *string    `json:"entity_id,omitempty"`
	Currency   *string    `json:"currency,omitempty"`
	IsActive   *bool      `json:"is_active,omitempty"`
	Page       int        `json:"page"`
	PerPage    int        `json:"per_page"`
}

// DefaultLimitFilter returns a filter with default pagination values.
func DefaultLimitFilter() LimitFilter {
	return LimitFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f LimitFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f LimitFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// CustomerRiskAssessment represents a customer's risk assessment.
type CustomerRiskAssessment struct {
	ID                string          `json:"id"`
	CustomerID        string          `json:"customer_id"`
	CustomerName      string          `json:"customer_name"`
	OverallRiskLevel  RiskLevel       `json:"overall_risk_level"`
	RiskScore         float64         `json:"risk_score"`
	Factors           []RiskFactor    `json:"factors"`
	LastAssessedAt    time.Time       `json:"last_assessed_at"`
	NextAssessmentAt  *time.Time      `json:"next_assessment_at,omitempty"`
	AssessedBy        *string         `json:"assessed_by,omitempty"`
	Notes             *string         `json:"notes,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

// RiskFactor represents a single risk factor.
type RiskFactor struct {
	Factor      string      `json:"factor"`
	Category    string      `json:"category"`     // behavioral, geographic, transactional, profile
	Severity    RiskLevel   `json:"severity"`
	Score       float64     `json:"score"`
	Description string      `json:"description"`
	Evidence    json.RawMessage `json:"evidence,omitempty"`
}

// CheckLimitResult represents the result of a risk limit check.
type CheckLimitResult struct {
	LimitID       string          `json:"limit_id"`
	LimitType     LimitType       `json:"limit_type"`
	IsAllowed     bool            `json:"is_allowed"`
	CurrentUsage  decimal.Decimal `json:"current_usage"`
	LimitValue    decimal.Decimal `json:"limit_value"`
	Remaining     decimal.Decimal `json:"remaining"`
	Message       string          `json:"message"`
}
