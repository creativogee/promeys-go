package statement

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/shopspring/decimal"
)

// generateCustomerStatement generates a statement for a customer.
func (s *Service) generateCustomerStatement(ctx context.Context, params GenerateParams) (*StatementDetail, error) {
	// Get wallet and account info
	walletInfo, err := s.getCustomerWalletInfo(ctx, params.OwnerID, params.Currency)
	if err != nil {
		return nil, err
	}

	// Get ledger entries for the period
	entries, err := s.getCustomerLedgerEntries(ctx, params.OwnerID, params.Currency, params.PeriodStart, params.PeriodEnd)
	if err != nil {
		return nil, err
	}

	// Calculate statement metrics
	openingBalance, closingBalance, totalCredits, totalDebits := s.calculateMetrics(entries)

	// Generate reference
	reference := fmt.Sprintf("STM-%s", idgen.New())

	// Create metadata
	metadata, _ := json.Marshal(map[string]any{
		"account_name":   walletInfo.AccountName,
		"account_number": walletInfo.AccountNumber,
	})

	now := time.Now()

	// Create statement record
	stmt := &Statement{
		Reference:        reference,
		OwnerID:          params.OwnerID,
		OwnerType:        OwnerTypeCustomer,
		WalletID:         walletInfo.WalletID,
		PeriodStart:      params.PeriodStart,
		PeriodEnd:        params.PeriodEnd,
		OpeningBalance:   openingBalance,
		ClosingBalance:   closingBalance,
		TotalCredits:     totalCredits,
		TotalDebits:      totalDebits,
		TransactionCount: len(entries),
		Currency:         params.Currency,
		Country:          walletInfo.Country,
		Format:           params.Format,
		Status:           StatementStatusGenerated,
		Metadata:         metadata,
		GeneratedAt:      &now,
		RequestedBy:      params.RequestedBy,
	}

	// Save to database
	if err := s.createCustomerStatement(ctx, stmt); err != nil {
		return nil, err
	}

	// Convert entries to statement lines
	lines := s.convertToStatementLines(entries)

	return &StatementDetail{
		Statement: stmt,
		Lines:     lines,
	}, nil
}

// generateBusinessStatement generates a statement for a business.
func (s *Service) generateBusinessStatement(ctx context.Context, params GenerateParams) (*StatementDetail, error) {
	// Get wallet and account info
	walletInfo, err := s.getBusinessWalletInfo(ctx, params.OwnerID, params.Currency)
	if err != nil {
		return nil, err
	}

	// Get ledger entries for the period
	entries, err := s.getBusinessLedgerEntries(ctx, params.OwnerID, params.Currency, params.PeriodStart, params.PeriodEnd)
	if err != nil {
		return nil, err
	}

	// Calculate statement metrics
	openingBalance, closingBalance, totalCredits, totalDebits := s.calculateMetrics(entries)

	// Generate reference
	reference := fmt.Sprintf("STM-%s", idgen.New())

	// Create metadata
	metadata, _ := json.Marshal(map[string]any{
		"account_name":   walletInfo.AccountName,
		"account_number": walletInfo.AccountNumber,
	})

	now := time.Now()

	// Create statement record
	stmt := &Statement{
		Reference:        reference,
		OwnerID:          params.OwnerID,
		OwnerType:        OwnerTypeBusiness,
		WalletID:         walletInfo.WalletID,
		PeriodStart:      params.PeriodStart,
		PeriodEnd:        params.PeriodEnd,
		OpeningBalance:   openingBalance,
		ClosingBalance:   closingBalance,
		TotalCredits:     totalCredits,
		TotalDebits:      totalDebits,
		TransactionCount: len(entries),
		Currency:         params.Currency,
		Country:          walletInfo.Country,
		Format:           params.Format,
		Status:           StatementStatusGenerated,
		Metadata:         metadata,
		GeneratedAt:      &now,
		RequestedBy:      params.RequestedBy,
	}

	// Save to database
	if err := s.createBusinessStatement(ctx, stmt); err != nil {
		return nil, err
	}

	// Convert entries to statement lines
	lines := s.convertToStatementLines(entries)

	return &StatementDetail{
		Statement: stmt,
		Lines:     lines,
	}, nil
}

