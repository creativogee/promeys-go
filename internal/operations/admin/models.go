package admin

import (
	"encoding/json"
	"time"
)

// Admin represents an admin user.
type Admin struct {
	ID                  string          `json:"id"`
	Email               string          `json:"email"`
	Password            string          `json:"-"` // Never expose in JSON
	IsActive            bool            `json:"is_active"`
	FirstName           *string         `json:"first_name,omitempty"`
	LastName            *string         `json:"last_name,omitempty"`
	PhoneNumber         *string         `json:"phone_number,omitempty"`
	LastLoginAt         *time.Time      `json:"last_login_at,omitempty"`
	FailedLoginAttempts int             `json:"failed_login_attempts"`
	LockedUntil         *time.Time      `json:"locked_until,omitempty"`
	PasswordChangedAt   *time.Time      `json:"password_changed_at,omitempty"`
	Metadata            json.RawMessage `json:"metadata,omitempty"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

// CreateParams contains parameters for creating an admin.
type CreateParams struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,password"`
}

// UpdateParams contains parameters for updating an admin.
type UpdateParams struct {
	FirstName   *string `json:"first_name,omitempty"`
	LastName    *string `json:"last_name,omitempty"`
	PhoneNumber *string `json:"phone_number,omitempty"`
	IsActive    *bool   `json:"is_active,omitempty"`
}

// Filter contains filters for listing admins.
type Filter struct {
	Email    *string `json:"email,omitempty"`
	IsActive *bool   `json:"is_active,omitempty"`
	Page     int     `json:"page"`
	PerPage  int     `json:"per_page"`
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
