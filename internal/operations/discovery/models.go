package discovery

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// PopularitySource represents the source of a popularity event.
type PopularitySource string

const (
	PopularitySourceNearYou     PopularitySource = "near_you"
	PopularitySourceSearch      PopularitySource = "search"
	PopularitySourceTransaction PopularitySource = "transaction"
	PopularitySourceView        PopularitySource = "view"
)

type BusinessAtLocation struct {
	BusinessID       string  `json:"business_id"`
	BusinessName     string  `json:"business_name"`
	PolygonID        string  `json:"polygon_id"`
	PolygonName      string  `json:"polygon_name"`
	BusinessCategory string  `json:"business_category,omitempty"`
	ConfidenceScore  float64 `json:"confidence_score"`
}

// FeaturedBusiness represents a featured business for discovery.
type FeaturedBusiness struct {
	ID               string          `json:"id"`
	BusinessID       string          `json:"business_id"`
	BusinessName     string          `json:"business_name"`
	BusinessCategory *string         `json:"business_category,omitempty"`
	ConfidenceScore  decimal.Decimal `json:"confidence_score"`
	Thumbnail        string          `json:"thumbnail"`
	DisplayOrder     int             `json:"display_order"`
	IsActive         bool            `json:"is_active"`
	Metadata         json.RawMessage `json:"metadata,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// PopularityLog represents a popularity event for a business.
type PopularityLog struct {
	ID         string           `json:"id"`
	BusinessID string           `json:"business_id"`
	CustomerID *string          `json:"customer_id,omitempty"`
	Score      decimal.Decimal  `json:"score"`
	Source     PopularitySource `json:"source"`
	Metadata   json.RawMessage  `json:"metadata,omitempty"`
	CreatedAt  time.Time        `json:"created_at"`
}

// TopBusiness represents a top-ranked business.
type TopBusiness struct {
	ID               string          `json:"id"`
	BusinessID       string          `json:"business_id"`
	BusinessName     string          `json:"business_name"`
	BusinessCategory *string         `json:"business_category,omitempty"`
	ConfidenceScore  decimal.Decimal `json:"confidence_score"`
	PopularityScore  decimal.Decimal `json:"popularity_score"`
	Rank             int             `json:"rank"`
	CalculatedFor    time.Time       `json:"calculated_for"`
	Metadata         json.RawMessage `json:"metadata,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// CreateFeaturedParams contains parameters for creating a featured business.
type CreateFeaturedParams struct {
	BusinessID       string          `json:"business_id" validate:"required"`
	BusinessName     string          `json:"business_name" validate:"required"`
	BusinessCategory *string         `json:"business_category,omitempty"`
	ConfidenceScore  decimal.Decimal `json:"confidence_score"`
	Thumbnail        string          `json:"thumbnail" validate:"required"`
	DisplayOrder     int             `json:"display_order"`
	Metadata         json.RawMessage `json:"metadata,omitempty"`
}

// UpdateFeaturedParams contains parameters for updating a featured business.
type UpdateFeaturedParams struct {
	BusinessName     *string          `json:"business_name,omitempty"`
	BusinessCategory *string          `json:"business_category,omitempty"`
	ConfidenceScore  *decimal.Decimal `json:"confidence_score,omitempty"`
	Thumbnail        *string          `json:"thumbnail,omitempty"`
	DisplayOrder     *int             `json:"display_order,omitempty"`
	IsActive         *bool            `json:"is_active,omitempty"`
	Metadata         json.RawMessage  `json:"metadata,omitempty"`
}

// LogPopularityParams contains parameters for logging a popularity event.
type LogPopularityParams struct {
	BusinessID string           `json:"business_id" validate:"required"`
	CustomerID *string          `json:"customer_id,omitempty"`
	Score      decimal.Decimal  `json:"score"`
	Source     PopularitySource `json:"source" validate:"required"`
	Metadata   json.RawMessage  `json:"metadata,omitempty"`
}

// FeaturedFilter contains filter options for listing featured businesses.
type FeaturedFilter struct {
	IsActive *bool
	Page     int
	PerPage  int
}

// DefaultFeaturedFilter returns a filter with default values.
func DefaultFeaturedFilter() FeaturedFilter {
	return FeaturedFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the limit for pagination.
func (f FeaturedFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the offset for pagination.
func (f FeaturedFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// TopBusinessFilter contains filter options for listing top businesses.
type TopBusinessFilter struct {
	Date  *time.Time
	Limit int
}

// DefaultTopBusinessFilter returns a filter with default values.
func DefaultTopBusinessFilter() TopBusinessFilter {
	return TopBusinessFilter{
		Limit: 10,
	}
}

// GetLimit returns the limit with bounds checking.
func (f TopBusinessFilter) GetLimit() int {
	if f.Limit <= 0 {
		return 10
	}
	if f.Limit > 100 {
		return 100
	}
	return f.Limit
}

// GetDate returns the date, defaulting to today.
func (f TopBusinessFilter) GetDate() time.Time {
	if f.Date != nil {
		return *f.Date
	}
	return time.Now().Truncate(24 * time.Hour)
}

// BusinessPopularityScore represents a business with its calculated popularity score.
type BusinessPopularityScore struct {
	BusinessID       string          `json:"business_id"`
	BusinessName     string          `json:"business_name"`
	BusinessCategory *string         `json:"business_category,omitempty"`
	TotalScore       decimal.Decimal `json:"total_score"`
}