// walletInfo contains wallet information for statement generation.
type walletInfo struct {
	WalletID      int64
	AccountName   string
	AccountNumber string
	Country       string
}

// getCustomerWalletInfo retrieves wallet info for a customer.
func (s *Service) getCustomerWalletInfo(ctx context.Context, customerID, currency string) (*walletInfo, error) {
	query := `
		SELECT w.id, COALESCE(c.first_name || ' ' || c.last_name, c.first_name, ''),
			COALESCE(a.account_number, ''), COALESCE(c.country, 'NG')
		FROM customer_wallet w
		LEFT JOIN customer c ON w.customer_id = c.customer_id
		LEFT JOIN account a ON a.customer_id = c.customer_id AND a.currency = w.currency
		WHERE w.customer_id = $1 AND w.currency = $2
	`

	var info walletInfo
	err := s.db.QueryRowContext(ctx, query, customerID, currency).Scan(
		&info.WalletID,
		&info.AccountName,
		&info.AccountNumber,
		&info.Country,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrWalletNotFound
		}
		return nil, err
	}

	return &info, nil
}

// getBusinessWalletInfo retrieves wallet info for a business.
func (s *Service) getBusinessWalletInfo(ctx context.Context, businessID, currency string) (*walletInfo, error) {
	query := `
		SELECT w.id, COALESCE(b.business_name, ''),
			COALESCE(a.account_number, ''), COALESCE(b.country, 'NG')
		FROM business_wallet w
		LEFT JOIN business b ON w.business_id = b.business_id
		LEFT JOIN account a ON a.business_id = b.business_id AND a.currency = w.currency
		WHERE w.business_id = $1 AND w.currency = $2
	`

	var info walletInfo
	err := s.db.QueryRowContext(ctx, query, businessID, currency).Scan(
		&info.WalletID,
		&info.AccountName,
		&info.AccountNumber,
		&info.Country,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrWalletNotFound
		}
		return nil, err
	}

	return &info, nil
}

// ledgerEntry represents a wallet ledger entry.
type ledgerEntry struct {
	ID              int64
	TransactionDate time.Time
	TransactionType string
	Reference       string
	Narration       *string
	DebitAmount     decimal.Decimal
	CreditAmount    decimal.Decimal
	BalanceBefore   decimal.Decimal
	BalanceAfter    decimal.Decimal
}

// getCustomerLedgerEntries retrieves ledger entries for a customer wallet.
func (s *Service) getCustomerLedgerEntries(ctx context.Context, customerID, currency string, periodStart, periodEnd time.Time) ([]ledgerEntry, error) {
	query := `
		SELECT id, transaction_date, transaction_type, reference, narration,
			debit_amount, credit_amount, balance_before, balance_after
		FROM customer_wallet_ledger
		WHERE customer_id = $1 AND currency = $2
			AND transaction_date >= $3 AND transaction_date <= $4
		ORDER BY transaction_date ASC, id ASC
	`

	rows, err := s.db.QueryContext(ctx, query, customerID, currency, periodStart, periodEnd)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []ledgerEntry
	for rows.Next() {
		var e ledgerEntry
		if err := rows.Scan(
			&e.ID,
			&e.TransactionDate,
			&e.TransactionType,
			&e.Reference,
			&e.Narration,
			&e.DebitAmount,
			&e.CreditAmount,
			&e.BalanceBefore,
			&e.BalanceAfter,
		); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}

	return entries, rows.Err()
}

