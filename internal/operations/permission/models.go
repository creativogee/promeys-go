package permission

import "time"

// Resource represents the resource a permission applies to.
type Resource string

const (
	ResourceSystem     Resource = "@"
	ResourceAll        Resource = "*"
	ResourceAdmin      Resource = "admin"
	ResourceFinance    Resource = "finance"
	ResourceRole       Resource = "role"
	ResourcePermission Resource = "permission"
)

// Action represents the action a permission allows.
type Action string

const (
	ActionAll    Action = "*"
	ActionCreate Action = "create"
	ActionGet    Action = "get"
	ActionList   Action = "list"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
)

// Permission represents a system permission.
type Permission struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Resource    Resource  `json:"resource"`
	Action      Action    `json:"action"`
	Description *string   `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateParams contains parameters for creating a permission.
type CreateParams struct {
	Resource    Resource `json:"resource" validate:"required"`
	Action      Action   `json:"action" validate:"required"`
	Description *string  `json:"description,omitempty"`
}

// UpdateParams contains parameters for updating a permission.
type UpdateParams struct {
	Description *string `json:"description,omitempty"`
}

// Filter contains filters for listing permissions.
type Filter struct {
	Resource *Resource `json:"resource,omitempty"`
	Action   *Action   `json:"action,omitempty"`
	Name     *string   `json:"name,omitempty"`
	Page     int       `json:"page"`
	PerPage  int       `json:"per_page"`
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
