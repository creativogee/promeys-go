package report

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// create inserts a new report record into the database.
func (s *Service) create(ctx context.Context, params CreateReportParams) (*Report, error) {
	query := `
		INSERT INTO report (
			reference, report_type, from_date, to_date, format, status,
			country, currency, requested_by, cbn_license_number, regulatory_category
		) VALUES (
			$1, $2, $3, $4, $5, 'pending',
			$6, $7, $8, $9, $10
		)
		RETURNING id, reference, report_type, from_date, to_date, format, status,
			file_url, country, currency, requested_by, metadata, cbn_license_number,
			regulatory_category, created_at, updated_at
	`

	var r Report
	err := s.db.QueryRowContext(ctx, query,
		params.Reference,
		params.ReportType,
		params.FromDate,
		params.ToDate,
		params.Format,
		params.Country,
		params.Currency,
		params.RequestedBy,
		params.CBNLicenseNumber,
		params.RegulatoryCategory,
	).Scan(
		&r.ID,
		&r.Reference,
		&r.ReportType,
		&r.FromDate,
		&r.ToDate,
		&r.Format,
		&r.Status,
		&r.FileURL,
		&r.Country,
		&r.Currency,
		&r.RequestedBy,
		&r.Metadata,
		&r.CBNLicenseNumber,
		&r.RegulatoryCategory,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &r, nil
}

// get retrieves a report by ID.
func (s *Service) get(ctx context.Context, id int64) (*Report, error) {
	query := `
		SELECT id, reference, report_type, from_date, to_date, format, status,
			file_url, country, currency, requested_by, metadata, cbn_license_number,
			regulatory_category, created_at, updated_at
		FROM report
		WHERE id = $1
	`

	var r Report
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&r.ID,
		&r.Reference,
		&r.ReportType,
		&r.FromDate,
		&r.ToDate,
		&r.Format,
		&r.Status,
		&r.FileURL,
		&r.Country,
		&r.Currency,
		&r.RequestedBy,
		&r.Metadata,
		&r.CBNLicenseNumber,
		&r.RegulatoryCategory,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrReportNotFound
		}
		return nil, err
	}

	return &r, nil
}

// getByReference retrieves a report by reference.
func (s *Service) getByReference(ctx context.Context, reference string) (*Report, error) {
	query := `
		SELECT id, reference, report_type, from_date, to_date, format, status,
			file_url, country, currency, requested_by, metadata, cbn_license_number,
			regulatory_category, created_at, updated_at
		FROM report
		WHERE reference = $1
	`

	var r Report
	err := s.db.QueryRowContext(ctx, query, reference).Scan(
		&r.ID,
		&r.Reference,
		&r.ReportType,
		&r.FromDate,
		&r.ToDate,
		&r.Format,
		&r.Status,
		&r.FileURL,
		&r.Country,
		&r.Currency,
		&r.RequestedBy,
		&r.Metadata,
		&r.CBNLicenseNumber,
		&r.RegulatoryCategory,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrReportNotFound
		}
		return nil, err
	}

	return &r, nil
}