// getBusinessLedgerEntries retrieves ledger entries for a business wallet.
func (s *Service) getBusinessLedgerEntries(ctx context.Context, businessID, currency string, periodStart, periodEnd time.Time) ([]ledgerEntry, error) {
	query := `
		SELECT id, transaction_date, transaction_type, reference, narration,
			debit_amount, credit_amount, balance_before, balance_after
		FROM business_wallet_ledger
		WHERE business_id = $1 AND currency = $2
			AND transaction_date >= $3 AND transaction_date <= $4
		ORDER BY transaction_date ASC, id ASC
	`

	rows, err := s.db.QueryContext(ctx, query, businessID, currency, periodStart, periodEnd)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []ledgerEntry
	for rows.Next() {
		var e ledgerEntry
		if err := rows.Scan(
			&e.ID,
			&e.TransactionDate,
			&e.TransactionType,
			&e.Reference,
			&e.Narration,
			&e.DebitAmount,
			&e.CreditAmount,
			&e.BalanceBefore,
			&e.BalanceAfter,
		); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}

	return entries, rows.Err()
}

// calculateMetrics calculates statement metrics from ledger entries.
func (s *Service) calculateMetrics(entries []ledgerEntry) (openingBalance, closingBalance, totalCredits, totalDebits decimal.Decimal) {
	if len(entries) == 0 {
		return decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero
	}

	// Opening balance is the balance before the first transaction
	openingBalance = entries[0].BalanceBefore

	// Closing balance is the balance after the last transaction
	closingBalance = entries[len(entries)-1].BalanceAfter

	// Standard banking convention on the wallet sub-ledgers (Phase 5 hardening):
	//   credit_amount > 0 = money in  (deposit / credit to the customer)
	//   debit_amount  > 0 = money out (withdrawal / debit from the customer)
	// This mirrors the GL direction on the credit-normal control account 2.01.00X,
	// so totalCredits/totalDebits below carry their standard banking meaning.
	for _, e := range entries {
		totalCredits = totalCredits.Add(e.CreditAmount)
		totalDebits = totalDebits.Add(e.DebitAmount)
	}

	return openingBalance, closingBalance, totalCredits, totalDebits
}

// convertToStatementLines converts ledger entries to statement lines.
func (s *Service) convertToStatementLines(entries []ledgerEntry) []StatementLine {
	lines := make([]StatementLine, len(entries))

	for i, e := range entries {
		description := e.TransactionType
		if e.Narration != nil && *e.Narration != "" {
			description = *e.Narration
		}

		lines[i] = StatementLine{
			TransactionID:   fmt.Sprintf("%d", e.ID),
			TransactionDate: e.TransactionDate,
			ValueDate:       e.TransactionDate, // Same as transaction date for now
			Reference:       e.Reference,
			Description:     description,
			DebitAmount:     e.DebitAmount,
			CreditAmount:    e.CreditAmount,
			RunningBalance:  e.BalanceAfter,
			TransactionType: e.TransactionType,
		}
	}

	return lines
}

// createCustomerStatement creates a customer statement record.
func (s *Service) createCustomerStatement(ctx context.Context, stmt *Statement) error {
	query := `
		INSERT INTO statement (
			customer_id, reference, period_start, period_end,
			opening_balance, closing_balance, total_credits, total_debits,
			transaction_count, currency, country, format, status,
			file_url, metadata, generated_at, requested_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING id, created_at, updated_at
	`

	err := s.db.QueryRowContext(ctx, query,
		stmt.OwnerID,
		stmt.Reference,
		stmt.PeriodStart,
		stmt.PeriodEnd,
		stmt.OpeningBalance,
		stmt.ClosingBalance,
		stmt.TotalCredits,
		stmt.TotalDebits,
		stmt.TransactionCount,
		stmt.Currency,
		stmt.Country,
		stmt.Format,
		stmt.Status,
		stmt.FileURL,
		stmt.Metadata,
		stmt.GeneratedAt,
		stmt.RequestedBy,
	).Scan(&stmt.ID, &stmt.CreatedAt, &stmt.UpdatedAt)

	return err
}

