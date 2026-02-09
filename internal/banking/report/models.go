package report

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// ReportType represents the type of report.
type ReportType string

const (
	ReportTypeBalanceSheet              ReportType = "balance_sheet"
	ReportTypeIncomeStatement           ReportType = "income_statement"
	ReportTypeTrialBalance              ReportType = "trial_balance"
	ReportTypeCashFlowStatement         ReportType = "cash_flow_statement"
	ReportTypeGLDetailReport            ReportType = "gl_detail_report"
	ReportTypeTransactionVolumeReport   ReportType = "transaction_volume_report"
	ReportTypeGLReconciliation          ReportType = "gl_reconciliation"
	ReportTypeActiveUserReport          ReportType = "active_user_report"
	ReportTypeBusinessPerformanceReport ReportType = "business_performance_report"
	ReportTypeGeoPayTransactionReport   ReportType = "geopay_transaction_report"
	ReportTypeFeeRevenueAnalysis        ReportType = "fee_revenue_analysis"
	ReportTypeTransactionProcessingTime ReportType = "transaction_processing_time"
	ReportTypeFailedTransactionReport   ReportType = "failed_transaction_report"
	ReportTypeNostroReconciliation      ReportType = "nostro_reconciliation"
	ReportTypeChartOfAccountsHierarchy  ReportType = "chart_of_accounts_hierarchy"
)

// ReportFormat represents the output format of a report.
type ReportFormat string

const (
	ReportFormatPDF   ReportFormat = "pdf"
	ReportFormatExcel ReportFormat = "excel"
	ReportFormatJSON  ReportFormat = "json"
)

// ReportStatus represents the status of a report generation.
type ReportStatus string

const (
	ReportStatusPending    ReportStatus = "pending"
	ReportStatusGenerating ReportStatus = "generating"
	ReportStatusGenerated  ReportStatus = "generated"
	ReportStatusFailed     ReportStatus = "failed"
)

