package pocket

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// Status represents the status of a pocket.
type Status string

const (
	StatusActive  Status = "active"
	StatusClosed  Status = "closed"
	StatusDeleted Status = "deleted"
)

// TransactionType represents the type of pocket transaction.
type TransactionType string

const (
	TransactionTypeManualFunding    TransactionType = "manual_funding"
	TransactionTypeManualWithdrawal TransactionType = "manual_withdrawal"
	TransactionTypeScheduleFunding  TransactionType = "schedule_funding"
	TransactionTypePocketClosure    TransactionType = "pocket_closure"
)

// Pocket represents a customer savings pocket.
type Pocket struct {
	ID          int64      `json:"id"`
	CustomerID  string     `json:"customer_id"`
	PocketName  string     `json:"pocket_name"`
	Currency    string     `json:"currency"`
	Status      Status     `json:"status"`
	Description *string    `json:"description,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
}

// Balance represents a pocket's balance information.
type Balance struct {
	PocketID   int64           `json:"pocket_id"`
	PocketName string          `json:"pocket_name"`
	Currency   string          `json:"currency"`
	Balance    decimal.Decimal `json:"balance"`
}

// LedgerEntry represents a pocket ledger entry.
type LedgerEntry struct {
	ID                 int64           `json:"id"`
	CustomerPocketID   int64           `json:"customer_pocket_id"`
	TransactionType    TransactionType `json:"transaction_type"`
	DebitAmount        decimal.Decimal `json:"debit_amount"`
	CreditAmount       decimal.Decimal `json:"credit_amount"`
	BalanceBefore      decimal.Decimal `json:"balance_before"`
	BalanceAfter       decimal.Decimal `json:"balance_after"`
	Reference          string          `json:"reference"`
	TransactionDate    time.Time       `json:"transaction_date"`
	JournalEntryID     *int64          `json:"journal_entry_id,omitempty"`
	JournalEntryLineID *int64          `json:"journal_entry_line_id,omitempty"`
	ScheduleID         *int64          `json:"schedule_id,omitempty"`
	Narration          *string         `json:"narration,omitempty"`
	Metadata           json.RawMessage `json:"metadata,omitempty"`
	CreatedAt          time.Time       `json:"created_at"`
}

// CreateParams contains parameters for creating a pocket.
type CreateParams struct {
	CustomerID  string  `json:"customer_id" validate:"required"`
	PocketName  string  `json:"pocket_name" validate:"required"`
	Currency    string  `json:"currency" validate:"required,len=3"`
	Description *string `json:"description,omitempty"`
}

// UpdateParams contains parameters for updating a pocket.
type UpdateParams struct {
	PocketName  *string `json:"pocket_name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// FundParams contains parameters for funding a pocket.
type FundParams struct {
	Amount    decimal.Decimal `json:"amount" validate:"required"`
	Narration *string         `json:"narration,omitempty"`
}

// WithdrawParams contains parameters for withdrawing from a pocket.
type WithdrawParams struct {
	Amount    decimal.Decimal `json:"amount" validate:"required"`
	Narration *string         `json:"narration,omitempty"`
}

// FundPocketResult is returned after a successful pocket fund (for notifications and callers).
type FundPocketResult struct {
	Reference          string
	JournalEntryID     int64
	PocketID           int64
	CustomerID         string
	PocketName         string
	Currency           string
	Amount             decimal.Decimal
	Narration          *string
	PocketBalanceAfter decimal.Decimal
	WalletBalanceAfter decimal.Decimal
}

// WithdrawPocketResult is returned after a successful pocket withdrawal.
type WithdrawPocketResult struct {
	Reference          string
	JournalEntryID     int64
	PocketID           int64
	CustomerID         string
	PocketName         string
	Currency           string
	Amount             decimal.Decimal
	Narration          *string
	PocketBalanceAfter decimal.Decimal
	WalletBalanceAfter decimal.Decimal
}

// Filter contains filters for listing pockets.
type Filter struct {
	CustomerID *string `json:"customer_id,omitempty"`
	Status     *Status `json:"status,omitempty"`
	Currency   *string `json:"currency,omitempty"`
	Page       int     `json:"page"`
	PerPage    int     `json:"per_page"`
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

// LedgerFilter contains filters for listing pocket ledger entries.
type LedgerFilter struct {
	TransactionType *TransactionType `json:"transaction_type,omitempty"`
	FromDate        *time.Time       `json:"from_date,omitempty"`
	ToDate          *time.Time       `json:"to_date,omitempty"`
	Page            int              `json:"page"`
	PerPage         int              `json:"per_page"`
}

// DefaultLedgerFilter returns a filter with default pagination values.
func DefaultLedgerFilter() LedgerFilter {
	return LedgerFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f LedgerFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f LedgerFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}
