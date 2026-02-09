package product

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// MovementType represents the type of inventory movement.
type MovementType string

const (
	MovementTypeSale       MovementType = "sale"
	MovementTypeRestock    MovementType = "restock"
	MovementTypeAdjustment MovementType = "adjustment"
	MovementTypeRefund     MovementType = "refund"
)

// Product represents a business product.
type Product struct {
	ID          string          `json:"id"`
	BusinessID  string          `json:"business_id"`
	Category    *string         `json:"category,omitempty"`
	Name        string          `json:"name"`
	Description *string         `json:"description,omitempty"`
	Thumbnail   *string         `json:"thumbnail,omitempty"`
	SKU         *string         `json:"sku,omitempty"`
	Unit        *string         `json:"unit,omitempty"`
	Price       decimal.Decimal `json:"price"`
	Currency    string          `json:"currency"`
	Country     string          `json:"country"`
	Quantity    int             `json:"quantity"`
	IsActive    bool            `json:"is_active"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// Movement represents a product inventory movement.
type Movement struct {
	ID             string          `json:"id"`
	BusinessID     string          `json:"business_id"`
	ProductID      string          `json:"product_id"`
	Reference      *string         `json:"reference,omitempty"`
	MovementType   MovementType    `json:"movement_type"`
	QuantityChange int             `json:"quantity_change"`
	QuantityBefore int             `json:"quantity_before"`
	QuantityAfter  int             `json:"quantity_after"`
	Amount         decimal.Decimal `json:"amount"`
	Currency       string          `json:"currency"`
	OccurredAt     time.Time       `json:"occurred_at"`
	Metadata       json.RawMessage `json:"metadata,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// CreateParams contains parameters for creating a product.
type CreateParams struct {
	BusinessID  string          `json:"-"`
	Category    *string         `json:"category,omitempty"`
	Name        string          `json:"name" validate:"required"`
	Description *string         `json:"description,omitempty"`
	Thumbnail   *string         `json:"thumbnail,omitempty"`
	SKU         *string         `json:"sku,omitempty"`
	Unit        *string         `json:"unit,omitempty"`
	Price       decimal.Decimal `json:"price" validate:"required,gte=0"`
	Currency    string          `json:"currency" validate:"required,len=3"`
	Country     string          `json:"country" validate:"required,len=2"`
	Quantity    int             `json:"quantity"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
}

// UpdateParams contains parameters for updating a product.
type UpdateParams struct {
	Category    *string          `json:"category,omitempty"`
	Name        *string          `json:"name,omitempty"`
	Description *string          `json:"description,omitempty"`
	Thumbnail   *string          `json:"thumbnail,omitempty"`
	SKU         *string          `json:"sku,omitempty"`
	Unit        *string          `json:"unit,omitempty"`
	Price       *decimal.Decimal `json:"price,omitempty"`
	Quantity    *int             `json:"quantity,omitempty"`
	IsActive    *bool            `json:"is_active,omitempty"`
	Metadata    json.RawMessage  `json:"metadata,omitempty"`
}

// TrackMovementParams contains parameters for tracking a movement.
type TrackMovementParams struct {
	BusinessID   string          `json:"-"`
	ProductID    string          `json:"product_id" validate:"required"`
	Reference    *string         `json:"reference,omitempty"`
	MovementType MovementType    `json:"movement_type" validate:"required"`
	Quantity     int             `json:"quantity" validate:"required"`
	Amount       decimal.Decimal `json:"amount"`
	Currency     string          `json:"currency"`
	OccurredAt   *time.Time      `json:"occurred_at,omitempty"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
}

// RestockParams contains parameters for restocking a product.
type RestockParams struct {
	ProductID string `json:"product_id" validate:"required"`
	Quantity  int    `json:"quantity" validate:"required,gt=0"`
}

// AdjustQuantityParams contains parameters for adjusting product quantity.
type AdjustQuantityParams struct {
	ProductID string `json:"product_id" validate:"required"`
	Quantity  int    `json:"quantity" validate:"required"`
	Reason    string `json:"reason"`
}

// Filter contains filter options for listing products.
type Filter struct {
	BusinessID *string
	Category   *string
	IsActive   *bool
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

// MovementFilter contains filter options for listing movements.
type MovementFilter struct {
	BusinessID   *string
	ProductID    *string
	MovementType *MovementType
	FromDate     *time.Time
	ToDate       *time.Time
	Page         int
	PerPage      int
}

// DefaultMovementFilter returns a filter with default values.
func DefaultMovementFilter() MovementFilter {
	return MovementFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the limit for pagination.
func (f MovementFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the offset for pagination.
func (f MovementFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}
