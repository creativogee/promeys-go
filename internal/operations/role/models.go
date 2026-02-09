package role

import "time"

// Role represents a system role.
type Role struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateParams contains parameters for creating a role.
type CreateParams struct {
	Name        string  `json:"name" validate:"required,min=2,max=100"`
	Description *string `json:"description,omitempty"`
}

// UpdateParams contains parameters for updating a role.
type UpdateParams struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=2,max=100"`
	Description *string `json:"description,omitempty"`
}

// Filter contains filters for listing roles.
type Filter struct {
	Name    *string `json:"name,omitempty"`
	Page    int     `json:"page"`
	PerPage int     `json:"per_page"`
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

// AssignRoleParams contains parameters for assigning a role to an admin.
type AssignRoleParams struct {
	AdminID string `json:"admin_id" validate:"required"`
	RoleID  string `json:"role_id" validate:"required"`
}

// AssignPermissionParams contains parameters for assigning a permission to a role.
type AssignPermissionParams struct {
	RoleID       string `json:"role_id" validate:"required"`
	PermissionID string `json:"permission_id" validate:"required"`
}
