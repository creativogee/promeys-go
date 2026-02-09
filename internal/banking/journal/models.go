package journal

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// Status represents the status of a journal entry.
type Status string

const (
	StatusPosted   Status = "posted"
	StatusReversed Status = "reversed"
	StatusPending  Status = "pending"
)

// Entry represents a journal entry.
type Entry struct {
	ID                 int64            `json:"id"`
	EntryNumber        string           `json:"entry_number"`
	Reference          string           `json:"reference"`
	EntryDate          time.Time        `json:"entry_date"`
	PostingDate        time.Time        `json:"posting_date"`
	ValueDate          time.Time        `json:"value_date"`
	TransactionType    string           `json:"transaction_type"`
	SourceSystem       string           `json:"source_system"`
	Narration          string           `json:"narration"`
	TotalDebitAmount   decimal.Decimal  `json:"total_debit_amount"`
	TotalCreditAmount  decimal.Decimal  `json:"total_credit_amount"`
	Country            string           `json:"country"`
	Currency           string           `json:"currency"`
	ExchangeRate       *decimal.Decimal `json:"exchange_rate,omitempty"`
	Status             Status           `json:"status"`
	IsReversal         bool             `json:"is_reversal"`
	ReversedEntryID    *int64           `json:"reversed_entry_id,omitempty"`
	ReversalReason     *string          `json:"reversal_reason,omitempty"`
	PostedBy           string           `json:"posted_by"`
	ApprovedBy         *string          `json:"approved_by,omitempty"`
	ApprovedAt         *time.Time       `json:"approved_at,omitempty"`
	PostingRuleID      *int64           `json:"posting_rule_id,omitempty"`
	PostingRuleVersion *int             `json:"posting_rule_version,omitempty"`
	Metadata           json.RawMessage  `json:"metadata,omitempty"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
	Lines              []Line           `json:"lines,omitempty"`
}

// Line represents a journal entry line.
type Line struct {
	ID                  int64            `json:"id"`
	JournalEntryID      int64            `json:"journal_entry_id"`
	LineNumber          int              `json:"line_number"`
	AccountCode         string           `json:"account_code"`
	DebitAmount         decimal.Decimal  `json:"debit_amount"`
	CreditAmount        decimal.Decimal  `json:"credit_amount"`
	BalanceAfterPosting *decimal.Decimal `json:"balance_after_posting,omitempty"`
	CustomerID          *string          `json:"customer_id,omitempty"`
	BusinessID          *string          `json:"business_id,omitempty"`
	Country             string           `json:"country"`
	Currency            string           `json:"currency"`
	ExchangeRate        *decimal.Decimal `json:"exchange_rate,omitempty"`
	LineNarration       *string          `json:"line_narration,omitempty"`
	CostCenter          *string          `json:"cost_center,omitempty"`
	Metadata            json.RawMessage  `json:"metadata,omitempty"`
	CreatedAt           time.Time        `json:"created_at"`
}

// PostParams contains parameters for posting a journal entry.
type PostParams struct {
	Reference          string         `json:"reference" validate:"required"`
	TransactionType    string         `json:"transaction_type" validate:"required"`
	Narration          string         `json:"narration" validate:"required"`
	Lines              []LineParams   `json:"lines" validate:"required,min=2,dive"`
	PostedBy           string         `json:"posted_by" validate:"required"`
	PostingRuleID      *int64         `json:"posting_rule_id,omitempty"`
	PostingRuleVersion *int           `json:"posting_rule_version,omitempty"`
	Metadata           map[string]any `json:"metadata,omitempty"`
}

// LineParams contains parameters for a journal entry line.
type LineParams struct {
	LineNumber    int             `json:"line_number" validate:"required,min=1"`
	AccountCode   string          `json:"account_code" validate:"required"`
	DebitAmount   decimal.Decimal `json:"debit_amount"`
	CreditAmount  decimal.Decimal `json:"credit_amount"`
	CustomerID    *string         `json:"customer_id,omitempty"`
	BusinessID    *string         `json:"business_id,omitempty"`
	LedgerTargets []string        `json:"ledger_targets,omitempty"` // ["customer_wallet", "business_wallet", "fee", "customer_pocket"]
	Country       *string         `json:"country,omitempty"`
	Currency      *string         `json:"currency,omitempty"`
	LineNarration *string         `json:"line_narration,omitempty"`
	Metadata      map[string]any  `json:"metadata,omitempty"`
}

// PostResult contains the result of posting a journal entry.
type PostResult struct {
	Success        bool            `json:"success"`
	JournalEntryID *int64          `json:"journal_entry_id,omitempty"`
	EntryNumber    *string         `json:"entry_number,omitempty"`
	TotalDebits    decimal.Decimal `json:"total_debits"`
	TotalCredits   decimal.Decimal `json:"total_credits"`
	PostedAt       *time.Time      `json:"posted_at,omitempty"`
	Error          *string         `json:"error,omitempty"`
}

// ReverseParams contains parameters for reversing a journal entry.
type ReverseParams struct {
	EntryID   int64   `json:"entry_id" validate:"required"`
	Reason    string  `json:"reason" validate:"required"`
	PostedBy  string  `json:"posted_by" validate:"required"`
	Reference *string `json:"reference,omitempty"` // optional override; default = original.reference + "-REV"
}

// ReverseResult contains the result of reversing a journal entry.
type ReverseResult struct {
	OriginalEntryID int64       `json:"original_entry_id"`
	Reversal        *PostResult `json:"reversal"`
}

// Filter contains filters for listing journal entries.
type Filter struct {
	Reference       *string    `json:"reference,omitempty"`
	TransactionType *string    `json:"transaction_type,omitempty"`
	Status          *Status    `json:"status,omitempty"`
	FromDate        *time.Time `json:"from_date,omitempty"`
	ToDate          *time.Time `json:"to_date,omitempty"`
	CustomerID      *string    `json:"customer_id,omitempty"`
	BusinessID      *string    `json:"business_id,omitempty"`
	Page            int        `json:"page"`
	PerPage         int        `json:"per_page"`
}

// TraceResult represents the trace of a journal entry through the system.
type TraceResult struct {
	JournalEntry       Entry              `json:"journal_entry"`
	GeneralLedgerImpact []GLImpact        `json:"general_ledger_impact"`
	WalletLedgerEntries []WalletLedgerEntry `json:"wallet_ledger_entries"`
	Transactions       []TransactionLink  `json:"transactions"`
	ReversalChain      []ReversalInfo     `json:"reversal_chain,omitempty"`
}

// GLImpact represents the impact on the General Ledger.
type GLImpact struct {
	AccountCode   string          `json:"account_code"`
	AccountName   string          `json:"account_name"`
	AccountType   string          `json:"account_type"`
	DebitAmount   decimal.Decimal `json:"debit_amount"`
	CreditAmount  decimal.Decimal `json:"credit_amount"`
	BalanceBefore decimal.Decimal `json:"balance_before"`
	BalanceAfter  decimal.Decimal `json:"balance_after"`
}

// WalletLedgerEntry represents a wallet ledger entry related to this journal entry.
type WalletLedgerEntry struct {
	ID              int64           `json:"id"`
	WalletID        int64           `json:"wallet_id"`
	OwnerID         string          `json:"owner_id"`
	OwnerType       string          `json:"owner_type"`
	Currency        string          `json:"currency"`
	TransactionDate time.Time       `json:"transaction_date"`
	TransactionType string          `json:"transaction_type"`
	DebitAmount     decimal.Decimal `json:"debit_amount"`
	CreditAmount    decimal.Decimal `json:"credit_amount"`
	BalanceBefore   decimal.Decimal `json:"balance_before"`
	BalanceAfter    decimal.Decimal `json:"balance_after"`
	JournalLineID   int64           `json:"journal_entry_line_id"`
	Reference       string          `json:"reference"`
}

// TransactionLink represents a transaction related to this journal entry.
type TransactionLink struct {
	TransactionID   string          `json:"transaction_id"`
	TransactionType string          `json:"transaction_type"`
	CustomerID      *string         `json:"customer_id,omitempty"`
	BusinessID      *string         `json:"business_id,omitempty"`
	Amount          decimal.Decimal `json:"amount"`
	Currency        string          `json:"currency"`
	Status          string          `json:"status"`
	CreatedAt       time.Time       `json:"created_at"`
}

// ReversalInfo represents information about a reversal.
type ReversalInfo struct {
	EntryID         int64     `json:"entry_id"`
	EntryNumber     string    `json:"entry_number"`
	IsReversal      bool      `json:"is_reversal"`
	ReversedEntryID *int64    `json:"reversed_entry_id,omitempty"`
	ReversalReason  *string   `json:"reversal_reason,omitempty"`
	PostedAt        time.Time `json:"posted_at"`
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
