package posting

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"

	"github.com/promeys/promeys-go/internal/banking/journal"
)

// Rule represents a posting rule.
type Rule struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	TransactionType string     `json:"transaction_type"`
	Config          RuleConfig `json:"config"`
	IsActive        bool       `json:"is_active"`
	Description     *string    `json:"description,omitempty"`
	Version         int        `json:"version"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// RuleConfig represents the configuration for a posting rule.
type RuleConfig struct {
	Lines []RuleLineConfig `json:"lines"`
}

// RuleLineConfig represents a line configuration in a posting rule.
type RuleLineConfig struct {
	AccountCode   string   `json:"account_code"`
	DebitAmount   string   `json:"debit_amount,omitempty"`    // Template: "{{ amount }}"
	CreditAmount  string   `json:"credit_amount,omitempty"`   // Template: "{{ fee_amount }}"
	CustomerID    string   `json:"customer_id,omitempty"`     // Template: "{{ customer_id }}"
	BusinessID    string   `json:"business_id,omitempty"`     // Template: "{{ business_id }}"
	LedgerTargets []string `json:"ledger_targets,omitempty"`  // ["customer_wallet", "business_wallet", "fee"]
	LineNarration string   `json:"line_narration,omitempty"`  // Template or literal
	Condition     string   `json:"condition,omitempty"`       // Template: "{{ fee_amount > 0 }}"
	Detach        bool     `json:"detach,omitempty"`          // When true, this line spawns its own satellite transaction row
	SatelliteType string   `json:"satellite_type,omitempty"`  // Transaction type for the satellite row (required when Detach is true)
}

// RuleHistory represents a historical version of a posting rule.
type RuleHistory struct {
	ID              int64      `json:"id"`
	PostingRuleID   int64      `json:"posting_rule_id"`
	Name            string     `json:"name"`
	TransactionType string     `json:"transaction_type"`
	Config          RuleConfig `json:"config"`
	Description     *string    `json:"description,omitempty"`
	Version         int        `json:"version"`
	ChangedBy       *string    `json:"changed_by,omitempty"`
	ChangeReason    *string    `json:"change_reason,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// Context contains values for template evaluation.
type Context struct {
	Amount             decimal.Decimal `json:"amount"`
	FeeAmount          decimal.Decimal `json:"fee_amount"`
	RecipientFeeAmount decimal.Decimal `json:"recipient_fee_amount"`
	CustomerID         *string         `json:"customer_id,omitempty"`
	BusinessID         *string         `json:"business_id,omitempty"`
	RecipientID        *string         `json:"recipient_id,omitempty"`
	SponsorReference   *string         `json:"sponsor_reference,omitempty"`
	Narration          *string         `json:"narration,omitempty"`
	Currency           string          `json:"currency"`
	Country            string          `json:"country"`
	PocketID           *int64          `json:"pocket_id,omitempty"`
	Metadata           map[string]any  `json:"metadata,omitempty"`
}

// EntryLine represents a resolved posting entry line ready for journal posting.
type EntryLine struct {
	LineNumber    int             `json:"line_number"`
	AccountCode   string          `json:"account_code"`
	DebitAmount   decimal.Decimal `json:"debit_amount"`
	CreditAmount  decimal.Decimal `json:"credit_amount"`
	CustomerID    *string         `json:"customer_id,omitempty"`
	BusinessID    *string         `json:"business_id,omitempty"`
	LedgerTargets []string        `json:"ledger_targets,omitempty"`
	LineNarration *string         `json:"line_narration,omitempty"`
	Currency      *string         `json:"currency,omitempty"`
	Metadata      map[string]any  `json:"metadata,omitempty"`
	Detach        bool            `json:"detach,omitempty"`
	SatelliteType string          `json:"satellite_type,omitempty"` // Transaction type for the satellite row when Detach is true
}

// ToJournalLineParams converts a slice of EntryLine to journal.LineParams for posting.
func ToJournalLineParams(entryLines []EntryLine) []journal.LineParams {
	out := make([]journal.LineParams, len(entryLines))
	for i := range entryLines {
		e := &entryLines[i]
		out[i] = journal.LineParams{
			LineNumber:    e.LineNumber,
			AccountCode:   e.AccountCode,
			DebitAmount:   e.DebitAmount,
			CreditAmount:  e.CreditAmount,
			CustomerID:    e.CustomerID,
			BusinessID:    e.BusinessID,
			LedgerTargets: e.LedgerTargets,
			LineNarration: e.LineNarration,
			Currency:      e.Currency,
			Metadata:      e.Metadata,
		}
	}
	return out
}

// CreateParams contains parameters for creating a posting rule.
type CreateParams struct {
	Name            string     `json:"name" validate:"required"`
	TransactionType string     `json:"transaction_type" validate:"required"`
	Config          RuleConfig `json:"config" validate:"required"`
	Description     *string    `json:"description,omitempty"`
}

// UpdateParams contains parameters for updating a posting rule.
type UpdateParams struct {
	Name        *string     `json:"name,omitempty"`
	Config      *RuleConfig `json:"config,omitempty"`
	Description *string     `json:"description,omitempty"`
	IsActive    *bool       `json:"is_active,omitempty"`
}

// Filter contains filters for listing posting rules.
type Filter struct {
	TransactionType *string `json:"transaction_type,omitempty"`
	IsActive        *bool   `json:"is_active,omitempty"`
	Page            int     `json:"page"`
	PerPage         int     `json:"per_page"`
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

// MarshalJSON implements custom JSON marshaling for RuleConfig.
func (c RuleConfig) MarshalJSON() ([]byte, error) {
	type Alias RuleConfig
	return json.Marshal(Alias(c))
}

// UnmarshalJSON implements custom JSON unmarshaling for RuleConfig.
func (c *RuleConfig) UnmarshalJSON(data []byte) error {
	type Alias RuleConfig
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(c),
	}
	return json.Unmarshal(data, aux)
}