// createBusinessStatement creates a business statement record.
func (s *Service) createBusinessStatement(ctx context.Context, stmt *Statement) error {
	query := `
		INSERT INTO statement (
			business_id, reference, period_start, period_end,
			opening_balance, closing_balance, total_credits, total_debits,
			transaction_count, currency, country, format, status,
			file_url, metadata, generated_at, requested_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING id, created_at, updated_at
	`

	err := s.db.QueryRowContext(ctx, query,
		stmt.OwnerID,
		stmt.Reference,
		stmt.PeriodStart,
		stmt.PeriodEnd,
		stmt.OpeningBalance,
		stmt.ClosingBalance,
		stmt.TotalCredits,
		stmt.TotalDebits,
		stmt.TransactionCount,
		stmt.Currency,
		stmt.Country,
		stmt.Format,
		stmt.Status,
		stmt.FileURL,
		stmt.Metadata,
		stmt.GeneratedAt,
		stmt.RequestedBy,
	).Scan(&stmt.ID, &stmt.CreatedAt, &stmt.UpdatedAt)

	return err
}

// getStatementByID retrieves a statement by ID.
func (s *Service) getStatementByID(ctx context.Context, id int64, ownerType OwnerType) (*Statement, error) {
	ownerCol := s.getOwnerColumn(ownerType)

	query := fmt.Sprintf(`
		SELECT id, %s, reference, period_start, period_end,
			opening_balance, closing_balance, total_credits, total_debits,
			transaction_count, currency, country, format, status,
			file_url, metadata, generated_at, requested_by, created_at, updated_at
		FROM statement
		WHERE id = $1 AND %s IS NOT NULL
	`, ownerCol, ownerCol)

	var stmt Statement
	var walletID sql.NullInt64
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&stmt.ID,
		&stmt.OwnerID,
		&stmt.Reference,
		&stmt.PeriodStart,
		&stmt.PeriodEnd,
		&stmt.OpeningBalance,
		&stmt.ClosingBalance,
		&stmt.TotalCredits,
		&stmt.TotalDebits,
		&stmt.TransactionCount,
		&stmt.Currency,
		&stmt.Country,
		&stmt.Format,
		&stmt.Status,
		&stmt.FileURL,
		&stmt.Metadata,
		&stmt.GeneratedAt,
		&stmt.RequestedBy,
		&stmt.CreatedAt,
		&stmt.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	stmt.OwnerType = ownerType
	if walletID.Valid {
		stmt.WalletID = walletID.Int64
	}

	return &stmt, nil
}

