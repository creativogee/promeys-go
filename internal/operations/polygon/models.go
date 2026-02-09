package polygon

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// GeoJSONResponse stores geometry for API responses. It marshals as a raw JSON object
// instead of a string, so clients receive {"type":"Polygon","coordinates":[...]}.
type GeoJSONResponse string

// Scan implements sql.Scanner for reading from the database.
func (g *GeoJSONResponse) Scan(value interface{}) error {
	if value == nil {
		*g = ""
		return nil
	}
	switch v := value.(type) {
	case string:
		*g = GeoJSONResponse(v)
		return nil
	case []byte:
		*g = GeoJSONResponse(v)
		return nil
	default:
		return fmt.Errorf("cannot scan %T into GeoJSONResponse", value)
	}
}

// MarshalJSON implements json.Marshaler to output as raw JSON object.
func (g GeoJSONResponse) MarshalJSON() ([]byte, error) {
	if g == "" {
		return []byte("null"), nil
	}
	return []byte(g), nil
}

// GeoJSONString accepts geometry as a JSON object.
type GeoJSONString string

// UnmarshalJSON implements json.Unmarshaler to accept JSON object.
func (g *GeoJSONString) UnmarshalJSON(data []byte) error {
	*g = GeoJSONString(data)
	return nil
}

// String returns the geometry as a string for use with ST_GeomFromGeoJSON.
func (g GeoJSONString) String() string {
	return string(g)
}

// ApprovalStatus represents the status of a polygon approval request.
type ApprovalStatus string

const (
	ApprovalStatusPending  ApprovalStatus = "pending"
	ApprovalStatusApproved ApprovalStatus = "approved"
	ApprovalStatusRejected ApprovalStatus = "rejected"
)

// VerificationStatus represents the status of a polygon verification.
type VerificationStatus string

const (
	VerificationStatusPending   VerificationStatus = "pending"
	VerificationStatusCompleted VerificationStatus = "completed"
	VerificationStatusFailed    VerificationStatus = "failed"
)

// VerificationRequestStatus represents the status of a verification request.
type VerificationRequestStatus string

const (
	VerificationRequestStatusPending   VerificationRequestStatus = "pending"
	VerificationRequestStatusScheduled VerificationRequestStatus = "scheduled"
	VerificationRequestStatusCompleted VerificationRequestStatus = "completed"
	VerificationRequestStatusCancelled VerificationRequestStatus = "cancelled"
)

