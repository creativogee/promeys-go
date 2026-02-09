package analytics

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// EventCategory represents the category of an analytics event.
type EventCategory string

const (
	EventCategoryUser        EventCategory = "user"
	EventCategoryTransaction EventCategory = "transaction"
	EventCategorySystem      EventCategory = "system"
	EventCategoryBusiness    EventCategory = "business"
	EventCategoryAuth        EventCategory = "auth"
)

// MetricType represents the type of a metric.
type MetricType string

const (
	MetricTypeCounter   MetricType = "counter"
	MetricTypeGauge     MetricType = "gauge"
	MetricTypeHistogram MetricType = "histogram"
)

// Event represents an analytics event.
type Event struct {
	ID            string          `json:"id"`
	EventType     string          `json:"event_type"`
	EventCategory EventCategory   `json:"event_category"`
	UserID        *string         `json:"user_id,omitempty"`
	SessionID     *string         `json:"session_id,omitempty"`
	Country       string          `json:"country"`
	Properties    json.RawMessage `json:"properties,omitempty"`
	DeviceInfo    json.RawMessage `json:"device_info,omitempty"`
	Location      *string         `json:"location,omitempty"`
	IPAddress     *string         `json:"ip_address,omitempty"`
	UserAgent     *string         `json:"user_agent,omitempty"`
	Referrer      *string         `json:"referrer,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
}

// Metric represents an analytics metric.
type Metric struct {
	ID         string          `json:"id"`
	MetricName string          `json:"metric_name"`
	MetricType MetricType      `json:"metric_type"`
	Country    string          `json:"country"`
	Value      decimal.Decimal `json:"value"`
	Tags       json.RawMessage `json:"tags,omitempty"`
	Timestamp  time.Time       `json:"timestamp"`
	CreatedAt  time.Time       `json:"created_at"`
}

// CreateEventParams contains parameters for creating an event.
type CreateEventParams struct {
	EventType     string          `json:"event_type" validate:"required"`
	EventCategory EventCategory   `json:"event_category" validate:"required"`
	UserID        *string         `json:"user_id,omitempty"`
	SessionID     *string         `json:"session_id,omitempty"`
	Country       string          `json:"country" validate:"required"`
	Properties    json.RawMessage `json:"properties,omitempty"`
	DeviceInfo    json.RawMessage `json:"device_info,omitempty"`
	Latitude      *float64        `json:"latitude,omitempty"`
	Longitude     *float64        `json:"longitude,omitempty"`
	IPAddress     *string         `json:"ip_address,omitempty"`
	UserAgent     *string         `json:"user_agent,omitempty"`
	Referrer      *string         `json:"referrer,omitempty"`
}

// CreateMetricParams contains parameters for creating a metric.
type CreateMetricParams struct {
	MetricName string          `json:"metric_name" validate:"required"`
	MetricType MetricType      `json:"metric_type" validate:"required"`
	Country    string          `json:"country" validate:"required"`
	Value      decimal.Decimal `json:"value" validate:"required"`
	Tags       json.RawMessage `json:"tags,omitempty"`
	Timestamp  *time.Time      `json:"timestamp,omitempty"`
}

// IncrementMetricParams contains parameters for incrementing a counter metric.
type IncrementMetricParams struct {
	MetricName string          `json:"metric_name" validate:"required"`
	Country    string          `json:"country" validate:"required"`
	Delta      decimal.Decimal `json:"delta"`
	Tags       json.RawMessage `json:"tags,omitempty"`
}

// EventFilter contains filter options for listing events.
type EventFilter struct {
	EventType     *string
	EventCategory *EventCategory
	UserID        *string
	SessionID     *string
	Country       *string
	FromDate      *time.Time
	ToDate        *time.Time
	Page          int
	PerPage       int
}

// DefaultEventFilter returns a filter with default values.
func DefaultEventFilter() EventFilter {
	return EventFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the limit for pagination.
func (f EventFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the offset for pagination.
func (f EventFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// MetricFilter contains filter options for listing metrics.
type MetricFilter struct {
	MetricName *string
	MetricType *MetricType
	Country    *string
	FromDate   *time.Time
	ToDate     *time.Time
	Page       int
	PerPage    int
}

// DefaultMetricFilter returns a filter with default values.
func DefaultMetricFilter() MetricFilter {
	return MetricFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the limit for pagination.
func (f MetricFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the offset for pagination.
func (f MetricFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}

// MetricAggregation represents aggregated metric values.
type MetricAggregation struct {
	MetricName string          `json:"metric_name"`
	Country    string          `json:"country"`
	Sum        decimal.Decimal `json:"sum"`
	Avg        decimal.Decimal `json:"avg"`
	Min        decimal.Decimal `json:"min"`
	Max        decimal.Decimal `json:"max"`
	Count      int64           `json:"count"`
}

// EventCountResult represents the result of counting events.
type EventCountResult struct {
	EventType string `json:"event_type"`
	Country   string `json:"country"`
	Count     int64  `json:"count"`
}

// DashboardKPIs represents executive dashboard KPI metrics.
type DashboardKPIs struct {
	Timestamp                 time.Time       `json:"timestamp"`
	TransactionVolumeToday    decimal.Decimal `json:"transaction_volume_today"`
	TransactionVolumeMonth      decimal.Decimal `json:"transaction_volume_month"`
	TransactionCountToday       int64           `json:"transaction_count_today"`
	FailedTransactionsToday     int64           `json:"failed_transactions_today"`
	SuccessRate               decimal.Decimal `json:"success_rate_percent"`
	ActiveUsersToday          int64           `json:"active_users_today"`
	TotalCustomers            int64           `json:"total_customers"`
	TotalWallets              int64           `json:"total_wallets"`
	TotalBalance              decimal.Decimal `json:"total_balance"`
	PendingKYC                int64           `json:"pending_kyc_count"`
	OpenExceptions            int64           `json:"open_exceptions"`
	MonthlyGrowthPercent      decimal.Decimal `json:"monthly_growth_percent"`
}

// FinanceStats represents finance-specific statistics.
type FinanceStats struct {
	Timestamp            time.Time                  `json:"timestamp"`
	PeriodStart          time.Time                  `json:"period_start"`
	PeriodEnd            time.Time                  `json:"period_end"`
	JournalEntries       JournalEntryStats          `json:"journal_entries"`
	GLSummary            GLSummaryStats             `json:"gl_summary"`
	WalletBalances       WalletBalanceStats         `json:"wallet_balances"`
	TransactionVolume    TransactionVolumeStats     `json:"transaction_volume"`
	LienSummary          LienStats                  `json:"lien_summary"`
	ReconciliationStatus ReconciliationStatusStats `json:"reconciliation_status"`
}

// JournalEntryStats represents journal entry statistics.
type JournalEntryStats struct {
	TotalEntries       int64           `json:"total_entries"`
	EntriesToday       int64           `json:"entries_today"`
	EntriesThisWeek    int64           `json:"entries_this_week"`
	EntriesThisMonth   int64           `json:"entries_this_month"`
	ReversedEntries    int64           `json:"reversed_entries"`
	TotalDebits        decimal.Decimal `json:"total_debits"`
	TotalCredits       decimal.Decimal `json:"total_credits"`
}

// GLSummaryStats represents General Ledger summary statistics.
type GLSummaryStats struct {
	TotalAccounts      int64           `json:"total_accounts"`
	ActiveAccounts     int64           `json:"active_accounts"`
	TotalAssets        decimal.Decimal `json:"total_assets"`
	TotalLiabilities   decimal.Decimal `json:"total_liabilities"`
	TotalEquity        decimal.Decimal `json:"total_equity"`
	// TotalRevenue/TotalExpenses are net posted activity on P&L accounts in GetFinanceStats' period
	// (journal lines), not calendar-month GL balances. JSON keys kept for backward compatibility.
	TotalRevenue  decimal.Decimal `json:"total_revenue_month"`
	TotalExpenses decimal.Decimal `json:"total_expenses_month"`
}

// WalletBalanceStats represents wallet balance statistics.
type WalletBalanceStats struct {
	TotalCustomerWallets int64            `json:"total_customer_wallets"`
	TotalBusinessWallets int64            `json:"total_business_wallets"`
	TotalCustomerBalance decimal.Decimal  `json:"total_customer_balance"`
	TotalBusinessBalance decimal.Decimal  `json:"total_business_balance"`
	CurrencyBreakdown    []CurrencyBalance `json:"currency_breakdown"`
}

// CurrencyBalance represents balance for a specific currency.
type CurrencyBalance struct {
	Currency       string          `json:"currency"`
	CustomerTotal  decimal.Decimal `json:"customer_total"`
	BusinessTotal  decimal.Decimal `json:"business_total"`
	CombinedTotal  decimal.Decimal `json:"combined_total"`
}

// TransactionVolumeStats represents transaction volume statistics.
type TransactionVolumeStats struct {
	TodayVolume      decimal.Decimal `json:"today_volume"`
	WeekVolume       decimal.Decimal `json:"week_volume"`
	MonthVolume      decimal.Decimal `json:"month_volume"`
	TodayCount       int64           `json:"today_count"`
	WeekCount        int64           `json:"week_count"`
	MonthCount       int64           `json:"month_count"`
	SuccessRateToday decimal.Decimal `json:"success_rate_today"`
}

// LienStats represents lien statistics.
type LienStats struct {
	ActiveLiens         int64           `json:"active_liens"`
	ReleasedLiens       int64           `json:"released_liens"`
	TotalLienAmount     decimal.Decimal `json:"total_lien_amount"`
	CustomerLienAmount  decimal.Decimal `json:"customer_lien_amount"`
	BusinessLienAmount  decimal.Decimal `json:"business_lien_amount"`
}

// ReconciliationStatusStats represents reconciliation status statistics.
type ReconciliationStatusStats struct {
	PendingReconciliations  int64 `json:"pending_reconciliations"`
	ReconciledToday         int64 `json:"reconciled_today"`
	UnreconciledItems       int64 `json:"unreconciled_items"`
	DiscrepancyCount        int64 `json:"discrepancy_count"`
}
