package exchange

import (
	"time"

	"github.com/shopspring/decimal"
)

// Rate represents an exchange rate record.
type Rate struct {
	ID             int64           `json:"id"`
	Country        string          `json:"country"`
	BaseCurrency   string          `json:"base_currency"`
	TargetCurrency string          `json:"target_currency"`
	Rate           decimal.Decimal `json:"rate"`
	RateDate       time.Time       `json:"rate_date"`
	EffectiveAt    *time.Time      `json:"effective_at,omitempty"`
	Source         *string         `json:"source,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// CreateParams contains parameters for creating an exchange rate.
type CreateParams struct {
	Country        string          `json:"country" validate:"required,len=2"`
	BaseCurrency   string          `json:"base_currency" validate:"required,len=3"`
	TargetCurrency string          `json:"target_currency" validate:"required,len=3"`
	Rate           decimal.Decimal `json:"rate" validate:"required,gt=0"`
	RateDate       time.Time       `json:"rate_date" validate:"required"`
	EffectiveAt    *time.Time      `json:"effective_at,omitempty"`
	Source         *string         `json:"source,omitempty"`
}

// UpdateParams contains parameters for updating an exchange rate.
type UpdateParams struct {
	Rate        *decimal.Decimal `json:"rate,omitempty" validate:"omitempty,gt=0"`
	RateDate    *time.Time       `json:"rate_date,omitempty"`
	EffectiveAt *time.Time       `json:"effective_at,omitempty"`
	Source      *string          `json:"source,omitempty"`
}

// Filter contains filters for listing exchange rates.
type Filter struct {
	Country        *string    `json:"country,omitempty"`
	BaseCurrency   *string    `json:"base_currency,omitempty"`
	TargetCurrency *string    `json:"target_currency,omitempty"`
	FromDate       *time.Time `json:"from_date,omitempty"`
	ToDate         *time.Time `json:"to_date,omitempty"`
	Page           int        `json:"page"`
	PerPage        int        `json:"per_page"`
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
