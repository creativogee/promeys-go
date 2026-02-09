package audit

import (
	"encoding/json"
	"time"
)

// Operation represents the type of database operation.
type Operation string

const (
	OperationInsert Operation = "INSERT"
	OperationUpdate Operation = "UPDATE"
	OperationDelete Operation = "DELETE"
)

// Action represents an application-level audit action.
type Action string

const (
	// Authentication actions
	ActionLoginSuccess   Action = "LOGIN_SUCCESS"
	ActionLoginFailed    Action = "LOGIN_FAILED"
	ActionLogout         Action = "LOGOUT"
	ActionTokenRefresh   Action = "TOKEN_REFRESH"
	ActionPasswordChange Action = "PASSWORD_CHANGE"
	ActionPasswordReset  Action = "PASSWORD_RESET"
	ActionPinChange      Action = "PIN_CHANGE"

	// Account actions
	ActionAccountCreated  Action = "ACCOUNT_CREATED"
	ActionAccountUpdated  Action = "ACCOUNT_UPDATED"
	ActionAccountFrozen   Action = "ACCOUNT_FROZEN"
	ActionAccountUnfrozen Action = "ACCOUNT_UNFROZEN"
	ActionAccountClosed   Action = "ACCOUNT_CLOSED"

	// Financial actions
	ActionTransactionInitiated Action = "TRANSACTION_INITIATED"
	ActionTransactionCompleted Action = "TRANSACTION_COMPLETED"
	ActionTransactionFailed    Action = "TRANSACTION_FAILED"
	ActionTransactionReversed  Action = "TRANSACTION_REVERSED"
	ActionLienPlaced           Action = "LIEN_PLACED"
	ActionLienReleased         Action = "LIEN_RELEASED"

	// Admin actions
	ActionAdminUserCreated   Action = "ADMIN_USER_CREATED"
	ActionAdminUserUpdated   Action = "ADMIN_USER_UPDATED"
	ActionAdminUserDeleted   Action = "ADMIN_USER_DELETED"
	ActionRoleAssigned       Action = "ROLE_ASSIGNED"
	ActionPermissionChanged  Action = "PERMISSION_CHANGED"
	ActionSettingChanged     Action = "SETTING_CHANGED"
	ActionPostingRuleChanged Action = "POSTING_RULE_CHANGED"

	// Security actions
	ActionSuspiciousActivity Action = "SUSPICIOUS_ACTIVITY"
	ActionRateLimitExceeded  Action = "RATE_LIMIT_EXCEEDED"
	ActionUnauthorizedAccess Action = "UNAUTHORIZED_ACCESS"

	// KYC actions
	ActionKYCSubmitted Action = "KYC_SUBMITTED"
	ActionKYCVerified  Action = "KYC_VERIFIED"
	ActionKYCRejected  Action = "KYC_REJECTED"
)

// Severity represents the severity level of an audit event.
type Severity string

const (
	SeverityInfo     Severity = "INFO"
	SeverityWarning  Severity = "WARNING"
	SeverityCritical Severity = "CRITICAL"
)

