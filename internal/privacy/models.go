// Package privacy provides NDPR (Nigerian Data Protection Regulation) data subject rights management.
package privacy

import (
	"encoding/json"
	"time"
)

// DSRType represents the type of Data Subject Request.
type DSRType string

const (
	DSRAccess        DSRType = "access"
	DSRRectification DSRType = "rectification"
	DSRErasure       DSRType = "erasure"
	DSRRestriction   DSRType = "restriction"
	DSRPortability   DSRType = "portability"
	DSRDataBreach    DSRType = "data_breach"
)

// DSRStatus represents the status of a Data Subject Request.
type DSRStatus string

const (
	DSRStatusPending    DSRStatus = "pending"
	DSRStatusInProgress DSRStatus = "in_progress"
	DSRStatusFulfilled  DSRStatus = "fulfilled"
	DSRStatusRejected   DSRStatus = "rejected"
	DSRStatusEscalated  DSRStatus = "escalated"
)

// DSRRequest represents a Data Subject Rights request.
type DSRRequest struct {
	ID             string          `json:"id"`
	RequestType    DSRType         `json:"request_type"`
	Status         DSRStatus       `json:"status"`
	CustomerID     string          `json:"customer_id"`
	CustomerName   string          `json:"customer_name"`
	CustomerEmail  string          `json:"customer_email"`
	Description    string          `json:"description"`
	Priority       string          `json:"priority"`     // low, medium, high
	SLADeadline    time.Time       `json:"sla_deadline"` // NDPR: 30 days
	SubmittedAt    time.Time       `json:"submitted_at"`
	SubmittedVia   string          `json:"submitted_via"` // web, email, phone, in_person
	AssignedTo     *string         `json:"assigned_to,omitempty"`
	AssignedAt     *time.Time      `json:"assigned_at,omitempty"`
	Resolution     *string         `json:"resolution,omitempty"`
	ResolvedAt     *time.Time      `json:"resolved_at,omitempty"`
	ResolvedBy     *string         `json:"resolved_by,omitempty"`
	DataExportedAt *time.Time      `json:"data_exported_at,omitempty"`
	ExportURL      *string         `json:"export_url,omitempty"`
	Evidence       json.RawMessage `json:"evidence,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// DSRFilter represents filter options for DSR requests.
type DSRFilter struct {
	Status      *string
	RequestType *string
	Priority    *string
	AssignedTo  *string
	CustomerID  *string
	FromDate    *time.Time
	ToDate      *time.Time
	Page        int
	PerPage     int
}

// DefaultDSRFilter returns a default filter.
func DefaultDSRFilter() DSRFilter {
	return DSRFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the pagination limit.
func (f DSRFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the pagination offset.
func (f DSRFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// ConsentRecord represents a consent record for a customer.
type ConsentRecord struct {
	ID                  string          `json:"id"`
	CustomerID          string          `json:"customer_id"`
	ConsentType         string          `json:"consent_type"` // marketing, analytics, third_party, data_processing
	Granted             bool            `json:"granted"`
	GrantedAt           *time.Time      `json:"granted_at,omitempty"`
	RevokedAt           *time.Time      `json:"revoked_at,omitempty"`
	Version             string          `json:"version"`
	PolicyURI           *string         `json:"policy_uri,omitempty"`
	PolicyContentSHA256 *string         `json:"policy_content_sha256,omitempty"`
	IPAddress           *string         `json:"ip_address,omitempty"`
	UserAgent           *string         `json:"user_agent,omitempty"`
	ConsentForm         json.RawMessage `json:"consent_form,omitempty"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

// DataBreach represents a data breach record.
type DataBreach struct {
	ID                  string          `json:"id"`
	IncidentDate        time.Time       `json:"incident_date"`
	DiscoveryDate       time.Time       `json:"discovery_date"`
	DetectionMethod     string          `json:"detection_method"`
	Severity            string          `json:"severity"` // low, medium, high, critical
	Status              string          `json:"status"`   // investigating, contained, resolved
	AffectedRecords     int64           `json:"affected_records"`
	AffectedCustomers   int64           `json:"affected_customers"`
	DataTypes           []string        `json:"data_types"`
	Description         string          `json:"description"`
	RootCause           string          `json:"root_cause"`
	Remediation         string          `json:"remediation"`
	ReportedToNDPC      *time.Time      `json:"reported_to_ndpc,omitempty"`
	ReportedToCustomers *time.Time      `json:"reported_to_customers,omitempty"`
	ResolutionNotes     *string         `json:"resolution_notes,omitempty"`
	Evidence            json.RawMessage `json:"evidence,omitempty"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

// NDPRDashboardStats represents NDPR compliance statistics.
type NDPRDashboardStats struct {
	Timestamp          time.Time `json:"timestamp"`
	PendingDSRCount    int64     `json:"pending_dsr_count"`
	OverdueDSRCount    int64     `json:"overdue_dsr_count"`
	ConsentRatePercent float64   `json:"consent_rate_percent"`
	DataBreachCount    int64     `json:"data_breach_count_12m"`
}

// CreateDSRParams contains parameters for creating a DSR.
type CreateDSRParams struct {
	RequestType  DSRType `json:"request_type"`
	CustomerID   string  `json:"customer_id"`
	Description  string  `json:"description"`
	SubmittedVia string  `json:"submitted_via"`
	IPAddress    *string `json:"ip_address,omitempty"`
}

// FulfillDSRParams contains parameters for fulfilling a DSR.
type FulfillDSRParams struct {
	DSRID      string  `json:"dsr_id"`
	Resolution string  `json:"resolution"`
	ExportURL  *string `json:"export_url,omitempty"`
	ResolvedBy string  `json:"resolved_by"`
}

// AssignDSRParams contains parameters for assigning a DSR.
type AssignDSRParams struct {
	DSRID      string `json:"dsr_id"`
	AssignedTo string `json:"assigned_to"`
}

// CreateDataBreachParams contains parameters for creating a data breach record.
type CreateDataBreachParams struct {
	IncidentDate      time.Time `json:"incident_date"`
	DiscoveryDate     time.Time `json:"discovery_date"`
	DetectionMethod   string    `json:"detection_method"`
	Severity          string    `json:"severity"`
	AffectedRecords   int64     `json:"affected_records"`
	AffectedCustomers int64     `json:"affected_customers"`
	DataTypes         []string  `json:"data_types"`
	Description       string    `json:"description"`
	RootCause         string    `json:"root_cause"`
}

// UpdateConsentParams updates consent and optional policy pointer fields.
type UpdateConsentParams struct {
	Granted             bool
	Version             string
	PolicyURI           string
	PolicyContentSHA256 string
}

// PublishedPolicy is the canonical privacy policy pointer (immutable blob in object storage + deploy config).
type PublishedPolicy struct {
	URI           string `json:"uri"`
	Version       string `json:"version"`
	EffectiveDate string `json:"effective_date,omitempty"` // RFC3339, optional
	ContentSHA256 string `json:"content_sha256,omitempty"`
}
