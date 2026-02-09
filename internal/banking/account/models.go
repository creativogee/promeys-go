package account

import (
	"time"
)

// AccountType represents the type of GL account.
type AccountType string

const (
	AccountTypeAsset     AccountType = "asset"
	AccountTypeLiability AccountType = "liability"
	AccountTypeEquity    AccountType = "equity"
	AccountTypeRevenue   AccountType = "revenue"
	AccountTypeExpense   AccountType = "expense"
)

// NormalBalance represents the normal balance side of an account.
type NormalBalance string

const (
	NormalBalanceDebit  NormalBalance = "debit"
	NormalBalanceCredit NormalBalance = "credit"
)

// Account represents a chart of accounts entry (GL code).
type Account struct {
	ID                      int64         `json:"id"`
	AccountCode             string        `json:"account_code"`
	AccountName             string        `json:"account_name"`
	AccountNameAr           *string       `json:"account_name_ar,omitempty"`
	AccountType             AccountType   `json:"account_type"`
	AccountClass            string        `json:"account_class"`
	Level1                  string        `json:"level_1"`
	Level2                  *string       `json:"level_2,omitempty"`
	Level3                  *string       `json:"level_3,omitempty"`
	Level4                  *string       `json:"level_4,omitempty"`
	Level5                  *string       `json:"level_5,omitempty"`
	ParentAccountCode       *string       `json:"parent_account_code,omitempty"`
	NormalBalance           NormalBalance `json:"normal_balance"`
	IsControlAccount        bool          `json:"is_control_account"`
	IsSuspenseAccount       bool          `json:"is_suspense_account"`
	Currency                string        `json:"currency"`
	AllowsManualEntry       bool          `json:"allows_manual_entry"`
	RequiresSubLedger       bool          `json:"requires_sub_ledger"`
	IsActive                bool          `json:"is_active"`
	IsSystemAccount         bool          `json:"is_system_account"`
	Description             *string       `json:"description,omitempty"`
	ReconciliationFrequency *string       `json:"reconciliation_frequency,omitempty"`
	IFRSClassification      *string       `json:"ifrs_classification,omitempty"`
	IsCurrent               *bool         `json:"is_current,omitempty"`
	StatementSection        *string       `json:"statement_section,omitempty"`
	DisplayOrder            int           `json:"display_order"`
	CreatedBy               *string       `json:"created_by,omitempty"`
	UpdatedBy               *string       `json:"updated_by,omitempty"`
	CreatedAt               time.Time     `json:"created_at"`
	UpdatedAt               time.Time     `json:"updated_at"`
}

// CreateParams contains parameters for creating a chart of accounts entry.
type CreateParams struct {
	AccountCode             string        `json:"account_code" validate:"required"`
	AccountName             string        `json:"account_name" validate:"required"`
	AccountNameAr           *string       `json:"account_name_ar,omitempty"`
	AccountType             AccountType   `json:"account_type" validate:"required,oneof=asset liability equity revenue expense"`
	AccountClass            string        `json:"account_class" validate:"required,oneof=1 2 3 4 5 6 7 8 9"`
	Level1                  string        `json:"level_1" validate:"required"`
	Level2                  *string       `json:"level_2,omitempty"`
	Level3                  *string       `json:"level_3,omitempty"`
	Level4                  *string       `json:"level_4,omitempty"`
	Level5                  *string       `json:"level_5,omitempty"`
	ParentAccountCode       *string       `json:"parent_account_code,omitempty"`
	NormalBalance           NormalBalance `json:"normal_balance" validate:"required,oneof=debit credit"`
	IsControlAccount        bool          `json:"is_control_account"`
	IsSuspenseAccount       bool          `json:"is_suspense_account"`
	Currency                string        `json:"currency" validate:"required,len=3"`
	AllowsManualEntry       bool          `json:"allows_manual_entry"`
	RequiresSubLedger       bool          `json:"requires_sub_ledger"`
	Description             *string       `json:"description,omitempty"`
	ReconciliationFrequency *string       `json:"reconciliation_frequency,omitempty"`
	IFRSClassification      *string       `json:"ifrs_classification,omitempty"`
	IsCurrent               *bool         `json:"is_current,omitempty"`
	StatementSection        *string       `json:"statement_section,omitempty"`
	DisplayOrder            int           `json:"display_order"`
	CreatedBy               *string       `json:"created_by,omitempty"`
}

// UpdateParams contains parameters for updating a chart of accounts entry.
type UpdateParams struct {
	AccountName             *string        `json:"account_name,omitempty"`
	AccountNameAr           *string        `json:"account_name_ar,omitempty"`
	NormalBalance           *NormalBalance `json:"normal_balance,omitempty" validate:"omitempty,oneof=debit credit"`
	IsControlAccount        *bool          `json:"is_control_account,omitempty"`
	IsSuspenseAccount       *bool          `json:"is_suspense_account,omitempty"`
	AllowsManualEntry       *bool          `json:"allows_manual_entry,omitempty"`
	RequiresSubLedger       *bool          `json:"requires_sub_ledger,omitempty"`
	IsActive                *bool          `json:"is_active,omitempty"`
	Description             *string        `json:"description,omitempty"`
	ReconciliationFrequency *string        `json:"reconciliation_frequency,omitempty"`
	IFRSClassification      *string        `json:"ifrs_classification,omitempty"`
	IsCurrent               *bool          `json:"is_current,omitempty"`
	StatementSection        *string        `json:"statement_section,omitempty"`
	DisplayOrder            *int           `json:"display_order,omitempty"`
	UpdatedBy               *string        `json:"updated_by,omitempty"`
}

// Filter contains filters for listing chart of accounts entries.
type Filter struct {
	AccountType      *AccountType `json:"account_type,omitempty"`
	AccountClass     *string      `json:"account_class,omitempty"`
	IsActive         *bool        `json:"is_active,omitempty"`
	IsControlAccount *bool        `json:"is_control_account,omitempty"`
	IsSystemAccount  *bool        `json:"is_system_account,omitempty"`
	Currency         *string      `json:"currency,omitempty"`
	ParentCode       *string      `json:"parent_code,omitempty"`
	Search           *string      `json:"search,omitempty"` // Searches account_code, account_name
	Page             int          `json:"page"`
	PerPage          int          `json:"per_page"`
}

// DefaultFilter returns a filter with default pagination values.
func DefaultFilter() Filter {
	return Filter{
		Page:    1,
		PerPage: 50,
	}
}

// Offset returns the pagination offset.
func (f Filter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f Filter) Limit() int {
	if f.PerPage <= 0 {
		return 50
	}
	if f.PerPage > 200 {
		return 200
	}
	return f.PerPage
}

// GetNormalBalance returns the normal balance based on account type.
func GetNormalBalance(accountType AccountType) NormalBalance {
	switch accountType {
	case AccountTypeAsset, AccountTypeExpense:
		return NormalBalanceDebit
	case AccountTypeLiability, AccountTypeEquity, AccountTypeRevenue:
		return NormalBalanceCredit
	default:
		return NormalBalanceDebit
	}
}
