package systemlog

import (
	"encoding/json"
	"time"
)

// LogType represents the type of log entry.
type LogType string

const (
	LogTypeSystem   LogType = "system"
	LogTypeAudit    LogType = "audit"
	LogTypeSecurity LogType = "security"
	LogTypeAccess   LogType = "access"
)

// Severity represents the severity level of a log entry.
type Severity string

const (
	SeverityDebug    Severity = "debug"
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityError    Severity = "error"
	SeverityCritical Severity = "critical"
)

// ResourceAction represents the action performed on a resource.
type ResourceAction string

const (
	ResourceActionGet    ResourceAction = "GET"
	ResourceActionCreate ResourceAction = "CREATE"
	ResourceActionUpdate ResourceAction = "UPDATE"
	ResourceActionDelete ResourceAction = "DELETE"
)

// LogStatus represents the status of a logged operation.
type LogStatus string

const (
	LogStatusSuccess LogStatus = "success"
	LogStatusFailure LogStatus = "failure"
)

// Log represents a system log entry.
type Log struct {
	ID             string          `json:"id"`
	Type           LogType         `json:"type"`
	Severity       Severity        `json:"severity"`
	Message        string          `json:"message"`
	ResourceType   *string         `json:"resource_type,omitempty"`
	ResourceID     *string         `json:"resource_id,omitempty"`
	ResourceAction *ResourceAction `json:"resource_action,omitempty"`
	UserID         *string         `json:"user_id,omitempty"`
	UserType       *string         `json:"user_type,omitempty"`
	BusinessID     *string         `json:"business_id,omitempty"`
	Country        *string         `json:"country,omitempty"`
	IPAddress      *string         `json:"ip_address,omitempty"`
	UserAgent      *string         `json:"user_agent,omitempty"`
	Status         LogStatus       `json:"status"`
	DurationMs     *int64          `json:"duration_ms,omitempty"`
	Metadata       json.RawMessage `json:"metadata,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}

// CreateLogParams contains parameters for creating a log entry.
type CreateLogParams struct {
	Type           LogType
	Severity       Severity
	Message        string
	ResourceType   *string
	ResourceID     *string
	ResourceAction *ResourceAction
	UserID         *string
	UserType       *string
	BusinessID     *string
	Country        *string
	IPAddress      *string
	UserAgent      *string
	Status         LogStatus
	DurationMs     *int64
	Metadata       json.RawMessage
}

// Filter contains filter options for listing logs.
type Filter struct {
	Type         *LogType
	Severity     *Severity
	UserID       *string
	BusinessID   *string
	Country      *string
	ResourceType *string
	Status       *LogStatus
	FromDate     *time.Time
	ToDate       *time.Time
	Page         int
	PerPage      int
}

// DefaultFilter returns a filter with default values.
func DefaultFilter() Filter {
	return Filter{
		Page:    1,
		PerPage: 50,
	}
}

// Limit returns the limit for pagination.
func (f Filter) Limit() int {
	if f.PerPage <= 0 {
		return 50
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

// LogOption configures a log entry.
type LogOption func(*CreateLogParams)

// WithUser sets the user information for the log entry.
func WithUser(userID, userType string) LogOption {
	return func(p *CreateLogParams) {
		p.UserID = &userID
		p.UserType = &userType
	}
}

// WithBusiness sets the business ID for the log entry.
func WithBusiness(businessID string) LogOption {
	return func(p *CreateLogParams) {
		p.BusinessID = &businessID
	}
}

// WithResource sets the resource information for the log entry.
func WithResource(resourceType, resourceID string, action ResourceAction) LogOption {
	return func(p *CreateLogParams) {
		p.ResourceType = &resourceType
		p.ResourceID = &resourceID
		p.ResourceAction = &action
	}
}

// WithIP sets the IP address for the log entry.
func WithIP(ipAddress string) LogOption {
	return func(p *CreateLogParams) {
		p.IPAddress = &ipAddress
	}
}

// WithUserAgent sets the user agent for the log entry.
func WithUserAgent(userAgent string) LogOption {
	return func(p *CreateLogParams) {
		p.UserAgent = &userAgent
	}
}

// WithCountry sets the country for the log entry.
func WithCountry(country string) LogOption {
	return func(p *CreateLogParams) {
		p.Country = &country
	}
}

// WithDuration sets the duration in milliseconds for the log entry.
func WithDuration(durationMs int64) LogOption {
	return func(p *CreateLogParams) {
		p.DurationMs = &durationMs
	}
}

// WithMetadata sets the metadata for the log entry.
func WithMetadata(metadata json.RawMessage) LogOption {
	return func(p *CreateLogParams) {
		p.Metadata = metadata
	}
}
