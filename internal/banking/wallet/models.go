package wallet

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// WalletStatus represents the status of a wallet.
type WalletStatus string

const (
	WalletStatusActive WalletStatus = "active"
	WalletStatusFrozen WalletStatus = "frozen"
	WalletStatusClosed WalletStatus = "closed"
)

// WalletType represents the type of wallet owner.
type WalletType string

const (
	WalletTypeCustomer WalletType = "customer"
	WalletTypeBusiness WalletType = "business"
)

// Wallet represents a wallet entity.
type Wallet struct {
	ID        int64        `json:"id"`
	OwnerID   string       `json:"owner_id"`
	OwnerType WalletType   `json:"owner_type"`
	Currency  string       `json:"currency"`
	Status    WalletStatus `json:"status"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// WalletBalance represents wallet balance information.
// This matches the structure returned by get_customer_wallet_balances() / get_business_wallet_balances().
type WalletBalance struct {
	OwnerID                  string          `json:"owner_id"`
	Currency                 string          `json:"currency"`
	WalletID                 *int64          `json:"wallet_id,omitempty"`
	TotalBalance             decimal.Decimal `json:"total_balance"`
	TotalLiens               decimal.Decimal `json:"total_liens"`
	AvailableBalance         decimal.Decimal `json:"available_balance"`
	PendingLiens             decimal.Decimal `json:"pending_liens"`
	UnsettledBalance         decimal.Decimal `json:"unsettled_balance"`
	HasLiens                 bool            `json:"has_liens"`
	LastTransactionReference *string         `json:"last_transaction_reference,omitempty"`
	LastTransactionAt        *time.Time      `json:"last_transaction_at,omitempty"`
	LastJournalEntryID       *int64          `json:"last_journal_entry_id,omitempty"`
	LastPostedAt             *time.Time      `json:"last_posted_at,omitempty"`
}

// LedgerEntry represents a wallet ledger entry.
type LedgerEntry struct {
	ID              int64            `json:"id"`
	WalletID        int64            `json:"wallet_id"`
	OwnerID         string           `json:"owner_id"`
	Currency        string           `json:"currency"`
	TransactionDate time.Time        `json:"transaction_date"`
	TransactionType string           `json:"transaction_type"`
	DebitAmount     decimal.Decimal  `json:"debit_amount"`
	CreditAmount    decimal.Decimal  `json:"credit_amount"`
	BalanceBefore   decimal.Decimal  `json:"balance_before"`
	BalanceAfter    decimal.Decimal  `json:"balance_after"`
	Country         string           `json:"country"`
	ExchangeRate    *decimal.Decimal `json:"exchange_rate,omitempty"`
	JournalEntryID  int64            `json:"journal_entry_id"`
	JournalLineID   int64            `json:"journal_entry_line_id"`
	Reference       string           `json:"reference"`
	Narration       *string          `json:"narration,omitempty"`
	Metadata        json.RawMessage  `json:"metadata,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
}

// Lien represents a wallet lien (hold).
type Lien struct {
	ID                int64           `json:"id"`
	OwnerID           string          `json:"owner_id"`
	WalletID          int64           `json:"wallet_id"`
	LienReference     string          `json:"lien_reference"`
	Amount            decimal.Decimal `json:"amount"`
	Country           string          `json:"country"`
	Currency          string          `json:"currency"`
	Status            string          `json:"status"`
	Reason            string          `json:"reason"`
	Description       *string         `json:"description,omitempty"`
	PlacedBy          *string         `json:"placed_by,omitempty"`
	PlacedAt          *time.Time      `json:"placed_at,omitempty"`
	ReleasedBy        *string         `json:"released_by,omitempty"`
	ReleasedAt        *time.Time      `json:"released_at,omitempty"`
	ExpiresAt         *time.Time      `json:"expires_at,omitempty"`
	ConsumerReference *string         `json:"consumer_reference,omitempty"`
	Metadata          json.RawMessage `json:"metadata,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

// CreateParams contains parameters for creating a wallet.
type CreateParams struct {
	OwnerID  string `json:"owner_id" validate:"required"`
	Currency string `json:"currency" validate:"required,len=3"`
}

// PlaceLienParams contains parameters for placing a lien.
type PlaceLienParams struct {
	Amount            decimal.Decimal `json:"amount" validate:"required"`
	Reason            string          `json:"reason" validate:"required"`
	Currency          string          `json:"currency" validate:"required,len=3"`
	Description       *string         `json:"description,omitempty"`
	PlacedBy          *string         `json:"placed_by,omitempty"`
	ExpiresAt         *time.Time      `json:"expires_at,omitempty"`
	ConsumerReference *string         `json:"consumer_reference,omitempty"`
}

// LedgerFilter contains filters for listing ledger entries.
type LedgerFilter struct {
	TransactionType *string    `json:"transaction_type,omitempty"`
	FromDate        *time.Time `json:"from_date,omitempty"`
	ToDate          *time.Time `json:"to_date,omitempty"`
	Page            int        `json:"page"`
	PerPage         int        `json:"per_page"`
}

// GlobalLedgerFilter contains filters for listing all ledger entries (admin).
type GlobalLedgerFilter struct {
	OwnerType       *WalletType `json:"owner_type,omitempty"`
	OwnerID         *string     `json:"owner_id,omitempty"`
	Currency        *string     `json:"currency,omitempty"`
	TransactionType *string     `json:"transaction_type,omitempty"`
	FromDate        *time.Time  `json:"from_date,omitempty"`
	ToDate          *time.Time  `json:"to_date,omitempty"`
	Page            int         `json:"page"`
	PerPage         int         `json:"per_page"`
}

// DefaultGlobalLedgerFilter returns a filter with default pagination values.
func DefaultGlobalLedgerFilter() GlobalLedgerFilter {
	return GlobalLedgerFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f GlobalLedgerFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f GlobalLedgerFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// WalletFilter contains filters for listing wallets (admin).
type WalletFilter struct {
	OwnerType *WalletType `json:"owner_type,omitempty"`
	OwnerID   *string     `json:"owner_id,omitempty"`
	Currency  *string     `json:"currency,omitempty"`
	Status    *WalletStatus `json:"status,omitempty"`
	Page      int         `json:"page"`
	PerPage   int         `json:"per_page"`
}

func DefaultWalletFilter() WalletFilter {
	return WalletFilter{
		Page:    1,
		PerPage: 20,
	}
}

func (f WalletFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

func (f WalletFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// WalletDetail contains wallet with balance and metadata.
type WalletDetail struct {
	Wallet
	Balance      WalletBalance `json:"balance"`
	LienCount    int           `json:"lien_count"`
	LastActivity *time.Time    `json:"last_activity,omitempty"`
}

// TransactionFilter contains filters for listing wallet transactions.
type TransactionFilter struct {
	TransactionType *string    `json:"transaction_type,omitempty"`
	FromDate        *time.Time `json:"from_date,omitempty"`
	ToDate          *time.Time `json:"to_date,omitempty"`
	Page            int        `json:"page"`
	PerPage         int        `json:"per_page"`
}

func DefaultTransactionFilter() TransactionFilter {
	return TransactionFilter{
		Page:    1,
		PerPage: 20,
	}
}

func (f TransactionFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

func (f TransactionFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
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