// list retrieves a paginated list of reports.
func (s *Service) list(ctx context.Context, filter Filter) ([]Report, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.ReportType != nil {
		conditions = append(conditions, fmt.Sprintf("report_type = $%d", argIdx))
		args = append(args, *filter.ReportType)
		argIdx++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}

	if filter.Country != nil {
		conditions = append(conditions, fmt.Sprintf("country = $%d", argIdx))
		args = append(args, *filter.Country)
		argIdx++
	}

	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("from_date >= $%d", argIdx))
		args = append(args, *filter.FromDate)
		argIdx++
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("to_date <= $%d", argIdx))
		args = append(args, *filter.ToDate)
		argIdx++
	}

	if filter.RequestedBy != nil {
		conditions = append(conditions, fmt.Sprintf("requested_by = $%d", argIdx))
		args = append(args, *filter.RequestedBy)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM report " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, reference, report_type, from_date, to_date, format, status,
			file_url, country, currency, requested_by, metadata, cbn_license_number,
			regulatory_category, created_at, updated_at
		FROM report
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

	var reports []Report
	for rows.Next() {
		var r Report
		if err := rows.Scan(
			&r.ID,
			&r.Reference,
			&r.ReportType,
			&r.FromDate,
			&r.ToDate,
			&r.Format,
			&r.Status,
			&r.FileURL,
			&r.Country,
			&r.Currency,
			&r.RequestedBy,
			&r.Metadata,
			&r.CBNLicenseNumber,
			&r.RegulatoryCategory,
			&r.CreatedAt,
			&r.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		reports = append(reports, r)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return reports, total, nil
}

// update updates a report record.
func (s *Service) update(ctx context.Context, id int64, params UpdateReportParams) (*Report, error) {
	var setClauses []string
	var args []any
	argIdx := 1

	if params.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *params.Status)
		argIdx++
	}

	if params.FileURL != nil {
		setClauses = append(setClauses, fmt.Sprintf("file_url = $%d", argIdx))
		args = append(args, *params.FileURL)
		argIdx++
	}

	if params.Metadata != nil {
		setClauses = append(setClauses, fmt.Sprintf("metadata = $%d", argIdx))
		args = append(args, params.Metadata)
		argIdx++
	}

	if len(setClauses) == 0 {
		return s.get(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE report
		SET %s
		WHERE id = $%d
		RETURNING id, reference, report_type, from_date, to_date, format, status,
			file_url, country, currency, requested_by, metadata, cbn_license_number,
			regulatory_category, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIdx)

	var r Report
	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&r.ID,
		&r.Reference,
		&r.ReportType,
		&r.FromDate,
		&r.ToDate,
		&r.Format,
		&r.Status,
		&r.FileURL,
		&r.Country,
		&r.Currency,
		&r.RequestedBy,
		&r.Metadata,
		&r.CBNLicenseNumber,
		&r.RegulatoryCategory,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrReportNotFound
		}
		return nil, err
	}

	return &r, nil
}

