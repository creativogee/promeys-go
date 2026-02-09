package report

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides financial reporting functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new report service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// GenerateReport creates a new report request and begins generation.
func (s *Service) GenerateReport(ctx context.Context, params GenerateReportParams) (*Report, error) {
	// Validate date range
	if params.ToDate.Before(params.FromDate) {
		return nil, ErrInvalidDateRange
	}

	// Validate report type
	if !isValidReportType(params.ReportType) {
		return nil, ErrInvalidReportType
	}

	// Set defaults
	if params.Format == "" {
		params.Format = ReportFormatJSON
	}
	if params.Currency == "" {
		params.Currency = "NGN"
	}

	// Normalize dates
	fromDate := normalizeStartOfDay(params.FromDate)
	toDate := normalizeEndOfDay(params.ToDate)

	// Generate unique reference
	reference := s.generateReference()

	// Create report record
	createParams := CreateReportParams{
		Reference:          reference,
		ReportType:         params.ReportType,
		FromDate:           fromDate,
		ToDate:             toDate,
		Format:             params.Format,
		Country:            params.Country,
		Currency:           params.Currency,
		RequestedBy:        &params.RequestedBy,
		CBNLicenseNumber:   params.CBNLicenseNumber,
		RegulatoryCategory: params.RegulatoryCategory,
	}

	report, err := s.create(ctx, createParams)
	if err != nil {
		return nil, fmt.Errorf("create report: %w", err)
	}

	s.logger.Info("report created",
		zap.Int64("report_id", report.ID),
		zap.String("reference", report.Reference),
		zap.String("type", string(report.ReportType)),
	)

	return report, nil
}

// Get retrieves a report by ID.
func (s *Service) Get(ctx context.Context, id int64) (*Report, error) {
	report, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get report: %w", err)
	}
	return report, nil
}

// GetByReference retrieves a report by reference.
func (s *Service) GetByReference(ctx context.Context, reference string) (*Report, error) {
	report, err := s.getByReference(ctx, reference)
	if err != nil {
		return nil, fmt.Errorf("get report by reference: %w", err)
	}
	return report, nil
}

// List retrieves a paginated list of reports.
func (s *Service) List(ctx context.Context, filter Filter) ([]Report, int64, error) {
	reports, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list reports: %w", err)
	}
	return reports, total, nil
}

// GetTrialBalance generates a trial balance report.
func (s *Service) GetTrialBalance(ctx context.Context, fromDate, toDate time.Time, currency string) (*TrialBalance, error) {
	// Normalize dates
	fromDate = normalizeStartOfDay(fromDate)
	toDate = normalizeEndOfDay(toDate)

	// Get trial balance data
	accounts, err := s.getTrialBalanceData(ctx, fromDate, toDate, currency)
	if err != nil {
		return nil, fmt.Errorf("get trial balance data: %w", err)
	}

	// Calculate totals
	totalDebits := decimal.Zero
	totalCredits := decimal.Zero
	for _, acc := range accounts {
		totalDebits = totalDebits.Add(acc.Debit)
		totalCredits = totalCredits.Add(acc.Credit)
	}

	// Check if balanced (within tolerance)
	diff := totalDebits.Sub(totalCredits).Abs()
	isBalanced := diff.LessThanOrEqual(BalanceTolerance)

	return &TrialBalance{
		Accounts:     accounts,
		TotalDebits:  totalDebits,
		TotalCredits: totalCredits,
		IsBalanced:   isBalanced,
		AsOfDate:     toDate,
		Currency:     currency,
	}, nil
}

// GetBalanceSheet generates a balance sheet report.
func (s *Service) GetBalanceSheet(ctx context.Context, asOfDate time.Time, currency string) (*BalanceSheet, error) {
	// Normalize date
	asOfDate = normalizeEndOfDay(asOfDate)

	// Verify trial balance first
	trialBalance, err := s.GetTrialBalance(ctx, time.Time{}, asOfDate, currency)
	if err != nil {
		return nil, fmt.Errorf("verify trial balance: %w", err)
	}
	if !trialBalance.IsBalanced {
		return nil, ErrTrialBalanceImbalanced
	}

	// Get asset accounts
	assetAccounts, err := s.getGLBalancesByType(ctx, []string{"asset"}, asOfDate, currency)
	if err != nil {
		return nil, fmt.Errorf("get asset accounts: %w", err)
	}

	// Get liability accounts
	liabilityAccounts, err := s.getGLBalancesByType(ctx, []string{"liability"}, asOfDate, currency)
	if err != nil {
		return nil, fmt.Errorf("get liability accounts: %w", err)
	}

	// Get equity accounts
	equityAccounts, err := s.getGLBalancesByType(ctx, []string{"equity"}, asOfDate, currency)
	if err != nil {
		return nil, fmt.Errorf("get equity accounts: %w", err)
	}

	// Build balance sheet sections
	assets := buildBalanceSheetSection(assetAccounts)
	liabilities := buildBalanceSheetSection(liabilityAccounts)
	equity := buildBalanceSheetSection(equityAccounts)

	// For liabilities and equity, amounts are typically stored as credits (positive)
	// so we need to negate them for proper display
	for i := range liabilities.Items {
		liabilities.Items[i].Amount = liabilities.Items[i].Amount.Neg()
	}
	liabilities.Total = liabilities.Total.Neg()

	for i := range equity.Items {
		equity.Items[i].Amount = equity.Items[i].Amount.Neg()
	}
	equity.Total = equity.Total.Neg()

	// Check accounting equation: Assets = Liabilities + Equity
	diff := assets.Total.Sub(liabilities.Total.Add(equity.Total)).Abs()
	isBalanced := diff.LessThanOrEqual(BalanceTolerance)

	return &BalanceSheet{
		ReportDate:       asOfDate,
		Currency:         currency,
		Assets:           assets,
		Liabilities:      liabilities,
		Equity:           equity,
		TotalAssets:      assets.Total,
		TotalLiabilities: liabilities.Total,
		TotalEquity:      equity.Total,
		IsBalanced:       isBalanced,
	}, nil
}

