package analytics

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

// createEvent inserts a new event into the database.
func (s *Service) createEvent(ctx context.Context, params CreateEventParams) (*Event, error) {
	id := idgen.New()

	// Build location point if coordinates provided
	var locationSQL interface{}
	if params.Latitude != nil && params.Longitude != nil {
		locationSQL = fmt.Sprintf("ST_SetSRID(ST_MakePoint(%f, %f), 4326)", *params.Longitude, *params.Latitude)
	}

	var query string
	var args []any

	if locationSQL != nil {
		query = `
			INSERT INTO analytics_event (
				id, event_type, event_category, user_id, session_id, country,
				properties, device_info, location, ip_address, user_agent, referrer
			) VALUES (
				$1, $2, $3, $4, $5, $6,
				$7, $8, ST_SetSRID(ST_MakePoint($9, $10), 4326), $11::inet, $12, $13
			)
			RETURNING id, event_type, event_category, user_id, session_id, country,
				properties, device_info, ST_AsGeoJSON(location)::text, ip_address::text, user_agent, referrer, created_at
		`
		args = []any{
			id, params.EventType, params.EventCategory, params.UserID, params.SessionID, params.Country,
			params.Properties, params.DeviceInfo, *params.Longitude, *params.Latitude, params.IPAddress, params.UserAgent, params.Referrer,
		}
	} else {
		query = `
			INSERT INTO analytics_event (
				id, event_type, event_category, user_id, session_id, country,
				properties, device_info, ip_address, user_agent, referrer
			) VALUES (
				$1, $2, $3, $4, $5, $6,
				$7, $8, $9::inet, $10, $11
			)
			RETURNING id, event_type, event_category, user_id, session_id, country,
				properties, device_info, NULL, ip_address::text, user_agent, referrer, created_at
		`
		args = []any{
			id, params.EventType, params.EventCategory, params.UserID, params.SessionID, params.Country,
			params.Properties, params.DeviceInfo, params.IPAddress, params.UserAgent, params.Referrer,
		}
	}

	var event Event
	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&event.ID,
		&event.EventType,
		&event.EventCategory,
		&event.UserID,
		&event.SessionID,
		&event.Country,
		&event.Properties,
		&event.DeviceInfo,
		&event.Location,
		&event.IPAddress,
		&event.UserAgent,
		&event.Referrer,
		&event.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &event, nil
}

// getEvent retrieves an event by ID.
func (s *Service) getEvent(ctx context.Context, id string) (*Event, error) {
	query := `
		SELECT id, event_type, event_category, user_id, session_id, country,
			properties, device_info, ST_AsGeoJSON(location)::text, ip_address::text, user_agent, referrer, created_at
		FROM analytics_event
		WHERE id = $1
	`

	var event Event
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&event.ID,
		&event.EventType,
		&event.EventCategory,
		&event.UserID,
		&event.SessionID,
		&event.Country,
		&event.Properties,
		&event.DeviceInfo,
		&event.Location,
		&event.IPAddress,
		&event.UserAgent,
		&event.Referrer,
		&event.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrEventNotFound
		}
		return nil, err
	}

	return &event, nil
}