// getStatementByReference retrieves a statement by reference.
func (s *Service) getStatementByReference(ctx context.Context, reference string) (*Statement, error) {
	query := `
		SELECT id, customer_id, business_id, reference, period_start, period_end,
			opening_balance, closing_balance, total_credits, total_debits,
			transaction_count, currency, country, format, status,
			file_url, metadata, generated_at, requested_by, created_at, updated_at
		FROM statement
		WHERE reference = $1
	`

	var stmt Statement
	var customerID, businessID sql.NullString
	err := s.db.QueryRowContext(ctx, query, reference).Scan(
		&stmt.ID,
		&customerID,
		&businessID,
		&stmt.Reference,
		&stmt.PeriodStart,
		&stmt.PeriodEnd,
		&stmt.OpeningBalance,
		&stmt.ClosingBalance,
		&stmt.TotalCredits,
		&stmt.TotalDebits,
		&stmt.TransactionCount,
		&stmt.Currency,
		&stmt.Country,
		&stmt.Format,
		&stmt.Status,
		&stmt.FileURL,
		&stmt.Metadata,
		&stmt.GeneratedAt,
		&stmt.RequestedBy,
		&stmt.CreatedAt,
		&stmt.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if customerID.Valid {
		stmt.OwnerID = customerID.String
		stmt.OwnerType = OwnerTypeCustomer
	} else if businessID.Valid {
		stmt.OwnerID = businessID.String
		stmt.OwnerType = OwnerTypeBusiness
	}

	return &stmt, nil
}

// listStatements lists statements with filters.
func (s *Service) listStatements(ctx context.Context, filter Filter) ([]Statement, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	if filter.OwnerID != nil && filter.OwnerType != nil {
		ownerCol := s.getOwnerColumn(*filter.OwnerType)
		conditions = append(conditions, fmt.Sprintf("%s = $%d", ownerCol, argIndex))
		args = append(args, *filter.OwnerID)
		argIndex++
	}

	if filter.Currency != nil {
		conditions = append(conditions, fmt.Sprintf("currency = $%d", argIndex))
		args = append(args, *filter.Currency)
		argIndex++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}

	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIndex))
		args = append(args, *filter.FromDate)
		argIndex++
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIndex))
		args = append(args, *filter.ToDate)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM statement %s", whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []Statement{}, 0, nil
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, customer_id, business_id, reference, period_start, period_end,
			opening_balance, closing_balance, total_credits, total_debits,
			transaction_count, currency, country, format, status,
			file_url, metadata, generated_at, requested_by, created_at, updated_at
		FROM statement
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var statements []Statement
	for rows.Next() {
		var stmt Statement
		var customerID, businessID sql.NullString
		if err := rows.Scan(
			&stmt.ID,
			&customerID,
			&businessID,
			&stmt.Reference,
			&stmt.PeriodStart,
			&stmt.PeriodEnd,
			&stmt.OpeningBalance,
			&stmt.ClosingBalance,
			&stmt.TotalCredits,
			&stmt.TotalDebits,
			&stmt.TransactionCount,
			&stmt.Currency,
			&stmt.Country,
			&stmt.Format,
			&stmt.Status,
			&stmt.FileURL,
			&stmt.Metadata,
			&stmt.GeneratedAt,
			&stmt.RequestedBy,
			&stmt.CreatedAt,
			&stmt.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}

		if customerID.Valid {
			stmt.OwnerID = customerID.String
			stmt.OwnerType = OwnerTypeCustomer
		} else if businessID.Valid {
			stmt.OwnerID = businessID.String
			stmt.OwnerType = OwnerTypeBusiness
		}

		statements = append(statements, stmt)
	}

	return statements, total, rows.Err()
}

// getStatementLinesFromLedger retrieves statement lines from the ledger.
func (s *Service) getStatementLinesFromLedger(ctx context.Context, stmt *Statement) ([]StatementLine, error) {
	var entries []ledgerEntry
	var err error

	switch stmt.OwnerType {
	case OwnerTypeCustomer:
		entries, err = s.getCustomerLedgerEntries(ctx, stmt.OwnerID, stmt.Currency, stmt.PeriodStart, stmt.PeriodEnd)
	case OwnerTypeBusiness:
		entries, err = s.getBusinessLedgerEntries(ctx, stmt.OwnerID, stmt.Currency, stmt.PeriodStart, stmt.PeriodEnd)
	default:
		return nil, ErrInvalidOwnerType
	}

	if err != nil {
		return nil, err
	}

	return s.convertToStatementLines(entries), nil
}

// updateStatementStatus updates the status of a statement.
func (s *Service) updateStatementStatus(ctx context.Context, id int64, ownerType OwnerType, status StatementStatus, fileURL *string) error {
	ownerCol := s.getOwnerColumn(ownerType)

	query := fmt.Sprintf(`
		UPDATE statement
		SET status = $2, file_url = COALESCE($3, file_url), updated_at = NOW()
		WHERE id = $1 AND %s IS NOT NULL
	`, ownerCol)

	result, err := s.db.ExecContext(ctx, query, id, status, fileURL)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

// Helper methods

func (s *Service) getOwnerColumn(ownerType OwnerType) string {
	if ownerType == OwnerTypeBusiness {
		return "business_id"
	}
	return "customer_id"
}