// getTrialBalanceData retrieves trial balance data from the general ledger.
func (s *Service) getTrialBalanceData(ctx context.Context, fromDate, toDate time.Time, currency string) ([]TrialBalanceAccount, error) {
	query := `
		SELECT
			a.code,
			a.name,
			a.type,
			COALESCE(SUM(CASE WHEN gl.entry_type = 'debit' THEN gl.amount ELSE 0 END), 0) as debit,
			COALESCE(SUM(CASE WHEN gl.entry_type = 'credit' THEN gl.amount ELSE 0 END), 0) as credit
		FROM account a
		LEFT JOIN general_ledger gl ON a.id = gl.account_id
			AND gl.created_at >= $1
			AND gl.created_at <= $2
			AND ($3 = '' OR gl.currency = $3)
		WHERE a.is_active = true
		GROUP BY a.code, a.name, a.type
		HAVING COALESCE(SUM(CASE WHEN gl.entry_type = 'debit' THEN gl.amount ELSE 0 END), 0) > 0
			OR COALESCE(SUM(CASE WHEN gl.entry_type = 'credit' THEN gl.amount ELSE 0 END), 0) > 0
		ORDER BY a.code
	`

	rows, err := s.db.QueryContext(ctx, query, fromDate, toDate, currency)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []TrialBalanceAccount
	for rows.Next() {
		var acc TrialBalanceAccount
		if err := rows.Scan(
			&acc.AccountCode,
			&acc.AccountName,
			&acc.AccountType,
			&acc.Debit,
			&acc.Credit,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, acc)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return accounts, nil
}

// getGLBalancesByType retrieves GL balances grouped by account type.
func (s *Service) getGLBalancesByType(ctx context.Context, accountTypes []string, asOfDate time.Time, currency string) ([]AccountDetail, error) {
	query := `
		SELECT
			a.code,
			a.name,
			COALESCE(SUM(CASE WHEN gl.entry_type = 'debit' THEN gl.amount ELSE -gl.amount END), 0) as balance
		FROM account a
		LEFT JOIN general_ledger gl ON a.id = gl.account_id
			AND gl.created_at <= $1
			AND ($2 = '' OR gl.currency = $2)
		WHERE a.is_active = true
			AND a.type = ANY($3)
		GROUP BY a.code, a.name
		HAVING COALESCE(SUM(CASE WHEN gl.entry_type = 'debit' THEN gl.amount ELSE -gl.amount END), 0) != 0
		ORDER BY a.code
	`

	rows, err := s.db.QueryContext(ctx, query, asOfDate, currency, accountTypes)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []AccountDetail
	for rows.Next() {
		var acc AccountDetail
		if err := rows.Scan(
			&acc.Code,
			&acc.Name,
			&acc.Amount,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, acc)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return accounts, nil
}

// getIncomeStatementData retrieves income statement data from the general ledger.
func (s *Service) getIncomeStatementData(ctx context.Context, fromDate, toDate time.Time, currency string) (map[string][]AccountDetail, error) {
	query := `
		SELECT
			a.type,
			a.code,
			a.name,
			COALESCE(SUM(CASE WHEN gl.entry_type = 'credit' THEN gl.amount ELSE -gl.amount END), 0) as balance
		FROM account a
		LEFT JOIN general_ledger gl ON a.id = gl.account_id
			AND gl.created_at >= $1
			AND gl.created_at <= $2
			AND ($3 = '' OR gl.currency = $3)
		WHERE a.is_active = true
			AND a.type IN ('revenue', 'expense', 'cost_of_sales')
		GROUP BY a.type, a.code, a.name
		HAVING COALESCE(SUM(CASE WHEN gl.entry_type = 'credit' THEN gl.amount ELSE -gl.amount END), 0) != 0
		ORDER BY a.type, a.code
	`

	rows, err := s.db.QueryContext(ctx, query, fromDate, toDate, currency)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string][]AccountDetail)
	for rows.Next() {
		var accountType string
		var acc AccountDetail
		if err := rows.Scan(
			&accountType,
			&acc.Code,
			&acc.Name,
			&acc.Amount,
		); err != nil {
			return nil, err
		}
		result[accountType] = append(result[accountType], acc)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

// getTransactionVolumeData retrieves transaction volume data.
func (s *Service) getTransactionVolumeData(ctx context.Context, fromDate, toDate time.Time) (*TransactionVolumeReport, error) {
	// Get total count and amount
	totalQuery := `
		SELECT
			COUNT(*),
			COALESCE(SUM(amount), 0),
			COUNT(CASE WHEN status = 'completed' THEN 1 END)::float / NULLIF(COUNT(*), 0)::float * 100
		FROM transaction
		WHERE created_at >= $1 AND created_at <= $2 AND anchor_reference IS NULL
	`

	var totalCount int64
	var totalAmount decimal.Decimal
	var successRate sql.NullFloat64
	if err := s.db.QueryRowContext(ctx, totalQuery, fromDate, toDate).Scan(
		&totalCount,
		&totalAmount,
		&successRate,
	); err != nil {
		return nil, err
	}

	// Get breakdown by type
	breakdownQuery := `
		SELECT
			type,
			COUNT(*) as count,
			COALESCE(SUM(amount), 0) as amount,
			COALESCE(AVG(amount), 0) as average_amount,
			COUNT(CASE WHEN status = 'completed' THEN 1 END)::float / NULLIF(COUNT(*), 0)::float * 100 as success_rate
		FROM transaction
		WHERE created_at >= $1 AND created_at <= $2 AND anchor_reference IS NULL
		GROUP BY type
		ORDER BY count DESC
	`

	rows, err := s.db.QueryContext(ctx, breakdownQuery, fromDate, toDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var breakdown []TransactionTypeBreakdown
	for rows.Next() {
		var b TransactionTypeBreakdown
		var rate sql.NullFloat64
		if err := rows.Scan(
			&b.Type,
			&b.Count,
			&b.Amount,
			&b.AverageAmount,
			&rate,
		); err != nil {
			return nil, err
		}
		if rate.Valid {
			b.SuccessRate = decimal.NewFromFloat(rate.Float64)
		}
		breakdown = append(breakdown, b)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	sr := decimal.Zero
	if successRate.Valid {
		sr = decimal.NewFromFloat(successRate.Float64)
	}

	return &TransactionVolumeReport{
		FromDate:    fromDate,
		ToDate:      toDate,
		TotalCount:  totalCount,
		TotalAmount: totalAmount,
		ByType:      breakdown,
		SuccessRate: sr,
	}, nil
}
