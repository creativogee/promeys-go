package joint

import (
	"encoding/json"
	"time"
)

// JointStatus represents the status of a joint.
type JointStatus string

const (
	JointStatusActive  JointStatus = "active"
	JointStatusUsed    JointStatus = "used"
	JointStatusExpired JointStatus = "expired"
	JointStatusRevoked JointStatus = "revoked"
)

// JointType represents the type of joint.
type JointType string

const (
	JointTypeBusinessToCustomer JointType = "business_to_customer"
	JointTypeBusinessToBusiness JointType = "business_to_business"
)

// Joint represents an account linking code.
type Joint struct {
	ID         string          `json:"id"`
	Code       string          `json:"code"`
	Type       JointType       `json:"type"`
	ParentID   string          `json:"parent_id"`
	ParentType string          `json:"parent_type"`
	ChildID    *string         `json:"child_id,omitempty"`
	ChildType  *string         `json:"child_type,omitempty"`
	Status     JointStatus     `json:"status"`
	ExpiresAt  time.Time       `json:"expires_at"`
	UsedAt     *time.Time      `json:"used_at,omitempty"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

// GenerateJointParams contains parameters for generating a joint code.
type GenerateJointParams struct {
	ParentID   string          `json:"parent_id" validate:"required"`
	ParentType string          `json:"parent_type" validate:"required,oneof=business customer"`
	Type       JointType       `json:"type" validate:"required"`
	ExpiresIn  *time.Duration  `json:"expires_in,omitempty"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
}

// UseJointParams contains parameters for using a joint code.
type UseJointParams struct {
	Code      string `json:"code" validate:"required"`
	ChildID   string `json:"child_id" validate:"required"`
	ChildType string `json:"child_type" validate:"required,oneof=business customer"`
}

// Filter contains filter options for listing joints.
type Filter struct {
	ParentID   *string
	ParentType *string
	ChildID    *string
	Status     *JointStatus
	Type       *JointType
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

// Constants for joint generation.
const (
	DefaultJointExpiryHours = 24
	JointCodeLength         = 8
)
