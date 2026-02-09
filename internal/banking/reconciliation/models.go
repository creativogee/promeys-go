package reconciliation

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// SessionStatus represents the status of a reconciliation session.
type SessionStatus string

const (
	SessionStatusPending   SessionStatus = "pending"
	SessionStatusMatched   SessionStatus = "matched"
	SessionStatusUnmatched SessionStatus = "unmatched"
)

// ItemSource represents the source of a reconciliation item.
type ItemSource string

const (
	ItemSourceInternal ItemSource = "internal"
	ItemSourceExternal ItemSource = "external"
)

// ItemStatus represents the status of a reconciliation item.
type ItemStatus string

const (
	ItemStatusPending   ItemStatus = "pending"
	ItemStatusMatched   ItemStatus = "matched"
	ItemStatusException ItemStatus = "exception"
)

// ExceptionType represents the type of reconciliation exception.
type ExceptionType string

const (
	ExceptionTypeInTransit   ExceptionType = "in_transit"
	ExceptionTypeBankFee     ExceptionType = "bank_fee"
	ExceptionTypeDiscrepancy ExceptionType = "discrepancy"
)

// ExceptionItemStatus represents the status of an exception item.
type ExceptionItemStatus string

const (
	ExceptionStatusOpen     ExceptionItemStatus = "open"
	ExceptionStatusResolved ExceptionItemStatus = "resolved"
	ExceptionStatusAccepted ExceptionItemStatus = "accepted"
)

