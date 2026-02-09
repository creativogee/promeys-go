package ledger

import (
	"time"

	"github.com/shopspring/decimal"
)

// GeneralLedgerEntry represents a General Ledger entry.
type GeneralLedgerEntry struct {
	ID                         int64            `json:"id"`
	AccountCode                string           `json:"account_code"`
	AccountName                string           `json:"account_name"`
	Country                    string           `json:"country"`
	Currency                   string           `json:"currency"`
	ExchangeRate               *decimal.Decimal `json:"exchange_rate,omitempty"`
	AccountType                string           `json:"account_type"`
	AccountClass               string           `json:"account_class"`
	NormalBalance              string           `json:"normal_balance"`
	DebitBalance               decimal.Decimal  `json:"debit_balance"`
	CreditBalance              decimal.Decimal  `json:"credit_balance"`
	NetBalance                 decimal.Decimal  `json:"net_balance"`
	TransactionCount           int              `json:"transaction_count"`
	LastJournalEntryID         *int64           `json:"last_journal_entry_id,omitempty"`
	LastJournalEntryLineID     *int64           `json:"last_journal_entry_line_id,omitempty"`
	LastUpdatedAt              *time.Time       `json:"last_updated_at,omitempty"`
	OpeningBalanceCurrentMonth decimal.Decimal  `json:"opening_balance_current_month"`
	OpeningBalanceCurrentYear  decimal.Decimal  `json:"opening_balance_current_year"`
}

// TrialBalanceEntry represents a single entry in a trial balance.
type TrialBalanceEntry struct {
	AccountCode   string          `json:"account_code"`
	AccountName   string          `json:"account_name"`
	AccountType   string          `json:"account_type"`
	AccountClass  string          `json:"account_class"`
	NormalBalance string          `json:"normal_balance"`
	DebitBalance  decimal.Decimal `json:"debit_balance"`
	CreditBalance decimal.Decimal `json:"credit_balance"`
	NetBalance    decimal.Decimal `json:"net_balance"`
}

// TrialBalance represents a trial balance report.
type TrialBalance struct {
	Entries      []TrialBalanceEntry `json:"entries"`
	TotalDebits  decimal.Decimal     `json:"total_debits"`
	TotalCredits decimal.Decimal     `json:"total_credits"`
	IsBalanced   bool                `json:"is_balanced"`
	Timestamp    time.Time           `json:"timestamp"`
	Currency     string              `json:"currency"`
	Country      string              `json:"country"`
}

// BalanceSheet represents a balance sheet report.
type BalanceSheet struct {
	Assets           []BalanceSheetSection `json:"assets"`
	Liabilities      []BalanceSheetSection `json:"liabilities"`
	Equity           []BalanceSheetSection `json:"equity"`
	TotalAssets      decimal.Decimal       `json:"total_assets"`
	TotalLiabilities decimal.Decimal       `json:"total_liabilities"`
	TotalEquity      decimal.Decimal       `json:"total_equity"`
	IsBalanced       bool                  `json:"is_balanced"`
	Timestamp        time.Time             `json:"timestamp"`
	Currency         string                `json:"currency"`
}

// BalanceSheetSection represents a section in a balance sheet.
type BalanceSheetSection struct {
	AccountCode string          `json:"account_code"`
	AccountName string          `json:"account_name"`
	Balance     decimal.Decimal `json:"balance"`
}

// IncomeStatement represents an income statement report.
type IncomeStatement struct {
	Revenue       []IncomeStatementLine `json:"revenue"`
	Expenses      []IncomeStatementLine `json:"expenses"`
	TotalRevenue  decimal.Decimal       `json:"total_revenue"`
	TotalExpenses decimal.Decimal       `json:"total_expenses"`
	NetIncome     decimal.Decimal       `json:"net_income"`
	Timestamp     time.Time             `json:"timestamp"`
	Currency      string                `json:"currency"`
	PeriodStart   time.Time             `json:"period_start"`
	PeriodEnd     time.Time             `json:"period_end"`
}

// IncomeStatementLine represents a line in an income statement.
type IncomeStatementLine struct {
	AccountCode string          `json:"account_code"`
	AccountName string          `json:"account_name"`
	Amount      decimal.Decimal `json:"amount"`
}

// GLFilter contains filters for listing GL entries.
type GLFilter struct {
	AccountCode  *string `json:"account_code,omitempty"`
	AccountType  *string `json:"account_type,omitempty"`
	AccountClass *string `json:"account_class,omitempty"`
	Currency     *string `json:"currency,omitempty"`
	Country      *string `json:"country,omitempty"`
	Page         int     `json:"page"`
	PerPage      int     `json:"per_page"`
}

// DefaultGLFilter returns a filter with default pagination values.
func DefaultGLFilter() GLFilter {
	return GLFilter{
		Page:    1,
		PerPage: 50,
	}
}

// Offset returns the pagination offset.
func (f GLFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f GLFilter) Limit() int {
	if f.PerPage <= 0 {
		return 50
	}
	if f.PerPage > 200 {
		return 200
	}
	return f.PerPage
}