// Polygon represents a geographic zone for a business.
type Polygon struct {
	ID                  string          `json:"id"`
	BusinessID          string          `json:"business_id"`
	Geometry            GeoJSONResponse `json:"geometry"` // GeoJSON object in response
	Name                string          `json:"name"`
	Country             string          `json:"country"`
	AreaSquareMeters    float64         `json:"area_square_meters"`
	MaxAreaSquareMeters *float64        `json:"max_area_square_meters,omitempty"`
	ParentID            *string         `json:"parent_id,omitempty"`
	LastApprovedEditAt  *time.Time      `json:"last_approved_edit_at,omitempty"`
	AllowOverlaps       bool            `json:"allow_overlaps"`
	PhysicallyVerified  bool            `json:"physically_verified"`
	VerifiedAt          *time.Time      `json:"verified_at,omitempty"`
	VerifiedBy          *string         `json:"verified_by,omitempty"`
	VerificationNotes   *string         `json:"verification_notes,omitempty"`
	IsActive            bool            `json:"is_active"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

// History represents a polygon area change record.
type History struct {
	ID               string    `json:"id"`
	PolygonID        string    `json:"polygon_id"`
	AreaSquareMeters float64   `json:"area_square_meters"`
	CreatedAt        time.Time `json:"created_at"`
}

// Approval represents a polygon geometry change approval request.
type Approval struct {
	ID                string          `json:"id"`
	PolygonID         string          `json:"polygon_id"`
	BusinessID        string          `json:"business_id"`
	RequestedGeometry GeoJSONResponse `json:"requested_geometry"` // GeoJSON object in response
	Country           *string         `json:"country,omitempty"`
	Status            ApprovalStatus  `json:"status"`
	SLADeadline       time.Time       `json:"sla_deadline"`
	ApprovedAt        *time.Time      `json:"approved_at,omitempty"`
	ApprovedBy        *string         `json:"approved_by,omitempty"`
	RejectionReason   *string         `json:"rejection_reason,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

// PricingConfig represents pricing configuration for a geographic tier.
type PricingConfig struct {
	ID                      string           `json:"id"`
	TierName                string           `json:"tier_name"`
	Country                 string           `json:"country"`
	PricePerSquareMeter     decimal.Decimal  `json:"price_per_square_meter"`
	MinimumAreaSquareMeters decimal.Decimal  `json:"minimum_area_square_meters"`
	MaximumAreaSquareMeters *decimal.Decimal `json:"maximum_area_square_meters,omitempty"`
	MinimumMonthlyFee       *decimal.Decimal `json:"minimum_monthly_fee,omitempty"`
	MaximumMonthlyFee       *decimal.Decimal `json:"maximum_monthly_fee,omitempty"`
	EffectiveFrom           time.Time        `json:"effective_from"`
	EffectiveTo             *time.Time       `json:"effective_to,omitempty"`
	IsActive                bool             `json:"is_active"`
	CreatedAt               time.Time        `json:"created_at"`
	UpdatedAt               time.Time        `json:"updated_at"`
}

// Verification represents a physical verification record.
type Verification struct {
	ID                     string             `json:"id"`
	PolygonID              string             `json:"polygon_id"`
	VerifiedBy             string             `json:"verified_by"`
	VerificationNotes      *string            `json:"verification_notes,omitempty"`
	GPSCoordinates         json.RawMessage    `json:"gps_coordinates,omitempty"`
	Photos                 json.RawMessage    `json:"photos,omitempty"`
	PropertyMatchesPolygon bool               `json:"property_matches_polygon"`
	DiscrepancyMeters      *float64           `json:"discrepancy_meters,omitempty"`
	VerificationStatus     VerificationStatus `json:"verification_status"`
	CreatedAt              time.Time          `json:"created_at"`
	UpdatedAt              time.Time          `json:"updated_at"`
}

// VerificationRequest represents a request for physical verification.
type VerificationRequest struct {
	ID                      string                    `json:"id"`
	PolygonID               string                    `json:"polygon_id"`
	BusinessID              string                    `json:"business_id"`
	Status                  VerificationRequestStatus `json:"status"`
	PreferredDate           *time.Time                `json:"preferred_date,omitempty"`
	ContactPhone            string                    `json:"contact_phone"`
	AdditionalNotes         *string                   `json:"additional_notes,omitempty"`
	AssignedAgentID         *string                   `json:"assigned_agent_id,omitempty"`
	ScheduledAt             *time.Time                `json:"scheduled_at,omitempty"`
	EstimatedProcessingTime *string                   `json:"estimated_processing_time,omitempty"`
	CreatedAt               time.Time                 `json:"created_at"`
	UpdatedAt               time.Time                 `json:"updated_at"`
}

// CreateParams contains parameters for creating a polygon.
type CreateParams struct {
	BusinessID string        `json:"-"`
	Geometry   GeoJSONString `json:"geometry" validate:"required"` // GeoJSON polygon (object or string)
	Name       string        `json:"name" validate:"required"`
	Country    string        `json:"country" validate:"required"`
	ParentID   *string       `json:"parent_id,omitempty"`
}

// UpdateParams contains parameters for updating a polygon.
type UpdateParams struct {
	Geometry GeoJSONString `json:"geometry" validate:"required"` // New GeoJSON polygon (object or string)
	Name     *string       `json:"name,omitempty"`
}

// CreateApprovalParams contains parameters for creating an approval request.
type CreateApprovalParams struct {
	PolygonID         string        `json:"polygon_id" validate:"required"`
	BusinessID        string        `json:"-"`
	RequestedGeometry GeoJSONString `json:"requested_geometry" validate:"required"`
	Country           *string       `json:"country,omitempty"`
}

// ProcessApprovalParams contains parameters for processing an approval.
type ProcessApprovalParams struct {
	ApprovalID      string  `json:"approval_id" validate:"required"`
	Approved        bool    `json:"approved"`
	RejectionReason *string `json:"rejection_reason,omitempty"`
	ApprovedBy      string  `json:"-"`
}

// RequestVerificationParams contains parameters for requesting verification.
type RequestVerificationParams struct {
	PolygonID       string     `json:"polygon_id" validate:"required"`
	BusinessID      string     `json:"-"`
	PreferredDate   *time.Time `json:"preferred_date,omitempty"`
	ContactPhone    string     `json:"contact_phone" validate:"required"`
	AdditionalNotes *string    `json:"additional_notes,omitempty"`
}

// AssignAgentParams contains parameters for assigning a verification agent.
type AssignAgentParams struct {
	RequestID   string    `json:"-"`
	AgentID     string    `json:"agent_id" validate:"required"`
	ScheduledAt time.Time `json:"scheduled_at" validate:"required"`
}

// SubmitVerificationParams contains parameters for submitting verification results.
type SubmitVerificationParams struct {
	RequestID              string          `json:"-"`
	VerifiedBy             string          `json:"-"`
	VerificationNotes      *string         `json:"verification_notes,omitempty"`
	GPSCoordinates         json.RawMessage `json:"gps_coordinates,omitempty"`
	Photos                 json.RawMessage `json:"photos,omitempty"`
	PropertyMatchesPolygon bool            `json:"property_matches_polygon"`
	DiscrepancyMeters      *float64        `json:"discrepancy_meters,omitempty"`
}

// CreatePricingConfigParams contains parameters for creating pricing config.
type CreatePricingConfigParams struct {
	TierName                string           `json:"tier_name" validate:"required"`
	Country                 string           `json:"country" validate:"required"`
	PricePerSquareMeter     decimal.Decimal  `json:"price_per_square_meter" validate:"required,gt=0"`
	MinimumAreaSquareMeters decimal.Decimal  `json:"minimum_area_square_meters" validate:"required,gt=0"`
	MaximumAreaSquareMeters *decimal.Decimal `json:"maximum_area_square_meters,omitempty"`
	MinimumMonthlyFee       *decimal.Decimal `json:"minimum_monthly_fee,omitempty"`
	MaximumMonthlyFee       *decimal.Decimal `json:"maximum_monthly_fee,omitempty"`
	EffectiveFrom           time.Time        `json:"effective_from" validate:"required"`
	EffectiveTo             *time.Time       `json:"effective_to,omitempty"`
}

// UpdatePricingConfigParams contains parameters for updating pricing config.
type UpdatePricingConfigParams struct {
	TierName                *string          `json:"tier_name,omitempty"`
	PricePerSquareMeter     *decimal.Decimal `json:"price_per_square_meter,omitempty"`
	MinimumAreaSquareMeters *decimal.Decimal `json:"minimum_area_square_meters,omitempty"`
	MaximumAreaSquareMeters *decimal.Decimal `json:"maximum_area_square_meters,omitempty"`
	MinimumMonthlyFee       *decimal.Decimal `json:"minimum_monthly_fee,omitempty"`
	MaximumMonthlyFee       *decimal.Decimal `json:"maximum_monthly_fee,omitempty"`
	EffectiveFrom           *time.Time       `json:"effective_from,omitempty"`
	EffectiveTo             *time.Time       `json:"effective_to,omitempty"`
	IsActive                *bool            `json:"is_active,omitempty"`
}

// Filter contains filter options for listing polygons.
type Filter struct {
	BusinessID *string
	Country    *string
	IsActive   *bool
	ParentID   *string
	Page       int
	PerPage    int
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

// ApprovalFilter contains filter options for listing approvals.
type ApprovalFilter struct {
	BusinessID *string
	PolygonID  *string
	Status     *ApprovalStatus
	Page       int
	PerPage    int
}

// DefaultApprovalFilter returns a filter with default values.
func DefaultApprovalFilter() ApprovalFilter {
	return ApprovalFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the limit for pagination.
func (f ApprovalFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the offset for pagination.
func (f ApprovalFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// PricingConfigFilter contains filter options for listing pricing configs.
type PricingConfigFilter struct {
	Country  *string
	TierName *string
	IsActive *bool
	Page     int
	PerPage  int
}

// DefaultPricingConfigFilter returns a filter with default values.
func DefaultPricingConfigFilter() PricingConfigFilter {
	return PricingConfigFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the limit for pagination.
func (f PricingConfigFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the offset for pagination.
func (f PricingConfigFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// VerificationRequestFilter contains filter options for listing verification requests.
type VerificationRequestFilter struct {
	BusinessID *string
	PolygonID  *string
	Status     *VerificationRequestStatus
	AgentID    *string
	Page       int
	PerPage    int
}

// DefaultVerificationRequestFilter returns a filter with default values.
func DefaultVerificationRequestFilter() VerificationRequestFilter {
	return VerificationRequestFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the limit for pagination.
func (f VerificationRequestFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the offset for pagination.
func (f VerificationRequestFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}