// Report represents a generated report record.
type Report struct {
	ID                 int64           `json:"id"`
	Reference          string          `json:"reference"`
	ReportType         ReportType      `json:"report_type"`
	FromDate           time.Time       `json:"from_date"`
	ToDate             time.Time       `json:"to_date"`
	Format             ReportFormat    `json:"format"`
	Status             ReportStatus    `json:"status"`
	FileURL            *string         `json:"file_url,omitempty"`
	Country            string          `json:"country"`
	Currency           string          `json:"currency"`
	RequestedBy        *string         `json:"requested_by,omitempty"`
	Metadata           json.RawMessage `json:"metadata,omitempty"`
	CBNLicenseNumber   *string         `json:"cbn_license_number,omitempty"`
	RegulatoryCategory *string         `json:"regulatory_category,omitempty"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

// TrialBalance represents a trial balance report.
type TrialBalance struct {
	Accounts     []TrialBalanceAccount `json:"accounts"`
	TotalDebits  decimal.Decimal       `json:"total_debits"`
	TotalCredits decimal.Decimal       `json:"total_credits"`
	IsBalanced   bool                  `json:"is_balanced"`
	AsOfDate     time.Time             `json:"as_of_date"`
	Currency     string                `json:"currency"`
}

// TrialBalanceAccount represents an account in a trial balance.
type TrialBalanceAccount struct {
	AccountCode string          `json:"account_code"`
	AccountName string          `json:"account_name"`
	AccountType string          `json:"account_type"`
	Debit       decimal.Decimal `json:"debit"`
	Credit      decimal.Decimal `json:"credit"`
}

// BalanceSheet represents an IFRS-compliant balance sheet (IAS 1).
type BalanceSheet struct {
	ReportDate       time.Time           `json:"report_date"`
	Currency         string              `json:"currency"`
	Assets           BalanceSheetSection `json:"assets"`
	Liabilities      BalanceSheetSection `json:"liabilities"`
	Equity           BalanceSheetSection `json:"equity"`
	TotalAssets      decimal.Decimal     `json:"total_assets"`
	TotalLiabilities decimal.Decimal     `json:"total_liabilities"`
	TotalEquity      decimal.Decimal     `json:"total_equity"`
	IsBalanced       bool                `json:"is_balanced"`
}

// BalanceSheetSection represents a section of the balance sheet.
type BalanceSheetSection struct {
	NonCurrent []LineItem      `json:"non_current,omitempty"`
	Current    []LineItem      `json:"current,omitempty"`
	Items      []LineItem      `json:"items,omitempty"`
	Total      decimal.Decimal `json:"total"`
}

// LineItem represents a line item in a financial statement.
type LineItem struct {
	Name     string          `json:"name"`
	Amount   decimal.Decimal `json:"amount"`
	Accounts []AccountDetail `json:"accounts,omitempty"`
}

// AccountDetail represents account details in a line item.
type AccountDetail struct {
	Code   string          `json:"code"`
	Name   string          `json:"name"`
	Amount decimal.Decimal `json:"amount"`
}

// IncomeStatement represents an IFRS-compliant income statement (IAS 1).
type IncomeStatement struct {
	FromDate                 time.Time       `json:"from_date"`
	ToDate                   time.Time       `json:"to_date"`
	Currency                 string          `json:"currency"`
	Revenue                  []LineItem      `json:"revenue"`
	CostOfSales              []LineItem      `json:"cost_of_sales"`
	GrossProfit              decimal.Decimal `json:"gross_profit"`
	OperatingExpenses        []LineItem      `json:"operating_expenses"`
	OperatingProfit          decimal.Decimal `json:"operating_profit"`
	FinanceCosts             []LineItem      `json:"finance_costs"`
	FinanceIncome            []LineItem      `json:"finance_income"`
	ProfitBeforeTax          decimal.Decimal `json:"profit_before_tax"`
	IncomeTaxExpense         decimal.Decimal `json:"income_tax_expense"`
	ProfitForPeriod          decimal.Decimal `json:"profit_for_period"`
	OtherComprehensiveIncome decimal.Decimal `json:"other_comprehensive_income"`
	TotalComprehensiveIncome decimal.Decimal `json:"total_comprehensive_income"`
}

// TransactionVolumeReport represents a transaction volume report.
type TransactionVolumeReport struct {
	FromDate    time.Time                  `json:"from_date"`
	ToDate      time.Time                  `json:"to_date"`
	TotalCount  int64                      `json:"total_count"`
	TotalAmount decimal.Decimal            `json:"total_amount"`
	ByType      []TransactionTypeBreakdown `json:"by_type"`
	SuccessRate decimal.Decimal            `json:"success_rate"`
}

// TransactionTypeBreakdown represents a breakdown by transaction type.
type TransactionTypeBreakdown struct {
	Type          string          `json:"type"`
	Count         int64           `json:"count"`
	Amount        decimal.Decimal `json:"amount"`
	AverageAmount decimal.Decimal `json:"average_amount"`
	SuccessRate   decimal.Decimal `json:"success_rate"`
}

// GenerateReportParams contains parameters for generating a report.
type GenerateReportParams struct {
	ReportType         ReportType   `json:"report_type" validate:"required"`
	FromDate           time.Time    `json:"from_date" validate:"required"`
	ToDate             time.Time    `json:"to_date" validate:"required"`
	Format             ReportFormat `json:"format"`
	Country            string       `json:"country" validate:"required"`
	Currency           string       `json:"currency"`
	RequestedBy        string       `json:"requested_by"`
	CBNLicenseNumber   *string      `json:"cbn_license_number,omitempty"`
	RegulatoryCategory *string      `json:"regulatory_category,omitempty"`
}

// Filter contains filter options for listing reports.
type Filter struct {
	ReportType  *ReportType
	Status      *ReportStatus
	Country     *string
	FromDate    *time.Time
	ToDate      *time.Time
	RequestedBy *string
	Page        int
	PerPage     int
}

// DefaultFilter returns a filter with default values.
func DefaultFilter() Filter {
	return Filter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the limit for pagination.
func (f Filter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the offset for pagination.
func (f Filter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// CreateReportParams contains internal parameters for creating a report record.
type CreateReportParams struct {
	Reference          string
	ReportType         ReportType
	FromDate           time.Time
	ToDate             time.Time
	Format             ReportFormat
	Country            string
	Currency           string
	RequestedBy        *string
	CBNLicenseNumber   *string
	RegulatoryCategory *string
}

// UpdateReportParams contains parameters for updating a report.
type UpdateReportParams struct {
	Status   *ReportStatus
	FileURL  *string
	Metadata json.RawMessage
}

// Balance tolerance for floating-point precision (₦0.01).
var BalanceTolerance = decimal.NewFromFloat(0.01)