// listEvents retrieves a paginated list of events.
func (s *Service) listEvents(ctx context.Context, filter EventFilter) ([]Event, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.EventType != nil {
		conditions = append(conditions, fmt.Sprintf("event_type = $%d", argIdx))
		args = append(args, *filter.EventType)
		argIdx++
	}

	if filter.EventCategory != nil {
		conditions = append(conditions, fmt.Sprintf("event_category = $%d", argIdx))
		args = append(args, *filter.EventCategory)
		argIdx++
	}

	if filter.UserID != nil {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", argIdx))
		args = append(args, *filter.UserID)
		argIdx++
	}

	if filter.SessionID != nil {
		conditions = append(conditions, fmt.Sprintf("session_id = $%d", argIdx))
		args = append(args, *filter.SessionID)
		argIdx++
	}

	if filter.Country != nil {
		conditions = append(conditions, fmt.Sprintf("country = $%d", argIdx))
		args = append(args, *filter.Country)
		argIdx++
	}

	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIdx))
		args = append(args, *filter.FromDate)
		argIdx++
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIdx))
		args = append(args, *filter.ToDate)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM analytics_event " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, event_type, event_category, user_id, session_id, country,
			properties, device_info, ST_AsGeoJSON(location)::text, ip_address::text, user_agent, referrer, created_at
		FROM analytics_event
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var events []Event
	for rows.Next() {
		var event Event
		if err := rows.Scan(
			&event.ID,
			&event.EventType,
			&event.EventCategory,
			&event.UserID,
			&event.SessionID,
			&event.Country,
			&event.Properties,
			&event.DeviceInfo,
			&event.Location,
			&event.IPAddress,
			&event.UserAgent,
			&event.Referrer,
			&event.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return events, total, nil
}

// countEventsByType counts events by type and country within a time range.
func (s *Service) countEventsByType(ctx context.Context, eventType, country string, from, to time.Time) (int64, error) {
	query := `
		SELECT COUNT(*)
		FROM analytics_event
		WHERE event_type = $1 AND country = $2 AND created_at >= $3 AND created_at <= $4
	`

	var count int64
	if err := s.db.QueryRowContext(ctx, query, eventType, country, from, to).Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}

// createMetric inserts a new metric into the database.
func (s *Service) createMetric(ctx context.Context, params CreateMetricParams) (*Metric, error) {
	id := idgen.New()

	timestamp := time.Now()
	if params.Timestamp != nil {
		timestamp = *params.Timestamp
	}

	query := `
		INSERT INTO analytics_metric (
			id, metric_name, metric_type, country, value, tags, timestamp
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		)
		RETURNING id, metric_name, metric_type, country, value, tags, timestamp, created_at
	`

	var metric Metric
	err := s.db.QueryRowContext(ctx, query,
		id, params.MetricName, params.MetricType, params.Country, params.Value, params.Tags, timestamp,
	).Scan(
		&metric.ID,
		&metric.MetricName,
		&metric.MetricType,
		&metric.Country,
		&metric.Value,
		&metric.Tags,
		&metric.Timestamp,
		&metric.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &metric, nil
}

// getMetric retrieves a metric by ID.
func (s *Service) getMetric(ctx context.Context, id string) (*Metric, error) {
	query := `
		SELECT id, metric_name, metric_type, country, value, tags, timestamp, created_at
		FROM analytics_metric
		WHERE id = $1
	`

	var metric Metric
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&metric.ID,
		&metric.MetricName,
		&metric.MetricType,
		&metric.Country,
		&metric.Value,
		&metric.Tags,
		&metric.Timestamp,
		&metric.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrMetricNotFound
		}
		return nil, err
	}

	return &metric, nil
}

// listMetrics retrieves a paginated list of metrics.
func (s *Service) listMetrics(ctx context.Context, filter MetricFilter) ([]Metric, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.MetricName != nil {
		conditions = append(conditions, fmt.Sprintf("metric_name = $%d", argIdx))
		args = append(args, *filter.MetricName)
		argIdx++
	}

	if filter.MetricType != nil {
		conditions = append(conditions, fmt.Sprintf("metric_type = $%d", argIdx))
		args = append(args, *filter.MetricType)
		argIdx++
	}

	if filter.Country != nil {
		conditions = append(conditions, fmt.Sprintf("country = $%d", argIdx))
		args = append(args, *filter.Country)
		argIdx++
	}

	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("timestamp >= $%d", argIdx))
		args = append(args, *filter.FromDate)
		argIdx++
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("timestamp <= $%d", argIdx))
		args = append(args, *filter.ToDate)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM analytics_metric " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, metric_name, metric_type, country, value, tags, timestamp, created_at
		FROM analytics_metric
		%s
		ORDER BY timestamp DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var metrics []Metric
	for rows.Next() {
		var metric Metric
		if err := rows.Scan(
			&metric.ID,
			&metric.MetricName,
			&metric.MetricType,
			&metric.Country,
			&metric.Value,
			&metric.Tags,
			&metric.Timestamp,
			&metric.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		metrics = append(metrics, metric)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return metrics, total, nil
}

// aggregateMetrics aggregates metrics by name and country within a time range.
func (s *Service) aggregateMetrics(ctx context.Context, metricName, country string, from, to time.Time) (*MetricAggregation, error) {
	query := `
		SELECT
			COALESCE(SUM(value), 0) as sum,
			COALESCE(AVG(value), 0) as avg,
			COALESCE(MIN(value), 0) as min,
			COALESCE(MAX(value), 0) as max,
			COUNT(*) as count
		FROM analytics_metric
		WHERE metric_name = $1 AND country = $2 AND timestamp >= $3 AND timestamp <= $4
	`

	agg := &MetricAggregation{
		MetricName: metricName,
		Country:    country,
	}

	err := s.db.QueryRowContext(ctx, query, metricName, country, from, to).Scan(
		&agg.Sum,
		&agg.Avg,
		&agg.Min,
		&agg.Max,
		&agg.Count,
	)
	if err != nil {
		return nil, err
	}

	return agg, nil
}

// getLatestGaugeValue retrieves the latest gauge value for a metric.
func (s *Service) getLatestGaugeValue(ctx context.Context, metricName, country string) (decimal.Decimal, error) {
	query := `
		SELECT value
		FROM analytics_metric
		WHERE metric_name = $1 AND country = $2 AND metric_type = 'gauge'
		ORDER BY timestamp DESC
		LIMIT 1
	`

	var value decimal.Decimal
	err := s.db.QueryRowContext(ctx, query, metricName, country).Scan(&value)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return decimal.Zero, nil
		}
		return decimal.Zero, err
	}

	return value, nil
}

