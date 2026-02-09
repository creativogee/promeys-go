package actionrequest

import (
	"encoding/json"
	"time"
)

// Status represents the status of an action request.
type Status string

const (
	StatusPending    Status = "pending"
	StatusApproved   Status = "approved"
	StatusDeclined   Status = "declined"
	StatusExpired    Status = "expired"
	StatusCancelled  Status = "cancelled"
	StatusInProgress Status = "in_progress"
)

// ActionRequest represents a maker-checker privileged action request.
type ActionRequest struct {
	ID                int64           `json:"id"`
	RequestID         string          `json:"request_id"`          // UUID for idempotency
	ActionID          string          `json:"action_id"`           // From policy registry (e.g., "lien.place")
	Module            string          `json:"module"`              // banking/operations/admin/engineering
	Description       string          `json:"description"`
	RiskClass         string          `json:"risk_class"`          // low/medium/high/critical

	// Maker (submitter)
	MakerID        string          `json:"maker_id"`
	MakerEmail     string          `json:"maker_email"`
	MakerRoles     []string        `json:"maker_roles"`
	SubmittedAt    time.Time       `json:"submitted_at"`
	StepUpVerified bool            `json:"step_up_verified"`    // WebAuthn/TOTP confirmed

	// Checker (approver) - may be null if pending
	CheckerID      *string         `json:"checker_id,omitempty"`
	CheckerEmail   *string         `json:"checker_email,omitempty"`
	CheckerRoles   []string        `json:"checker_roles,omitempty"`
	DecidedAt      *time.Time      `json:"decided_at,omitempty"`

	// Target and payload
	TargetType    string          `json:"target_type"`         // e.g., "lien", "wallet", "customer"
	TargetID      *string         `json:"target_id,omitempty"`
	BeforeState   json.RawMessage `json:"before_state,omitempty"` // JSON snapshot before
	AfterState    json.RawMessage `json:"after_state,omitempty"`  // JSON payload to apply

	// Reason and metadata
	ReasonCode      string          `json:"reason_code"`
	ReasonText      string          `json:"reason_text"`
	RequestIP       string          `json:"request_ip"`
	RequestIDHeader string          `json:"request_id_header"`   // HTTP request ID for tracing
	UserAgent       string          `json:"user_agent"`

	// SLA and escalation
	SLAMinutes    int             `json:"sla_minutes"`
	SLABreachAt   *time.Time      `json:"sla_breach_at,omitempty"`
	EscalatedTo   *string         `json:"escalated_to,omitempty"`
	EscalatedAt   *time.Time      `json:"escalated_at,omitempty"`

	// Status
	Status        Status          `json:"status"`
	FailureReason *string         `json:"failure_reason,omitempty"` // If declined or failed

	// Effect tracking (if approved and applied)
	EffectApplied   bool            `json:"effect_applied"`
	EffectAppliedAt *time.Time      `json:"effect_applied_at,omitempty"`
	EffectError     *string         `json:"effect_error,omitempty"`

	// Metadata
	Metadata      json.RawMessage `json:"metadata,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// CreateParams contains parameters for creating an action request.
type CreateParams struct {
	RequestID       string          `json:"request_id" validate:"required"`           // UUID
	ActionID        string          `json:"action_id" validate:"required"`            // From policy registry
	Module          string          `json:"module" validate:"required"`
	Description     string          `json:"description" validate:"required"`
	RiskClass       string          `json:"risk_class" validate:"required,oneof=low medium high critical"`

	MakerID         string          `json:"maker_id" validate:"required"`
	MakerEmail      string          `json:"maker_email" validate:"required,email"`
	MakerRoles      []string        `json:"maker_roles"`
	StepUpVerified  bool            `json:"step_up_verified"`

	TargetType      string          `json:"target_type" validate:"required"`
	TargetID        *string         `json:"target_id,omitempty"`
	BeforeState     json.RawMessage `json:"before_state,omitempty"`
	AfterState      json.RawMessage `json:"after_state,omitempty"`

	ReasonCode      string          `json:"reason_code" validate:"required"`
	ReasonText      string          `json:"reason_text" validate:"required,max=1000"`
	RequestIP       string          `json:"request_ip" validate:"required"`
	RequestIDHeader string          `json:"request_id_header"`
	UserAgent       string          `json:"user_agent"`

	SLAMinutes      int             `json:"sla_minutes" validate:"required,min=5,max=10080"` // 5 min to 1 week
}

// ApproveParams contains parameters for approving an action request.
type ApproveParams struct {
	RequestID       string   `json:"request_id" validate:"required"`
	CheckerID       string   `json:"checker_id" validate:"required"`
	CheckerEmail    string   `json:"checker_email" validate:"required,email"`
	CheckerRoles    []string `json:"checker_roles"`
	StepUpVerified  bool     `json:"step_up_verified"`
	DecisionIP      string   `json:"decision_ip" validate:"required"`
	UserAgent       string   `json:"user_agent"`
}

// DeclineParams contains parameters for declining an action request.
type DeclineParams struct {
	RequestID       string   `json:"request_id" validate:"required"`
	CheckerID       string   `json:"checker_id" validate:"required"`
	CheckerEmail    string   `json:"checker_email" validate:"required,email"`
	CheckerRoles    []string `json:"checker_roles"`
	StepUpVerified  bool     `json:"step_up_verified"`
	DecisionIP      string   `json:"decision_ip" validate:"required"`
	UserAgent       string   `json:"user_agent"`
	DeclineReason   string   `json:"decline_reason" validate:"required,max=1000"`
}

// Filter contains filters for listing action requests.
type Filter struct {
	Status          *Status   `json:"status,omitempty"`
	ActionID        *string   `json:"action_id,omitempty"`
	Module          *string   `json:"module,omitempty"`
	MakerID         *string   `json:"maker_id,omitempty"`
	CheckerID       *string   `json:"checker_id,omitempty"`
	TargetType      *string   `json:"target_type,omitempty"`
	TargetID        *string   `json:"target_id,omitempty"`
	RiskClass       *string   `json:"risk_class,omitempty"`
	SLABreachedOnly *bool     `json:"sla_breached_only,omitempty"`
	AssignedToRoles []string  `json:"assigned_to_roles,omitempty"` // For checker queue
	FromDate        *time.Time `json:"from_date,omitempty"`
	ToDate          *time.Time `json:"to_date,omitempty"`
	Page            int       `json:"page"`
	PerPage         int       `json:"per_page"`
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

// Summary provides aggregate statistics for action requests.
type Summary struct {
	TotalPending      int64           `json:"total_pending"`
	TotalApproved     int64           `json:"total_approved"`
	TotalDeclined     int64           `json:"total_declined"`
	TotalExpired      int64           `json:"total_expired"`
	SLABreachedCount  int64           `json:"sla_breached_count"`
	ByRiskClass       map[string]int64 `json:"by_risk_class"`
}