// DatabaseAuditLog represents an entry from the database audit_log table.
// This is populated automatically by database triggers.
type DatabaseAuditLog struct {
	ID              int64           `json:"id"`
	TableName       string          `json:"table_name"`
	Operation       Operation       `json:"operation"`
	RecordID        *string         `json:"record_id,omitempty"`
	OldData         json.RawMessage `json:"old_data,omitempty"`
	NewData         json.RawMessage `json:"new_data,omitempty"`
	ChangedFields   json.RawMessage `json:"changed_fields,omitempty"`
	UserName        *string         `json:"user_name,omitempty"`
	ApplicationName *string         `json:"application_name,omitempty"`
	ClientIP        *string         `json:"client_ip,omitempty"`
	Checksum        *string         `json:"checksum,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

// AppAuditLog represents an application-level audit log entry.
// This is created by the application for non-database events.
type AppAuditLog struct {
	ID          int64           `json:"id"`
	Action      Action          `json:"action"`
	Severity    Severity        `json:"severity"`
	ActorID     *string         `json:"actor_id,omitempty"`    // Who performed the action
	ActorType   *string         `json:"actor_type,omitempty"`  // customer, business, admin, system
	TargetID    *string         `json:"target_id,omitempty"`   // Who/what was affected
	TargetType  *string         `json:"target_type,omitempty"` // customer, business, transaction, etc.
	Description string          `json:"description"`
	IPAddress   *string         `json:"ip_address,omitempty"`
	UserAgent   *string         `json:"user_agent,omitempty"`
	RequestID   *string         `json:"request_id,omitempty"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

// CreateAppAuditParams contains parameters for creating an application audit log.
type CreateAppAuditParams struct {
	Action      Action         `json:"action" validate:"required"`
	Severity    Severity       `json:"severity"`
	ActorID     *string        `json:"actor_id,omitempty"`
	ActorType   *string        `json:"actor_type,omitempty"`
	TargetID    *string        `json:"target_id,omitempty"`
	TargetType  *string        `json:"target_type,omitempty"`
	Description string         `json:"description" validate:"required"`
	IPAddress   *string        `json:"ip_address,omitempty"`
	UserAgent   *string        `json:"user_agent,omitempty"`
	RequestID   *string        `json:"request_id,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

// ConsoleAuditEnvelope represents a full audit envelope from the console (maker-checker).
type ConsoleAuditEnvelope struct {
	Timestamp   time.Time       `json:"timestamp"`
	ActionID    string          `json:"action_id"`           // From policy registry
	Module      string          `json:"module"`              // banking/operations/admin/engineering/compliance/risk
	Actor       ConsoleActor    `json:"actor"`
	Target      ConsoleTarget   `json:"target"`
	Before      json.RawMessage `json:"before,omitempty"`    // State before action
	After       json.RawMessage `json:"after,omitempty"`     // State after action
	Reason      ConsoleReason   `json:"reason"`
	Context     ConsoleContext  `json:"context"`
	RequestID   string          `json:"request_id"`            // Console request ID
	ActionRequestID *string     `json:"action_request_id,omitempty"` // If part of maker-checker
}

// ConsoleActor represents the actor in a console audit envelope.
type ConsoleActor struct {
	ID       string   `json:"id"`
	Email    string   `json:"email"`
	Type     string   `json:"type"`    // admin/customer/business/system
	Roles    []string `json:"roles"`
}

// ConsoleTarget represents the target in a console audit envelope.
type ConsoleTarget struct {
	Type string  `json:"type"`     // lien/wallet/customer/transaction/etc
	ID   *string `json:"id,omitempty"`
}

// ConsoleReason represents the reason in a console audit envelope.
type ConsoleReason struct {
	Code    string `json:"code"`
	Text    string `json:"text"`
}

// ConsoleContext represents the context in a console audit envelope.
type ConsoleContext struct {
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
	SessionID string `json:"session_id"`
}

// CreateConsoleAuditParams contains parameters for creating a console audit log.
type CreateConsoleAuditParams struct {
	ActionID        string          `json:"action_id" validate:"required"`
	Module          string          `json:"module" validate:"required"`
	ActorID         string          `json:"actor_id" validate:"required"`
	ActorEmail      string          `json:"actor_email" validate:"required,email"`
	ActorType       string          `json:"actor_type" validate:"required"`
	ActorRoles      []string        `json:"actor_roles"`
	TargetType      string          `json:"target_type" validate:"required"`
	TargetID        *string         `json:"target_id,omitempty"`
	BeforeState     json.RawMessage `json:"before_state,omitempty"`
	AfterState      json.RawMessage `json:"after_state,omitempty"`
	ReasonCode      string          `json:"reason_code" validate:"required"`
	ReasonText      string          `json:"reason_text" validate:"required"`
	IPAddress       string          `json:"ip_address" validate:"required"`
	UserAgent       string          `json:"user_agent"`
	SessionID       string          `json:"session_id"`
	RequestID       string          `json:"request_id" validate:"required"`
	ActionRequestID *string         `json:"action_request_id,omitempty"`
}

// DatabaseAuditFilter contains filters for listing database audit logs.
type DatabaseAuditFilter struct {
	TableName *string    `json:"table_name,omitempty"`
	Operation *Operation `json:"operation,omitempty"`
	RecordID  *string    `json:"record_id,omitempty"`
	FromDate  *time.Time `json:"from_date,omitempty"`
	ToDate    *time.Time `json:"to_date,omitempty"`
	Page      int        `json:"page"`
	PerPage   int        `json:"per_page"`
}

// DefaultDatabaseAuditFilter returns a filter with default pagination values.
func DefaultDatabaseAuditFilter() DatabaseAuditFilter {
	return DatabaseAuditFilter{
		Page:    1,
		PerPage: 50,
	}
}

// Offset returns the pagination offset.
func (f DatabaseAuditFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f DatabaseAuditFilter) Limit() int {
	if f.PerPage <= 0 {
		return 50
	}
	if f.PerPage > 200 {
		return 200
	}
	return f.PerPage
}

// AppAuditFilter contains filters for listing application audit logs.
type AppAuditFilter struct {
	Action     *Action    `json:"action,omitempty"`
	Severity   *Severity  `json:"severity,omitempty"`
	ActorID    *string    `json:"actor_id,omitempty"`
	ActorType  *string    `json:"actor_type,omitempty"`
	TargetID   *string    `json:"target_id,omitempty"`
	TargetType *string    `json:"target_type,omitempty"`
	FromDate   *time.Time `json:"from_date,omitempty"`
	ToDate     *time.Time `json:"to_date,omitempty"`
	Page       int        `json:"page"`
	PerPage    int        `json:"per_page"`
}

// DefaultAppAuditFilter returns a filter with default pagination values.
func DefaultAppAuditFilter() AppAuditFilter {
	return AppAuditFilter{
		Page:    1,
		PerPage: 50,
	}
}

// Offset returns the pagination offset.
func (f AppAuditFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f AppAuditFilter) Limit() int {
	if f.PerPage <= 0 {
		return 50
	}
	if f.PerPage > 200 {
		return 200
	}
	return f.PerPage
}