// ReconciliationSession represents a bank reconciliation session.
type ReconciliationSession struct {
	ID               int64           `json:"id"`
	SessionID        string          `json:"session_id"`
	SponsorID        int64           `json:"sponsor_id"`
	NostroAccountID  int64           `json:"nostro_account_id"`
	AccountCode      string          `json:"account_code"`
	PeriodStart      time.Time       `json:"period_start"`
	PeriodEnd        time.Time       `json:"period_end"`
	OpeningBalance   decimal.Decimal `json:"opening_balance"`
	ClosingBalance   decimal.Decimal `json:"closing_balance"`
	StatementBalance decimal.Decimal `json:"statement_balance"`
	TotalItems       int             `json:"total_items"`
	MatchedItems     int             `json:"matched_items"`
	UnmatchedItems   int             `json:"unmatched_items"`
	ExceptionItems   int             `json:"exception_items"`
	Status           SessionStatus   `json:"status"`
	Notes            *string         `json:"notes,omitempty"`
	Country          string          `json:"country"`
	Currency         string          `json:"currency"`
	ApprovedAt       *time.Time      `json:"approved_at,omitempty"`
	ApprovedBy       *string         `json:"approved_by,omitempty"`
	CompletedAt      *time.Time      `json:"completed_at,omitempty"`
	CompletedBy      *string         `json:"completed_by,omitempty"`
	Metadata         json.RawMessage `json:"metadata,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
	CreatedBy        string          `json:"created_by"`
}

// ReconciliationItem represents a single item in a reconciliation session.
type ReconciliationItem struct {
	ID                int64            `json:"id"`
	SessionID         int64            `json:"session_id"`
	Source            ItemSource       `json:"source"`
	TransactionDate   time.Time        `json:"transaction_date"`
	ValueDate         *time.Time       `json:"value_date,omitempty"`
	Reference         string           `json:"reference"`
	Description       *string          `json:"description,omitempty"`
	DebitAmount       decimal.Decimal  `json:"debit_amount"`
	CreditAmount      decimal.Decimal  `json:"credit_amount"`
	RunningBalance    *decimal.Decimal `json:"running_balance,omitempty"`
	Status            ItemStatus       `json:"status"`
	MatchedItemID     *int64           `json:"matched_item_id,omitempty"`
	MatchConfidence   *float64         `json:"match_confidence,omitempty"`
	ExceptionReason   *string          `json:"exception_reason,omitempty"`
	InternalReference *string          `json:"internal_reference,omitempty"`
	Metadata          json.RawMessage  `json:"metadata,omitempty"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`
}

// ReconciliationExceptionItem represents an exception found during reconciliation.
type ReconciliationExceptionItem struct {
	ID                     int64               `json:"id"`
	ReconciliationRecordID int64               `json:"reconciliation_record_id"`
	ExceptionType          ExceptionType       `json:"exception_type"`
	Reference              string              `json:"reference"`
	Description            *string             `json:"description,omitempty"`
	Amount                 decimal.Decimal     `json:"amount"`
	Country                string              `json:"country"`
	Currency               string              `json:"currency"`
	GLEntryID              *int64              `json:"gl_entry_id,omitempty"`
	SubledgerEntryID       *string             `json:"subledger_entry_id,omitempty"`
	ConsumerReference      *string             `json:"consumer_reference,omitempty"`
	ExceptionDate          time.Time           `json:"exception_date"`
	AgeDays                int                 `json:"age_days"`
	Status                 ExceptionItemStatus `json:"status"`
	ResolutionAction       *string             `json:"resolution_action,omitempty"`
	ResolutionNotes        *string             `json:"resolution_notes,omitempty"`
	ResolvedBy             *string             `json:"resolved_by,omitempty"`
	ResolvedAt             *time.Time          `json:"resolved_at,omitempty"`
	Metadata               json.RawMessage     `json:"metadata,omitempty"`
	CreatedAt              time.Time           `json:"created_at"`
	UpdatedAt              time.Time           `json:"updated_at"`
}

// MatchResult represents the result of a matching operation.
type MatchResult struct {
	InternalItemID int64   `json:"internal_item_id"`
	ExternalItemID int64   `json:"external_item_id"`
	Confidence     float64 `json:"confidence"`
	MatchType      string  `json:"match_type"` // "exact", "fuzzy"
}

// ReconciliationSummary provides summary statistics for a reconciliation session.
type ReconciliationSummary struct {
	TotalReconciliations int             `json:"total_reconciliations"`
	MatchedCount         int             `json:"matched_count"`
	UnmatchedCount       int             `json:"unmatched_count"`
	TotalDifference      decimal.Decimal `json:"total_difference"`
	TotalUnmatchedItems  int             `json:"total_unmatched_items"`
	TotalUnmatchedAmount decimal.Decimal `json:"total_unmatched_amount"`
	MatchRate            float64         `json:"match_rate"`
}

// CreateSessionParams contains parameters for creating a reconciliation session.
type CreateSessionParams struct {
	SponsorID       int64     `json:"sponsor_id" validate:"required"`
	NostroAccountID int64     `json:"nostro_account_id" validate:"required"`
	AccountCode     string    `json:"account_code" validate:"required"`
	PeriodStart     time.Time `json:"period_start" validate:"required"`
	PeriodEnd       time.Time `json:"period_end" validate:"required"`
	Country         string    `json:"country" validate:"required"`
	Currency        string    `json:"currency" validate:"required,len=3"`
	CreatedBy       string    `json:"created_by" validate:"required"`
}

// ImportStatementParams contains parameters for importing a bank statement.
type ImportStatementParams struct {
	SessionID  int64  `json:"session_id" validate:"required"`
	FileType   string `json:"file_type" validate:"required"` // csv, mt940, etc.
	FileData   []byte `json:"file_data" validate:"required"`
	ImportedBy string `json:"imported_by" validate:"required"`
}

// ManualMatchParams contains parameters for manually matching items.
type ManualMatchParams struct {
	InternalItemID int64  `json:"internal_item_id" validate:"required"`
	ExternalItemID int64  `json:"external_item_id" validate:"required"`
	MatchedBy      string `json:"matched_by" validate:"required"`
}

// ExceptionParams contains parameters for marking an item as exception.
type ExceptionParams struct {
	ItemID   int64  `json:"item_id" validate:"required"`
	Reason   string `json:"reason" validate:"required"`
	MarkedBy string `json:"marked_by" validate:"required"`
}

// SessionFilter contains filters for listing reconciliation sessions.
type SessionFilter struct {
	SponsorID       *int64         `json:"sponsor_id,omitempty"`
	NostroAccountID *int64         `json:"nostro_account_id,omitempty"`
	Status          *SessionStatus `json:"status,omitempty"`
	Currency        *string        `json:"currency,omitempty"`
	FromDate        *time.Time     `json:"from_date,omitempty"`
	ToDate          *time.Time     `json:"to_date,omitempty"`
	Page            int            `json:"page"`
	PerPage         int            `json:"per_page"`
}

// DefaultSessionFilter returns a filter with default pagination values.
func DefaultSessionFilter() SessionFilter {
	return SessionFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f SessionFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f SessionFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// ItemFilter contains filters for listing reconciliation items.
type ItemFilter struct {
	SessionID *int64      `json:"session_id,omitempty"`
	Source    *ItemSource `json:"source,omitempty"`
	Status    *ItemStatus `json:"status,omitempty"`
	Page      int         `json:"page"`
	PerPage   int         `json:"per_page"`
}

// DefaultItemFilter returns a filter with default pagination values.
func DefaultItemFilter() ItemFilter {
	return ItemFilter{
		Page:    1,
		PerPage: 50,
	}
}

// Offset returns the pagination offset.
func (f ItemFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f ItemFilter) Limit() int {
	if f.PerPage <= 0 {
		return 50
	}
	if f.PerPage > 500 {
		return 500
	}
	return f.PerPage
}
