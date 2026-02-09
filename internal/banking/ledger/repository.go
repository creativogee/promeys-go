package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// listGL lists General Ledger entries with optional filtering.
func (s *Service) listGL(ctx context.Context, filter GLFilter) ([]GeneralLedgerEntry, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	if filter.AccountCode != nil {
		conditions = append(conditions, fmt.Sprintf("account_code = $%d", argIndex))
		args = append(args, *filter.AccountCode)
		argIndex++
	}
	if filter.AccountType != nil {
		conditions = append(conditions, fmt.Sprintf("account_type = $%d", argIndex))
		args = append(args, *filter.AccountType)
		argIndex++
	}
	if filter.AccountClass != nil {
		conditions = append(conditions, fmt.Sprintf("account_class = $%d", argIndex))
		args = append(args, *filter.AccountClass)
		argIndex++
	}
	if filter.Currency != nil {
		conditions = append(conditions, fmt.Sprintf("currency = $%d", argIndex))
		args = append(args, *filter.Currency)
		argIndex++
	}
	if filter.Country != nil {
		conditions = append(conditions, fmt.Sprintf("country = $%d", argIndex))
		args = append(args, *filter.Country)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count query
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM general_ledger %s`, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Data query
	query := fmt.Sprintf(`
		SELECT
			id, account_code, account_name, country, currency, exchange_rate,
			account_type, account_class, normal_balance, debit_balance, credit_balance,
			net_balance, transaction_count, last_journal_entry_id, last_journal_entry_line_id,
			last_updated_at, opening_balance_current_month, opening_balance_current_year
		FROM general_ledger
		%s
		ORDER BY account_code
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	entries := []GeneralLedgerEntry{}
	for rows.Next() {
		var entry GeneralLedgerEntry
		var exchangeRate sql.NullString
		var lastJournalEntryID, lastJournalEntryLineID sql.NullInt64
		var lastUpdatedAt sql.NullTime

		err := rows.Scan(
			&entry.ID, &entry.AccountCode, &entry.AccountName, &entry.Country,
			&entry.Currency, &exchangeRate, &entry.AccountType, &entry.AccountClass,
			&entry.NormalBalance, &entry.DebitBalance, &entry.CreditBalance,
			&entry.NetBalance, &entry.TransactionCount, &lastJournalEntryID,
			&lastJournalEntryLineID, &lastUpdatedAt, &entry.OpeningBalanceCurrentMonth,
			&entry.OpeningBalanceCurrentYear,
		)
		if err != nil {
			return nil, 0, err
		}

		if exchangeRate.Valid {
			rate, _ := decimal.NewFromString(exchangeRate.String)
			entry.ExchangeRate = &rate
		}
		if lastJournalEntryID.Valid {
			entry.LastJournalEntryID = &lastJournalEntryID.Int64
		}
		if lastJournalEntryLineID.Valid {
			entry.LastJournalEntryLineID = &lastJournalEntryLineID.Int64
		}
		if lastUpdatedAt.Valid {
			entry.LastUpdatedAt = &lastUpdatedAt.Time
		}

		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return entries, total, nil
}

// getGLByAccountCode retrieves a GL entry by account code and currency.
func (s *Service) getGLByAccountCode(ctx context.Context, accountCode, currency string) (*GeneralLedgerEntry, error) {
	query := `
		SELECT
			id, account_code, account_name, country, currency, exchange_rate,
			account_type, account_class, normal_balance, debit_balance, credit_balance,
			net_balance, transaction_count, last_journal_entry_id, last_journal_entry_line_id,
			last_updated_at, opening_balance_current_month, opening_balance_current_year
		FROM general_ledger
		WHERE account_code = $1 AND currency = $2
	`

	var entry GeneralLedgerEntry
	var exchangeRate sql.NullString
	var lastJournalEntryID, lastJournalEntryLineID sql.NullInt64
	var lastUpdatedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, query, accountCode, currency).Scan(
		&entry.ID, &entry.AccountCode, &entry.AccountName, &entry.Country,
		&entry.Currency, &exchangeRate, &entry.AccountType, &entry.AccountClass,
		&entry.NormalBalance, &entry.DebitBalance, &entry.CreditBalance,
		&entry.NetBalance, &entry.TransactionCount, &lastJournalEntryID,
		&lastJournalEntryLineID, &lastUpdatedAt, &entry.OpeningBalanceCurrentMonth,
		&entry.OpeningBalanceCurrentYear,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}

	if exchangeRate.Valid {
		rate, _ := decimal.NewFromString(exchangeRate.String)
		entry.ExchangeRate = &rate
	}
	if lastJournalEntryID.Valid {
		entry.LastJournalEntryID = &lastJournalEntryID.Int64
	}
	if lastJournalEntryLineID.Valid {
		entry.LastJournalEntryLineID = &lastJournalEntryLineID.Int64
	}
	if lastUpdatedAt.Valid {
		entry.LastUpdatedAt = &lastUpdatedAt.Time
	}

	return &entry, nil
}

// getTrialBalance generates a trial balance report.
func (s *Service) getTrialBalance(ctx context.Context, currency string) (*TrialBalance, error) {
	query := `
		SELECT
			account_code, account_name, account_type, account_class, normal_balance,
			debit_balance, credit_balance, net_balance
		FROM general_ledger
		WHERE currency = $1 AND (debit_balance != 0 OR credit_balance != 0)
		ORDER BY account_code
	`

	rows, err := s.db.QueryContext(ctx, query, currency)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []TrialBalanceEntry{}
	totalDebits := decimal.Zero
	totalCredits := decimal.Zero

	for rows.Next() {
		var entry TrialBalanceEntry

		err := rows.Scan(
			&entry.AccountCode, &entry.AccountName, &entry.AccountType,
			&entry.AccountClass, &entry.NormalBalance, &entry.DebitBalance,
			&entry.CreditBalance, &entry.NetBalance,
		)
		if err != nil {
			return nil, err
		}

		totalDebits = totalDebits.Add(entry.DebitBalance)
		totalCredits = totalCredits.Add(entry.CreditBalance)

		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &TrialBalance{
		Entries:      entries,
		TotalDebits:  totalDebits,
		TotalCredits: totalCredits,
		IsBalanced:   totalDebits.Equal(totalCredits),
		Timestamp:    time.Now(),
		Currency:     currency,
		Country:      "NG",
	}, nil
}

// getBalanceSheet generates a balance sheet report.
func (s *Service) getBalanceSheet(ctx context.Context, currency string) (*BalanceSheet, error) {
	query := `
		SELECT
			account_code, account_name, account_type, net_balance
		FROM general_ledger
		WHERE currency = $1 AND account_type IN ('asset', 'liability', 'equity')
		ORDER BY account_code
	`

	rows, err := s.db.QueryContext(ctx, query, currency)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	assets := []BalanceSheetSection{}
	liabilities := []BalanceSheetSection{}
	equity := []BalanceSheetSection{}
	totalAssets := decimal.Zero
	totalLiabilities := decimal.Zero
	totalEquity := decimal.Zero

	for rows.Next() {
		var accountCode, accountName, accountType string
		var netBalance decimal.Decimal

		err := rows.Scan(&accountCode, &accountName, &accountType, &netBalance)
		if err != nil {
			return nil, err
		}

		section := BalanceSheetSection{
			AccountCode: accountCode,
			AccountName: accountName,
			Balance:     netBalance,
		}

		switch accountType {
		case "asset":
			assets = append(assets, section)
			totalAssets = totalAssets.Add(netBalance)
		case "liability":
			liabilities = append(liabilities, section)
			totalLiabilities = totalLiabilities.Add(netBalance)
		case "equity":
			equity = append(equity, section)
			totalEquity = totalEquity.Add(netBalance)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &BalanceSheet{
		Assets:           assets,
		Liabilities:      liabilities,
		Equity:           equity,
		TotalAssets:      totalAssets,
		TotalLiabilities: totalLiabilities,
		TotalEquity:      totalEquity,
		IsBalanced:       totalAssets.Equal(totalLiabilities.Add(totalEquity)),
		Timestamp:        time.Now(),
		Currency:         currency,
	}, nil
}

// getIncomeStatement generates an income statement report.
func (s *Service) getIncomeStatement(ctx context.Context, currency string, periodStart, periodEnd time.Time) (*IncomeStatement, error) {
	// For income statement, we need to aggregate journal entries for the period
	// Revenue accounts (4.xx) and Expense accounts (5.xx)
	query := `
		SELECT
			jel.account_code,
			ca.account_name,
			ca.account_type,
			SUM(jel.credit_amount) - SUM(jel.debit_amount) as net_amount
		FROM journal_entry_line jel
		JOIN journal_entry je ON je.id = jel.journal_entry_id
		JOIN chart_of_account ca ON ca.account_code = jel.account_code
		WHERE je.entry_date >= $1
		  AND je.entry_date <= $2
		  AND jel.currency = $3
		  AND ca.account_type IN ('revenue', 'expense')
		GROUP BY jel.account_code, ca.account_name, ca.account_type
		HAVING SUM(jel.credit_amount) - SUM(jel.debit_amount) != 0
		ORDER BY jel.account_code
	`

	rows, err := s.db.QueryContext(ctx, query, periodStart, periodEnd, currency)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	revenue := []IncomeStatementLine{}
	expenses := []IncomeStatementLine{}
	totalRevenue := decimal.Zero
	totalExpenses := decimal.Zero

	for rows.Next() {
		var accountCode, accountName, accountType string
		var netAmount decimal.Decimal

		err := rows.Scan(&accountCode, &accountName, &accountType, &netAmount)
		if err != nil {
			return nil, err
		}

		line := IncomeStatementLine{
			AccountCode: accountCode,
			AccountName: accountName,
			Amount:      netAmount.Abs(),
		}

		switch accountType {
		case "revenue":
			revenue = append(revenue, line)
			totalRevenue = totalRevenue.Add(netAmount.Abs())
		case "expense":
			expenses = append(expenses, line)
			totalExpenses = totalExpenses.Add(netAmount.Abs())
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &IncomeStatement{
		Revenue:       revenue,
		Expenses:      expenses,
		TotalRevenue:  totalRevenue,
		TotalExpenses: totalExpenses,
		NetIncome:     totalRevenue.Sub(totalExpenses),
		Timestamp:     time.Now(),
		Currency:      currency,
		PeriodStart:   periodStart,
		PeriodEnd:     periodEnd,
	}, nil
}
