package statement

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// StatementStatus represents the status of a statement.
type StatementStatus string

const (
	StatementStatusPending    StatementStatus = "pending"
	StatementStatusGenerating StatementStatus = "generating"
	StatementStatusGenerated  StatementStatus = "generated"
	StatementStatusFailed     StatementStatus = "failed"
)

// StatementFormat represents the format of a statement.
type StatementFormat string

const (
	StatementFormatPDF   StatementFormat = "pdf"
	StatementFormatCSV   StatementFormat = "csv"
	StatementFormatExcel StatementFormat = "excel"
)

// OwnerType represents the type of statement owner.
type OwnerType string

const (
	OwnerTypeCustomer OwnerType = "customer"
	OwnerTypeBusiness OwnerType = "business"
)

// Statement represents an account statement.
type Statement struct {
	ID               int64           `json:"id"`
	Reference        string          `json:"reference"`
	OwnerID          string          `json:"owner_id"`
	OwnerType        OwnerType       `json:"owner_type"`
	WalletID         int64           `json:"wallet_id"`
	PeriodStart      time.Time       `json:"period_start"`
	PeriodEnd        time.Time       `json:"period_end"`
	OpeningBalance   decimal.Decimal `json:"opening_balance"`
	ClosingBalance   decimal.Decimal `json:"closing_balance"`
	TotalCredits     decimal.Decimal `json:"total_credits"`
	TotalDebits      decimal.Decimal `json:"total_debits"`
	TransactionCount int             `json:"transaction_count"`
	Currency         string          `json:"currency"`
	Country          string          `json:"country"`
	Format           StatementFormat `json:"format"`
	Status           StatementStatus `json:"status"`
	FileURL          *string         `json:"file_url,omitempty"`
	Metadata         json.RawMessage `json:"metadata,omitempty"`
	GeneratedAt      *time.Time      `json:"generated_at,omitempty"`
	RequestedBy      *string         `json:"requested_by,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// StatementLine represents a single line item in a statement.
type StatementLine struct {
	TransactionID   string          `json:"transaction_id"`
	TransactionDate time.Time       `json:"transaction_date"`
	ValueDate       time.Time       `json:"value_date"`
	Reference       string          `json:"reference"`
	Description     string          `json:"description"`
	DebitAmount     decimal.Decimal `json:"debit_amount"`
	CreditAmount    decimal.Decimal `json:"credit_amount"`
	RunningBalance  decimal.Decimal `json:"running_balance"`
	TransactionType string          `json:"transaction_type"`
	Channel         *string         `json:"channel,omitempty"`
}

// StatementDetail contains statement with its lines.
type StatementDetail struct {
	Statement *Statement      `json:"statement"`
	Lines     []StatementLine `json:"lines"`
}

// DocumentTopicPayload is the Kafka document topic message shape (Nest document consumer).
type DocumentTopicPayload struct {
	Document     DocumentJobDocument      `json:"document"`
	Notification *DocumentJobNotification `json:"notification,omitempty"`
	Metadata     map[string]interface{}   `json:"metadata"`
}

// DocumentJobDocument identifies the PDF HTML template and output filename.
type DocumentJobDocument struct {
	TemplateName string `json:"template_name"`
	TemplateType string `json:"template_type"`
	ContentType  string `json:"content_type"`
	Country      string `json:"country"`
	Name         string `json:"name"`
}

// DocumentJobNotification identifies the follow-up email template after PDF generation.
type DocumentJobNotification struct {
	TemplateName string `json:"template_name"`
	TemplateType string `json:"template_type"`
	Country      string `json:"country"`
}

// GenerateParams contains parameters for generating a statement.
type GenerateParams struct {
	OwnerID     string          `json:"owner_id" validate:"required"`
	OwnerType   OwnerType       `json:"owner_type" validate:"required,oneof=customer business"`
	Currency    string          `json:"currency" validate:"required,len=3"`
	PeriodStart time.Time       `json:"period_start" validate:"required"`
	PeriodEnd   time.Time       `json:"period_end" validate:"required"`
	Format      StatementFormat `json:"format"`
	RequestedBy *string         `json:"requested_by,omitempty"`
}

// Filter contains filters for listing statements.
type Filter struct {
	OwnerID   *string          `json:"owner_id,omitempty"`
	OwnerType *OwnerType       `json:"owner_type,omitempty"`
	WalletID  *int64           `json:"wallet_id,omitempty"`
	Currency  *string          `json:"currency,omitempty"`
	Status    *StatementStatus `json:"status,omitempty"`
	FromDate  *time.Time       `json:"from_date,omitempty"`
	ToDate    *time.Time       `json:"to_date,omitempty"`
	Page      int              `json:"page"`
	PerPage   int              `json:"per_page"`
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

// AccountInfo contains basic account information for statement header.
type AccountInfo struct {
	AccountName   string `json:"account_name"`
	AccountNumber string `json:"account_number"`
	Currency      string `json:"currency"`
	Country       string `json:"country"`
}