// getDashboardKPIs retrieves executive dashboard KPIs.
func (s *Service) getDashboardKPIs(ctx context.Context) (*DashboardKPIs, error) {
	now := time.Now()

	// Calculate date ranges
	thisMonthStart := now.AddDate(0, 0, -now.Day()+1).Format("2006-01-02")
	lastMonthStart := now.AddDate(0, -1, -now.Day()+1).Format("2006-01-02")
	lastMonthEnd := now.AddDate(0, 0, -now.Day()).Format("2006-01-02")
	todayStart := now.Format("2006-01-02")

	kpis := &DashboardKPIs{
		Timestamp: now,
	}

	// Get total transaction volume (today)
	err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM transaction
		WHERE DATE(created_at) = $1
	`, todayStart).Scan(&kpis.TransactionVolumeToday)
	if err != nil {
		s.logger.Error("failed to get transaction volume", zap.Error(err))
		kpis.TransactionVolumeToday = decimal.Zero
	}

	// Get total transaction volume (this month)
	err = s.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM transaction
		WHERE DATE(created_at) >= $1
	`, thisMonthStart).Scan(&kpis.TransactionVolumeMonth)
	if err != nil {
		s.logger.Error("failed to get monthly transaction volume", zap.Error(err))
		kpis.TransactionVolumeMonth = decimal.Zero
	}

	// Get active users (today)
	err = s.db.QueryRowContext(ctx, `
		SELECT COUNT(DISTINCT customer_id)
		FROM transaction
		WHERE DATE(created_at) = $1
	`, todayStart).Scan(&kpis.ActiveUsersToday)
	if err != nil {
		s.logger.Error("failed to get active users", zap.Error(err))
		kpis.ActiveUsersToday = 0
	}

	// Get total customers
	err = s.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM customer
		WHERE deleted_at IS NULL
	`).Scan(&kpis.TotalCustomers)
	if err != nil {
		s.logger.Error("failed to get total customers", zap.Error(err))
		kpis.TotalCustomers = 0
	}

	// Get total wallets
	err = s.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM wallet
		WHERE deleted_at IS NULL
	`).Scan(&kpis.TotalWallets)
	if err != nil {
		s.logger.Error("failed to get total wallets", zap.Error(err))
		kpis.TotalWallets = 0
	}

	// Get total balance across all wallets
	err = s.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(balance), 0)
		FROM wallet
		WHERE deleted_at IS NULL
	`).Scan(&kpis.TotalBalance)
	if err != nil {
		s.logger.Error("failed to get total balance", zap.Error(err))
		kpis.TotalBalance = decimal.Zero
	}

	// Get transaction count (today)
	err = s.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM transaction
		WHERE DATE(created_at) = $1
	`, todayStart).Scan(&kpis.TransactionCountToday)
	if err != nil {
		s.logger.Error("failed to get transaction count", zap.Error(err))
		kpis.TransactionCountToday = 0
	}

	// Get failed transaction count (today)
	err = s.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM transaction
		WHERE DATE(created_at) = $1 AND status = 'failed'
	`, todayStart).Scan(&kpis.FailedTransactionsToday)
	if err != nil {
		s.logger.Error("failed to get failed transactions", zap.Error(err))
		kpis.FailedTransactionsToday = 0
	}

	// Get pending KYC count
	err = s.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM customer
		WHERE kyc_status = 'pending' AND deleted_at IS NULL
	`).Scan(&kpis.PendingKYC)
	if err != nil {
		s.logger.Error("failed to get pending KYC", zap.Error(err))
		kpis.PendingKYC = 0
	}

	// Get open exceptions (liens + reconciliation items)
	var lienCount int64
	err = s.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM lien
		WHERE status = 'active' AND deleted_at IS NULL
	`).Scan(&lienCount)
	if err != nil {
		s.logger.Error("failed to get lien count", zap.Error(err))
		lienCount = 0
	}

	var reconCount int64
	err = s.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM reconciliation_item
		WHERE status IN ('unmatched', 'exception')
	`).Scan(&reconCount)
	if err != nil {
		s.logger.Error("failed to get recon exceptions", zap.Error(err))
		reconCount = 0
	}

	kpis.OpenExceptions = lienCount + reconCount

	// Calculate trends (compare with last month)
	var lastMonthVolume decimal.Decimal
	err = s.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM transaction
		WHERE DATE(created_at) >= $1 AND DATE(created_at) <= $2
	`, lastMonthStart, lastMonthEnd).Scan(&lastMonthVolume)
	if err == nil && !lastMonthVolume.IsZero() {
		diff := kpis.TransactionVolumeMonth.Sub(lastMonthVolume)
		kpis.MonthlyGrowthPercent = diff.Div(lastMonthVolume).Mul(decimal.NewFromInt(100))
	}

	// Calculate transaction success rate
	if kpis.TransactionCountToday > 0 {
		kpis.SuccessRate = decimal.NewFromInt(kpis.TransactionCountToday - kpis.FailedTransactionsToday).
			Div(decimal.NewFromInt(kpis.TransactionCountToday)).
			Mul(decimal.NewFromInt(100))
	} else {
		kpis.SuccessRate = decimal.NewFromInt(100)
	}

	return kpis, nil
}

// getFinanceStats retrieves finance-specific statistics.
func (s *Service) getFinanceStats(ctx context.Context, periodStart, periodEnd time.Time) (*FinanceStats, error) {
	stats := &FinanceStats{
		Timestamp:   time.Now(),
		PeriodStart: periodStart,
		PeriodEnd:   periodEnd,
	}

	// Journal Entry Stats.
	// Phase 5: today/this_week/this_month are calendar bucket counts and continue to
	// use posting_date (the accounting date), so back-dated entries land in the right
	// bucket. The period filter at the bottom is also scoped by posting_date.
	jeQuery := `
		SELECT
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE posting_date = CURRENT_DATE) as today,
			COUNT(*) FILTER (WHERE posting_date >= CURRENT_DATE - INTERVAL '7 days') as this_week,
			COUNT(*) FILTER (WHERE posting_date >= CURRENT_DATE - INTERVAL '30 days') as this_month,
			COUNT(*) FILTER (WHERE is_reversal = true) as reversed,
			COALESCE(SUM(total_debit_amount), 0) as total_debits,
			COALESCE(SUM(total_credit_amount), 0) as total_credits
		FROM journal_entry
		WHERE posting_date >= $1::date AND posting_date <= $2::date
	`
	err := s.db.QueryRowContext(ctx, jeQuery, periodStart, periodEnd).Scan(
		&stats.JournalEntries.TotalEntries,
		&stats.JournalEntries.EntriesToday,
		&stats.JournalEntries.EntriesThisWeek,
		&stats.JournalEntries.EntriesThisMonth,
		&stats.JournalEntries.ReversedEntries,
		&stats.JournalEntries.TotalDebits,
		&stats.JournalEntries.TotalCredits,
	)
	if err != nil {
		s.logger.Error("failed to get journal entry stats", zap.Error(err))
	}

	// GL Summary Stats (balance sheet positions)
	// net_balance is debit - credit; flip credit-normal rows for human-readable statement totals.
	glQuery := `
		SELECT
			COUNT(*) as total_accounts,
			COUNT(*) FILTER (WHERE gl.transaction_count > 0) as active,
			COALESCE(SUM(
				CASE WHEN coa.normal_balance = 'credit' THEN -gl.net_balance ELSE gl.net_balance END
			) FILTER (WHERE coa.account_type = 'asset'), 0) as assets,
			COALESCE(SUM(
				CASE WHEN coa.normal_balance = 'credit' THEN -gl.net_balance ELSE gl.net_balance END
			) FILTER (WHERE coa.account_type = 'liability'), 0) as liabilities,
			COALESCE(SUM(
				CASE WHEN coa.normal_balance = 'credit' THEN -gl.net_balance ELSE gl.net_balance END
			) FILTER (WHERE coa.account_type = 'equity'), 0) as equity
		FROM general_ledger gl
		INNER JOIN chart_of_account coa ON coa.account_code = gl.account_code AND coa.is_active = TRUE
	`
	err = s.db.QueryRowContext(ctx, glQuery).Scan(
		&stats.GLSummary.TotalAccounts,
		&stats.GLSummary.ActiveAccounts,
		&stats.GLSummary.TotalAssets,
		&stats.GLSummary.TotalLiabilities,
		&stats.GLSummary.TotalEquity,
	)
	if err != nil {
		s.logger.Error("failed to get GL summary stats", zap.Error(err))
	}

	// Period revenue/expense from posted journal lines.
	// Phase 5: scope by je.posting_date (the accounting date) instead of je.created_at
	// (the wall-clock insert time) so back-dated entries land in the correct period.
	plQuery := `
		SELECT
			COALESCE(SUM(
				CASE WHEN coa.account_type = 'revenue' THEN jel.credit_amount - jel.debit_amount ELSE 0 END
			), 0) AS revenue,
			COALESCE(SUM(
				CASE WHEN coa.account_type = 'expense' THEN jel.debit_amount - jel.credit_amount ELSE 0 END
			), 0) AS expenses
		FROM journal_entry_line jel
		INNER JOIN journal_entry je ON je.id = jel.journal_entry_id
		INNER JOIN chart_of_account coa ON coa.account_code = jel.account_code AND coa.is_active = TRUE
		WHERE je.status = 'posted'
		  AND je.posting_date >= $1::date AND je.posting_date <= $2::date
	`
	err = s.db.QueryRowContext(ctx, plQuery, periodStart, periodEnd).Scan(
		&stats.GLSummary.TotalRevenue,
		&stats.GLSummary.TotalExpenses,
	)
	if err != nil {
		s.logger.Error("failed to get period P&L stats", zap.Error(err))
	}

	// Wallet Balance Stats
	walletQuery := `
		SELECT
			(SELECT COUNT(*) FROM customer_wallet WHERE status != 'closed') as customer_wallets,
			(SELECT COUNT(*) FROM business_wallet WHERE status != 'closed') as business_wallets,
			(SELECT COALESCE(SUM(COALESCE(
				(get_customer_wallet_balances(c.customer_id, c.currency)->>'available_balance')::DECIMAL(20,2), 0)), 0)
			FROM customer_wallet c WHERE c.status != 'closed') as customer_balance,
			(SELECT COALESCE(SUM(COALESCE(
				(get_business_wallet_balances(b.business_id, b.currency)->>'available_balance')::DECIMAL(20,2), 0)), 0)
			FROM business_wallet b WHERE b.status != 'closed') as business_balance
	`
	err = s.db.QueryRowContext(ctx, walletQuery).Scan(
		&stats.WalletBalances.TotalCustomerWallets,
		&stats.WalletBalances.TotalBusinessWallets,
		&stats.WalletBalances.TotalCustomerBalance,
		&stats.WalletBalances.TotalBusinessBalance,
	)
	if err != nil {
		s.logger.Error("failed to get wallet balance stats", zap.Error(err))
	}

	// Currency Breakdown - Query customer and business wallets separately
	currencyQuery := `
		SELECT currency,
			COALESCE(SUM(COALESCE((get_customer_wallet_balances(customer_id, currency)->>'available_balance')::DECIMAL(20,2), 0)), 0) as customer_total,
			0 as business_total
		FROM customer_wallet
		WHERE status != 'closed'
		GROUP BY currency
		UNION ALL
		SELECT currency,
			0 as customer_total,
			COALESCE(SUM(COALESCE((get_business_wallet_balances(business_id, currency)->>'available_balance')::DECIMAL(20,2), 0)), 0) as business_total
		FROM business_wallet
		WHERE status != 'closed'
		GROUP BY currency
	`
	rows, err := s.db.QueryContext(ctx, currencyQuery)
	if err != nil {
		s.logger.Error("failed to get currency breakdown", zap.Error(err))
	} else {
		defer rows.Close()
		for rows.Next() {
			var cb CurrencyBalance
			err := rows.Scan(&cb.Currency, &cb.CustomerTotal, &cb.BusinessTotal)
			if err != nil {
				continue
			}
			cb.CombinedTotal = cb.CustomerTotal.Add(cb.BusinessTotal)
			stats.WalletBalances.CurrencyBreakdown = append(stats.WalletBalances.CurrencyBreakdown, cb)
		}
		rows.Close()
	}

	// Transaction Volume Stats
	txnQuery := `
		SELECT
			COALESCE(SUM(amount) FILTER (WHERE DATE(created_at) = CURRENT_DATE), 0) as today_volume,
			COALESCE(SUM(amount) FILTER (WHERE created_at >= CURRENT_DATE - INTERVAL '7 days'), 0) as week_volume,
			COALESCE(SUM(amount) FILTER (WHERE created_at >= CURRENT_DATE - INTERVAL '30 days'), 0) as month_volume,
			COUNT(*) FILTER (WHERE DATE(created_at) = CURRENT_DATE) as today_count,
			COUNT(*) FILTER (WHERE created_at >= CURRENT_DATE - INTERVAL '7 days') as week_count,
			COUNT(*) FILTER (WHERE created_at >= CURRENT_DATE - INTERVAL '30 days') as month_count,
			COUNT(*) FILTER (WHERE DATE(created_at) = CURRENT_DATE AND status = 'completed') as today_success,
			COUNT(*) FILTER (WHERE DATE(created_at) = CURRENT_DATE) as today_total
		FROM transaction
		WHERE created_at >= $1 AND created_at <= $2
	`
	var todaySuccess, todayTotal int64
	err = s.db.QueryRowContext(ctx, txnQuery, periodStart, periodEnd).Scan(
		&stats.TransactionVolume.TodayVolume,
		&stats.TransactionVolume.WeekVolume,
		&stats.TransactionVolume.MonthVolume,
		&stats.TransactionVolume.TodayCount,
		&stats.TransactionVolume.WeekCount,
		&stats.TransactionVolume.MonthCount,
		&todaySuccess,
		&todayTotal,
	)
	if err != nil {
		s.logger.Error("failed to get transaction volume stats", zap.Error(err))
	}
	if todayTotal > 0 {
		stats.TransactionVolume.SuccessRateToday = decimal.NewFromInt(todaySuccess).Div(decimal.NewFromInt(todayTotal)).Mul(decimal.NewFromInt(100))
	} else {
		stats.TransactionVolume.SuccessRateToday = decimal.NewFromInt(100)
	}

	// Lien Stats
	lienQuery := `
		SELECT
			(SELECT COUNT(*) FROM customer_wallet_lien WHERE status = 'active') +
			(SELECT COUNT(*) FROM business_wallet_lien WHERE status = 'active') as active,
			(SELECT COUNT(*) FROM customer_wallet_lien WHERE status = 'released') +
			(SELECT COUNT(*) FROM business_wallet_lien WHERE status = 'released') as released,
			(SELECT COALESCE(SUM(amount), 0) FROM customer_wallet_lien WHERE status = 'active') +
			(SELECT COALESCE(SUM(amount), 0) FROM business_wallet_lien WHERE status = 'active') as total_amount,
			(SELECT COALESCE(SUM(amount), 0) FROM customer_wallet_lien WHERE status = 'active') as customer_amount,
			(SELECT COALESCE(SUM(amount), 0) FROM business_wallet_lien WHERE status = 'active') as business_amount
	`
	err = s.db.QueryRowContext(ctx, lienQuery).Scan(
		&stats.LienSummary.ActiveLiens,
		&stats.LienSummary.ReleasedLiens,
		&stats.LienSummary.TotalLienAmount,
		&stats.LienSummary.CustomerLienAmount,
		&stats.LienSummary.BusinessLienAmount,
	)
	if err != nil {
		s.logger.Error("failed to get lien stats", zap.Error(err))
	}

	// Reconciliation Status Stats
	reconQuery := `
		SELECT
			COUNT(*) FILTER (WHERE status = 'pending') as pending,
			COUNT(*) FILTER (WHERE status = 'matched' AND DATE(updated_at) = CURRENT_DATE) as reconciled_today,
			COUNT(*) FILTER (WHERE status = 'pending') as unreconciled,
			COUNT(*) FILTER (WHERE exception_reason IS NOT NULL) as discrepancies
		FROM reconciliation_item
		WHERE created_at >= $1 AND created_at <= $2
	`
	err = s.db.QueryRowContext(ctx, reconQuery, periodStart, periodEnd).Scan(
		&stats.ReconciliationStatus.PendingReconciliations,
		&stats.ReconciliationStatus.ReconciledToday,
		&stats.ReconciliationStatus.UnreconciledItems,
		&stats.ReconciliationStatus.DiscrepancyCount,
	)
	if err != nil {
		s.logger.Error("failed to get reconciliation stats", zap.Error(err))
	}

	return stats, nil
}