// GetIncomeStatement generates an income statement report.
func (s *Service) GetIncomeStatement(ctx context.Context, fromDate, toDate time.Time, currency string) (*IncomeStatement, error) {
	// Normalize dates
	fromDate = normalizeStartOfDay(fromDate)
	toDate = normalizeEndOfDay(toDate)

	// Get income statement data grouped by account type
	data, err := s.getIncomeStatementData(ctx, fromDate, toDate, currency)
	if err != nil {
		return nil, fmt.Errorf("get income statement data: %w", err)
	}

	// Build revenue section
	var revenue []LineItem
	var totalRevenue decimal.Decimal
	for _, acc := range data["revenue"] {
		revenue = append(revenue, LineItem{
			Name:   acc.Name,
			Amount: acc.Amount,
		})
		totalRevenue = totalRevenue.Add(acc.Amount)
	}

	// Build cost of sales section
	var costOfSales []LineItem
	var totalCostOfSales decimal.Decimal
	for _, acc := range data["cost_of_sales"] {
		amount := acc.Amount.Neg() // Expenses are typically stored as debits
		costOfSales = append(costOfSales, LineItem{
			Name:   acc.Name,
			Amount: amount,
		})
		totalCostOfSales = totalCostOfSales.Add(amount)
	}

	// Build operating expenses section
	var operatingExpenses []LineItem
	var totalOperatingExpenses decimal.Decimal
	for _, acc := range data["expense"] {
		amount := acc.Amount.Neg() // Expenses are typically stored as debits
		operatingExpenses = append(operatingExpenses, LineItem{
			Name:   acc.Name,
			Amount: amount,
		})
		totalOperatingExpenses = totalOperatingExpenses.Add(amount)
	}

	// Calculate profits
	grossProfit := totalRevenue.Sub(totalCostOfSales)
	operatingProfit := grossProfit.Sub(totalOperatingExpenses)
	profitBeforeTax := operatingProfit // Simplified - no finance costs/income for now
	profitForPeriod := profitBeforeTax // Simplified - no tax expense for now

	return &IncomeStatement{
		FromDate:                 fromDate,
		ToDate:                   toDate,
		Currency:                 currency,
		Revenue:                  revenue,
		CostOfSales:              costOfSales,
		GrossProfit:              grossProfit,
		OperatingExpenses:        operatingExpenses,
		OperatingProfit:          operatingProfit,
		FinanceCosts:             []LineItem{},
		FinanceIncome:            []LineItem{},
		ProfitBeforeTax:          profitBeforeTax,
		IncomeTaxExpense:         decimal.Zero,
		ProfitForPeriod:          profitForPeriod,
		OtherComprehensiveIncome: decimal.Zero,
		TotalComprehensiveIncome: profitForPeriod,
	}, nil
}

// GetTransactionVolumeReport generates a transaction volume report.
func (s *Service) GetTransactionVolumeReport(ctx context.Context, fromDate, toDate time.Time) (*TransactionVolumeReport, error) {
	// Normalize dates
	fromDate = normalizeStartOfDay(fromDate)
	toDate = normalizeEndOfDay(toDate)

	report, err := s.getTransactionVolumeData(ctx, fromDate, toDate)
	if err != nil {
		return nil, fmt.Errorf("get transaction volume data: %w", err)
	}

	return report, nil
}

// generateReference generates a unique report reference.
func (s *Service) generateReference() string {
	return fmt.Sprintf("RPT-%s", idgen.New())
}

// isValidReportType checks if the report type is valid.
func isValidReportType(rt ReportType) bool {
	switch rt {
	case ReportTypeBalanceSheet,
		ReportTypeIncomeStatement,
		ReportTypeTrialBalance,
		ReportTypeCashFlowStatement,
		ReportTypeGLDetailReport,
		ReportTypeTransactionVolumeReport,
		ReportTypeGLReconciliation,
		ReportTypeActiveUserReport,
		ReportTypeBusinessPerformanceReport,
		ReportTypeGeoPayTransactionReport,
		ReportTypeFeeRevenueAnalysis,
		ReportTypeTransactionProcessingTime,
		ReportTypeFailedTransactionReport,
		ReportTypeNostroReconciliation,
		ReportTypeChartOfAccountsHierarchy:
		return true
	default:
		return false
	}
}

// normalizeStartOfDay returns the start of the day (00:00:00.000).
func normalizeStartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// normalizeEndOfDay returns the end of the day (23:59:59.999999999).
func normalizeEndOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, t.Location())
}

// buildBalanceSheetSection builds a balance sheet section from account details.
func buildBalanceSheetSection(accounts []AccountDetail) BalanceSheetSection {
	var items []LineItem
	var total decimal.Decimal

	for _, acc := range accounts {
		items = append(items, LineItem{
			Name:   acc.Name,
			Amount: acc.Amount,
			Accounts: []AccountDetail{
				{
					Code:   acc.Code,
					Name:   acc.Name,
					Amount: acc.Amount,
				},
			},
		})
		total = total.Add(acc.Amount)
	}

	return BalanceSheetSection{
		Items: items,
		Total: total,
	}
}
