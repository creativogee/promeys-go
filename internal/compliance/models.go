// Package compliance provides AML, sanctions, and fraud detection functionality.
package compliance

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// AMLAlert represents an anti-money laundering alert.
type AMLAlert struct {
	ID              string          `json:"id"`
	AlertType       string          `json:"alert_type"`
	Severity        string          `json:"severity"` // low, medium, high, critical
	CustomerID      string          `json:"customer_id"`
	CustomerName    string          `json:"customer_name"`
	TransactionID   *string         `json:"transaction_id,omitempty"`
	Amount          decimal.Decimal `json:"amount"`
	Currency        string          `json:"currency"`
	RuleTriggered   string          `json:"rule_triggered"`
	RuleDescription string          `json:"rule_description"`
	Evidence        json.RawMessage `json:"evidence,omitempty"`
	Status          string          `json:"status"` // open, investigating, cleared, escalated
	AssignedTo      *string         `json:"assigned_to,omitempty"`
	AssignedAt      *time.Time      `json:"assigned_at,omitempty"`
	ResolvedAt      *time.Time      `json:"resolved_at,omitempty"`
	Resolution      *string         `json:"resolution,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// AMLAlertFilter represents filter options for AML alerts.
type AMLAlertFilter struct {
	Status    *string
	Severity  *string
	AlertType *string
	AssignedTo *string
	FromDate  *time.Time
	ToDate    *time.Time
	Page      int
	PerPage   int
}

// DefaultAMLAlertFilter returns a default filter.
func DefaultAMLAlertFilter() AMLAlertFilter {
	return AMLAlertFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the pagination limit.
func (f AMLAlertFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the pagination offset.
func (f AMLAlertFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// SanctionsHit represents a sanctions screening hit.
type SanctionsHit struct {
	ID               string          `json:"id"`
	ScreeningType    string          `json:"screening_type"` // customer, transaction, beneficiary
	CustomerID       string          `json:"customer_id"`
	CustomerName     string          `json:"customer_name"`
	TransactionID    *string         `json:"transaction_id,omitempty"`
	ListName         string          `json:"list_name"`     // e.g., "OFAC", "UN", "EU", "HMT"
	MatchedName      string          `json:"matched_name"`
	MatchScore       float64         `json:"match_score"`
	MatchType        string          `json:"match_type"`    // exact, fuzzy, phonetic
	EntityType       string          `json:"entity_type"`   // individual, entity, vessel, aircraft
	SanctionsProgram *string         `json:"sanctions_program,omitempty"`
	SanctionsCountry *string         `json:"sanctions_country,omitempty"`
	Status           string          `json:"status"`        // pending, cleared, confirmed
	ClearedBy        *string         `json:"cleared_by,omitempty"`
	ClearedAt        *time.Time      `json:"cleared_at,omitempty"`
	ClearanceReason  *string         `json:"clearance_reason,omitempty"`
	Evidence         json.RawMessage `json:"evidence,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// SanctionsHitFilter represents filter options for sanctions hits.
type SanctionsHitFilter struct {
	Status    *string
	ListName  *string
	ScreeningType *string
	FromDate  *time.Time
	ToDate    *time.Time
	Page      int
	PerPage   int
}

// DefaultSanctionsHitFilter returns a default filter.
func DefaultSanctionsHitFilter() SanctionsHitFilter {
	return SanctionsHitFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the pagination limit.
func (f SanctionsHitFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the pagination offset.
func (f SanctionsHitFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// FraudAlert represents a fraud detection alert.
type FraudAlert struct {
	ID            string          `json:"id"`
	AlertType     string          `json:"alert_type"`     // velocity, amount, location, device, pattern
	Severity      string          `json:"severity"`       // low, medium, high, critical
	CustomerID    string          `json:"customer_id"`
	CustomerName  string          `json:"customer_name"`
	TransactionID *string         `json:"transaction_id,omitempty"`
	WalletID      *string         `json:"wallet_id,omitempty"`
	Amount        decimal.Decimal `json:"amount,omitempty"`
	Currency      string          `json:"currency,omitempty"`
	RiskScore     float64         `json:"risk_score"`
	RiskFactors   []string        `json:"risk_factors"`
	Description   string          `json:"description"`
	Status        string          `json:"status"`         // open, investigating, blocked, cleared, escalated
	AssignedTo    *string         `json:"assigned_to,omitempty"`
	AssignedAt    *time.Time      `json:"assigned_at,omitempty"`
	ResolvedAt    *time.Time      `json:"resolved_at,omitempty"`
	Resolution    *string         `json:"resolution,omitempty"`
	Evidence      json.RawMessage `json:"evidence,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// FraudAlertFilter represents filter options for fraud alerts.
type FraudAlertFilter struct {
	Status    *string
	Severity  *string
	AlertType *string
	AssignedTo *string
	FromDate  *time.Time
	ToDate    *time.Time
	Page      int
	PerPage   int
}

// DefaultFraudAlertFilter returns a default filter.
func DefaultFraudAlertFilter() FraudAlertFilter {
	return FraudAlertFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the pagination limit.
func (f FraudAlertFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the pagination offset.
func (f FraudAlertFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// AssignAlertParams contains parameters for assigning an alert.
type AssignAlertParams struct {
	AlertID    string `json:"alert_id"`
	AssignedTo string `json:"assigned_to"`
}

// ResolveAlertParams contains parameters for resolving an alert.
type ResolveAlertParams struct {
	AlertID    string `json:"alert_id"`
	Status     string `json:"status"`
	Resolution string `json:"resolution"`
	ResolvedBy string `json:"resolved_by"`
}

// ComplianceStats represents compliance statistics.
type ComplianceStats struct {
	Timestamp          time.Time `json:"timestamp"`
	OpenAMLAlerts      int64     `json:"open_aml_alerts"`
	OpenSanctionsHits  int64     `json:"open_sanctions_hits"`
	OpenFraudAlerts    int64     `json:"open_fraud_alerts"`
	HighSeverityCount  int64     `json:"high_severity_count"`
	PendingActions     int64     `json:"pending_actions"`
	TodayAlerts        int64     `json:"today_alerts"`
	WeekAlerts         int64     `json:"week_alerts"`
}

// AMLRule represents an AML detection rule.
type AMLRule struct {
	ID          string          `json:"id"`
	RuleName    string          `json:"rule_name"`
	Description string          `json:"description"`
	RuleType    string          `json:"rule_type"`
	Severity    string          `json:"severity"`
	Conditions  json.RawMessage `json:"conditions,omitempty"`
	IsActive    bool            `json:"is_active"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// PEPMatch represents a PEP (Politically Exposed Person) match.
type PEPMatch struct {
	ID              string          `json:"id"`
	CustomerID      string          `json:"customer_id"`
	CustomerName    string          `json:"customer_name"`
	MatchedName     string          `json:"matched_name"`
	MatchScore      float64         `json:"match_score"`
	PEPRole         string          `json:"pep_role"`
	Country         string          `json:"country"`
	Status          string          `json:"status"`
	VerifiedBy      *string         `json:"verified_by,omitempty"`
	VerifiedAt      *time.Time      `json:"verified_at,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// ComplianceCase represents a compliance investigation case.
type ComplianceCase struct {
	ID              string          `json:"id"`
	CaseNumber      string          `json:"case_number"`
	CaseType        string          `json:"case_type"`      // aml, sanctions, fraud, internal
	Priority        string          `json:"priority"`       // low, medium, high, critical
	Status          string          `json:"status"`         // open, investigating, resolved, closed
	SubjectID       string          `json:"subject_id"`     // customer_id or business_id
	SubjectType     string          `json:"subject_type"`   // customer, business
	SubjectName     string          `json:"subject_name"`
	RelatedAlertID  *string         `json:"related_alert_id,omitempty"`
	AssignedTo      *string         `json:"assigned_to,omitempty"`
	AssignedAt      *time.Time      `json:"assigned_at,omitempty"`
	Description     string          `json:"description"`
	Resolution      *string         `json:"resolution,omitempty"`
	ResolvedAt      *time.Time      `json:"resolved_at,omitempty"`
	ResolvedBy      *string         `json:"resolved_by,omitempty"`
	Notes           json.RawMessage `json:"notes,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// ComplianceCaseFilter represents filter options for compliance cases.
type ComplianceCaseFilter struct {
	CaseType   *string
	Priority   *string
	Status     *string
	SubjectID  *string
	AssignedTo *string
	FromDate   *time.Time
	ToDate     *time.Time
	Page       int
	PerPage    int
}

// DefaultComplianceCaseFilter returns a default filter.
func DefaultComplianceCaseFilter() ComplianceCaseFilter {
	return ComplianceCaseFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the pagination limit.
func (f ComplianceCaseFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the pagination offset.
func (f ComplianceCaseFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// CreateComplianceCaseParams contains parameters for creating a compliance case.
type CreateComplianceCaseParams struct {
	CaseType       string  `json:"case_type" validate:"required"`
	Priority       string  `json:"priority" validate:"required"`
	SubjectID      string  `json:"subject_id" validate:"required"`
	SubjectType    string  `json:"subject_type" validate:"required"`
	RelatedAlertID *string `json:"related_alert_id,omitempty"`
	Description    string  `json:"description" validate:"required"`
	AssignedTo     *string `json:"assigned_to,omitempty"`
}

// UpdateComplianceCaseParams contains parameters for updating a compliance case.
type UpdateComplianceCaseParams struct {
	Priority   *string `json:"priority,omitempty"`
	Status     *string `json:"status,omitempty"`
	AssignedTo *string `json:"assigned_to,omitempty"`
	Resolution *string `json:"resolution,omitempty"`
	Notes      []byte  `json:"notes,omitempty"`
}

// STRRecord represents a Suspicious Transaction Report.
type STRRecord struct {
	ID                string          `json:"id"`
	ReportNumber      string          `json:"report_number"`
	CustomerID        string          `json:"customer_id"`
	CustomerName      string          `json:"customer_name"`
	TransactionID     *string         `json:"transaction_id,omitempty"`
	TransactionRef    *string         `json:"transaction_ref,omitempty"`
	Amount            decimal.Decimal `json:"amount"`
	Currency          string          `json:"currency"`
	SuspicionReason   string          `json:"suspicion_reason"`
	SuspicionDetails  string          `json:"suspicion_details"`
	Status            string          `json:"status"`           // draft, submitted, acknowledged, under_review, closed
	SubmittedTo       string          `json:"submitted_to"`     // e.g., "NFIU", "EFCC"
	SubmittedAt       *time.Time      `json:"submitted_at,omitempty"`
	SubmittedBy       *string         `json:"submitted_by,omitempty"`
	AcknowledgedAt    *time.Time      `json:"acknowledged_at,omitempty"`
	ReferenceNumber   *string         `json:"reference_number,omitempty"` // Reference from authority
	ClosureReason     *string         `json:"closure_reason,omitempty"`
	ClosedAt          *time.Time      `json:"closed_at,omitempty"`
	ClosedBy          *string         `json:"closed_by,omitempty"`
	SupportingDocs    json.RawMessage `json:"supporting_docs,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

// STRRecordFilter represents filter options for STR records.
type STRRecordFilter struct {
	Status    *string
	CustomerID *string
	FromDate  *time.Time
	ToDate    *time.Time
	Page      int
	PerPage   int
}

// DefaultSTRRecordFilter returns a default filter.
func DefaultSTRRecordFilter() STRRecordFilter {
	return STRRecordFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the pagination limit.
func (f STRRecordFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the pagination offset.
func (f STRRecordFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// CreateSTRParams contains parameters for creating an STR.
type CreateSTRParams struct {
	CustomerID       string          `json:"customer_id" validate:"required"`
	TransactionID    *string         `json:"transaction_id,omitempty"`
	TransactionRef   *string         `json:"transaction_ref,omitempty"`
	Amount           decimal.Decimal `json:"amount" validate:"required"`
	Currency         string          `json:"currency" validate:"required,len=3"`
	SuspicionReason  string          `json:"suspicion_reason" validate:"required"`
	SuspicionDetails string          `json:"suspicion_details" validate:"required"`
	SubmittedTo      string          `json:"submitted_to" validate:"required"`
}

// SubmitSTRParams contains parameters for submitting an STR.
type SubmitSTRParams struct {
	SubmittedBy string `json:"submitted_by"`
}

// CloseSTRParams contains parameters for closing an STR.
type CloseSTRParams struct {
	ClosureReason string `json:"closure_reason" validate:"required"`
	ClosedBy      string `json:"closed_by"`
}
