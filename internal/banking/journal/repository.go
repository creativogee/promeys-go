package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// rowQuerier is a minimal interface satisfied by both *postgres.DB and *postgres.Tx
// for SELECT post_journal_entry(...) calls.
type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// post calls the post_journal_entry() stored procedure.
func (s *Service) post(ctx context.Context, params PostParams) (*PostResult, error) {
	return s.postWith(ctx, s.db, params, postExtras{})
}

// postTx calls the post_journal_entry() stored procedure within a transaction.
func (s *Service) postTx(ctx context.Context, tx *postgres.Tx, params PostParams) (*PostResult, error) {
	return s.postWith(ctx, tx, params, postExtras{})
}

// postExtras carries the optional reversal-context arguments for post_journal_entry.
// Zero value means "this is a forward posting".
type postExtras struct {
	IsReversal      bool
	ReversedEntryID *int64
	ReversalReason  *string
}

// postWith is the single underlying call site for the post_journal_entry stored
// procedure. It accepts both a direct DB handle and a transaction handle (via the
// rowQuerier interface) and forwards the reversal-context arguments added in
// Phase 5. Trailing args use the function's defaults when IsReversal is false.
func (s *Service) postWith(ctx context.Context, q rowQuerier, params PostParams, extras postExtras) (*PostResult, error) {
	linesJSON, err := json.Marshal(params.Lines)
	if err != nil {
		return nil, fmt.Errorf("marshal lines: %w", err)
	}

	var metadataJSON []byte
	if params.Metadata != nil {
		metadataJSON, err = json.Marshal(params.Metadata)
		if err != nil {
			return nil, fmt.Errorf("marshal metadata: %w", err)
		}
	}

	query := `SELECT post_journal_entry($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

	var resultJSON []byte
	err = q.QueryRowContext(ctx, query,
		params.Reference,
		params.TransactionType,
		params.Narration,
		linesJSON,
		params.PostedBy,
		metadataJSON,
		params.PostingRuleID,
		params.PostingRuleVersion,
		extras.IsReversal,
		extras.ReversedEntryID,
		extras.ReversalReason,
	).Scan(&resultJSON)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.ConstraintName == "uq_je_reference" {
				return nil, ErrDuplicateReference
			}
		}
		return nil, err
	}

	var result struct {
		Success        bool            `json:"success"`
		JournalEntryID *int64          `json:"journal_entry_id"`
		EntryNumber    *string         `json:"entry_number"`
		TotalDebits    decimal.Decimal `json:"total_debits"`
		TotalCredits   decimal.Decimal `json:"total_credits"`
		PostedAt       *time.Time      `json:"posted_at"`
		Error          *string         `json:"error"`
		Reference      *string         `json:"reference"`
	}

	if err := json.Unmarshal(resultJSON, &result); err != nil {
		return nil, fmt.Errorf("unmarshal result: %w", err)
	}

	if !result.Success && result.Error != nil {
		errMsg := *result.Error
		if strings.Contains(errMsg, "wallet not found") {
			return nil, ErrWalletNotFound
		}
		if strings.Contains(errMsg, "Pocket ID not found") {
			return nil, ErrPocketNotFound
		}
		if strings.Contains(errMsg, "not balanced") {
			return nil, ErrUnbalanced
		}
	}

	return &PostResult{
		Success:        result.Success,
		JournalEntryID: result.JournalEntryID,
		EntryNumber:    result.EntryNumber,
		TotalDebits:    result.TotalDebits,
		TotalCredits:   result.TotalCredits,
		PostedAt:       result.PostedAt,
		Error:          result.Error,
	}, nil
}

// reverseLockOriginal looks up the original journal_entry, validates it can be reversed,
// and returns its core fields (status / is_reversal / existing reversal pointer / reference).
// FOR UPDATE locks the row inside the caller's transaction so no concurrent reversal sneaks in.
type originalEntryLock struct {
	ID                   int64
	Reference            string
	Status               Status
	IsReversal           bool
	ExistingReversalID   *int64
}

func (s *Service) lockOriginalForReversal(ctx context.Context, tx *postgres.Tx, entryID int64) (*originalEntryLock, error) {
	const q = `
		SELECT
			je.id,
			je.reference,
			je.status,
			je.is_reversal,
			(SELECT rev.id FROM journal_entry rev WHERE rev.reversed_entry_id = je.id LIMIT 1) AS existing_reversal_id
		FROM journal_entry je
		WHERE je.id = $1
		FOR UPDATE
	`
	var (
		out                originalEntryLock
		statusStr          string
		existingReversalID sql.NullInt64
	)
	err := tx.QueryRowContext(ctx, q, entryID).Scan(
		&out.ID, &out.Reference, &statusStr, &out.IsReversal, &existingReversalID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	out.Status = Status(statusStr)
	if existingReversalID.Valid {
		id := existingReversalID.Int64
		out.ExistingReversalID = &id
	}
	return &out, nil
}

// markEntryReversed flips the original journal_entry.status to 'reversed'. The
// chk_je_reversal_link constraint is unaffected because the original keeps
// is_reversal=FALSE and reversed_entry_id=NULL — only the status changes.
func (s *Service) markEntryReversed(ctx context.Context, tx *postgres.Tx, entryID int64) error {
	const q = `UPDATE journal_entry SET status = 'reversed', updated_at = NOW() WHERE id = $1`
	_, err := tx.ExecContext(ctx, q, entryID)
	return err
}

// getEntry retrieves a journal entry by ID.
func (s *Service) getEntry(ctx context.Context, id int64) (*Entry, error) {
	query := `
		SELECT
			id, entry_number, reference, entry_date, posting_date, value_date,
			transaction_type, source_system, narration, total_debit_amount, total_credit_amount,
			country, currency, exchange_rate, status, is_reversal, reversed_entry_id,
			reversal_reason, posted_by, approved_by, approved_at, posting_rule_id,
			posting_rule_version, metadata, created_at, updated_at
		FROM journal_entry
		WHERE id = $1
	`

	var entry Entry
	var exchangeRate, approvedAt sql.NullString
	var reversedEntryID, postingRuleID sql.NullInt64
	var postingRuleVersion sql.NullInt32
	var reversalReason, approvedBy sql.NullString
	var metadata []byte

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&entry.ID, &entry.EntryNumber, &entry.Reference, &entry.EntryDate,
		&entry.PostingDate, &entry.ValueDate, &entry.TransactionType,
		&entry.SourceSystem, &entry.Narration, &entry.TotalDebitAmount,
		&entry.TotalCreditAmount, &entry.Country, &entry.Currency,
		&exchangeRate, &entry.Status, &entry.IsReversal, &reversedEntryID,
		&reversalReason, &entry.PostedBy, &approvedBy, &approvedAt,
		&postingRuleID, &postingRuleVersion, &metadata, &entry.CreatedAt, &entry.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if exchangeRate.Valid {
		rate, _ := decimal.NewFromString(exchangeRate.String)
		entry.ExchangeRate = &rate
	}
	if reversedEntryID.Valid {
		entry.ReversedEntryID = &reversedEntryID.Int64
	}
	if reversalReason.Valid {
		entry.ReversalReason = &reversalReason.String
	}
	if approvedBy.Valid {
		entry.ApprovedBy = &approvedBy.String
	}
	if approvedAt.Valid {
		t, _ := time.Parse(time.RFC3339, approvedAt.String)
		entry.ApprovedAt = &t
	}
	if postingRuleID.Valid {
		entry.PostingRuleID = &postingRuleID.Int64
	}
	if postingRuleVersion.Valid {
		v := int(postingRuleVersion.Int32)
		entry.PostingRuleVersion = &v
	}
	entry.Metadata = metadata

	return &entry, nil
}

// getEntryByReference retrieves a journal entry by reference.
func (s *Service) getEntryByReference(ctx context.Context, reference string) (*Entry, error) {
	query := `SELECT id FROM journal_entry WHERE reference = $1`

	var id int64
	err := s.db.QueryRowContext(ctx, query, reference).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return s.getEntry(ctx, id)
}

// getEntryByEntryNumber retrieves a journal entry by entry number.
func (s *Service) getEntryByEntryNumber(ctx context.Context, entryNumber string) (*Entry, error) {
	query := `SELECT id FROM journal_entry WHERE entry_number = $1`

	var id int64
	err := s.db.QueryRowContext(ctx, query, entryNumber).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return s.getEntry(ctx, id)
}

// listEntries lists journal entries with optional filtering.
func (s *Service) listEntries(ctx context.Context, filter Filter) ([]Entry, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	if filter.Reference != nil {
		conditions = append(conditions, fmt.Sprintf("reference = $%d", argIndex))
		args = append(args, *filter.Reference)
		argIndex++
	}
	if filter.TransactionType != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_type = $%d", argIndex))
		args = append(args, *filter.TransactionType)
		argIndex++
	}
	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}
	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("entry_date >= $%d", argIndex))
		args = append(args, *filter.FromDate)
		argIndex++
	}
	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("entry_date <= $%d", argIndex))
		args = append(args, *filter.ToDate)
		argIndex++
	}
	if filter.CustomerID != nil {
		conditions = append(conditions, fmt.Sprintf("id IN (SELECT journal_entry_id FROM journal_entry_line WHERE customer_id = $%d)", argIndex))
		args = append(args, *filter.CustomerID)
		argIndex++
	}
	if filter.BusinessID != nil {
		conditions = append(conditions, fmt.Sprintf("id IN (SELECT journal_entry_id FROM journal_entry_line WHERE business_id = $%d)", argIndex))
		args = append(args, *filter.BusinessID)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count query
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM journal_entry %s`, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Data query
	query := fmt.Sprintf(`
		SELECT
			id, entry_number, reference, entry_date, posting_date, value_date,
			transaction_type, source_system, narration, total_debit_amount, total_credit_amount,
			country, currency, exchange_rate, status, is_reversal, reversed_entry_id,
			reversal_reason, posted_by, approved_by, approved_at, posting_rule_id,
			posting_rule_version, metadata, created_at, updated_at
		FROM journal_entry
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

	entries := []Entry{}
	for rows.Next() {
		var entry Entry
		var exchangeRate, approvedAt sql.NullString
		var reversedEntryID, postingRuleID sql.NullInt64
		var postingRuleVersion sql.NullInt32
		var reversalReason, approvedBy sql.NullString
		var metadata []byte

		err := rows.Scan(
			&entry.ID, &entry.EntryNumber, &entry.Reference, &entry.EntryDate,
			&entry.PostingDate, &entry.ValueDate, &entry.TransactionType,
			&entry.SourceSystem, &entry.Narration, &entry.TotalDebitAmount,
			&entry.TotalCreditAmount, &entry.Country, &entry.Currency,
			&exchangeRate, &entry.Status, &entry.IsReversal, &reversedEntryID,
			&reversalReason, &entry.PostedBy, &approvedBy, &approvedAt,
			&postingRuleID, &postingRuleVersion, &metadata, &entry.CreatedAt, &entry.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if exchangeRate.Valid {
			rate, _ := decimal.NewFromString(exchangeRate.String)
			entry.ExchangeRate = &rate
		}
		if reversedEntryID.Valid {
			entry.ReversedEntryID = &reversedEntryID.Int64
		}
		if reversalReason.Valid {
			entry.ReversalReason = &reversalReason.String
		}
		if approvedBy.Valid {
			entry.ApprovedBy = &approvedBy.String
		}
		if approvedAt.Valid {
			t, _ := time.Parse(time.RFC3339, approvedAt.String)
			entry.ApprovedAt = &t
		}
		if postingRuleID.Valid {
			entry.PostingRuleID = &postingRuleID.Int64
		}
		if postingRuleVersion.Valid {
			v := int(postingRuleVersion.Int32)
			entry.PostingRuleVersion = &v
		}
		entry.Metadata = metadata

		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return entries, total, nil
}

// getLines retrieves lines for a journal entry.
func (s *Service) getLines(ctx context.Context, journalEntryID int64) ([]Line, error) {
	query := `
		SELECT
			id, journal_entry_id, line_number, account_code, debit_amount, credit_amount,
			balance_after_posting, customer_id, business_id, country, currency,
			exchange_rate, line_narration, cost_center, metadata, created_at
		FROM journal_entry_line
		WHERE journal_entry_id = $1
		ORDER BY line_number
	`

	rows, err := s.db.QueryContext(ctx, query, journalEntryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lines := []Line{}
	for rows.Next() {
		var line Line
		var balanceAfterPosting, exchangeRate sql.NullString
		var customerID, businessID, lineNarration, costCenter sql.NullString
		var metadata []byte

		err := rows.Scan(
			&line.ID, &line.JournalEntryID, &line.LineNumber, &line.AccountCode,
			&line.DebitAmount, &line.CreditAmount, &balanceAfterPosting,
			&customerID, &businessID, &line.Country, &line.Currency,
			&exchangeRate, &lineNarration, &costCenter, &metadata, &line.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if balanceAfterPosting.Valid {
			bal, _ := decimal.NewFromString(balanceAfterPosting.String)
			line.BalanceAfterPosting = &bal
		}
		if exchangeRate.Valid {
			rate, _ := decimal.NewFromString(exchangeRate.String)
			line.ExchangeRate = &rate
		}
		if customerID.Valid {
			line.CustomerID = &customerID.String
		}
		if businessID.Valid {
			line.BusinessID = &businessID.String
		}
		if lineNarration.Valid {
			line.LineNarration = &lineNarration.String
		}
		if costCenter.Valid {
			line.CostCenter = &costCenter.String
		}
		line.Metadata = metadata

		lines = append(lines, line)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

// traceEntry traces a journal entry through the system.
func (s *Service) traceEntry(ctx context.Context, id int64) (*TraceResult, error) {
	// Get the journal entry with lines
	entry, err := s.getEntry(ctx, id)
	if err != nil {
		return nil, err
	}

	lines, err := s.getLines(ctx, id)
	if err != nil {
		return nil, err
	}
	entry.Lines = lines

	trace := &TraceResult{
		JournalEntry:        *entry,
		GeneralLedgerImpact: []GLImpact{},
		WalletLedgerEntries: []WalletLedgerEntry{},
		Transactions:        []TransactionLink{},
		ReversalChain:       []ReversalInfo{},
	}

	// Get GL impact for each line
	for _, line := range lines {
		var accountName, accountType string
		err := s.db.QueryRowContext(ctx,
			`SELECT account_name, account_type FROM chart_of_account WHERE account_code = $1`,
			line.AccountCode,
		).Scan(&accountName, &accountType)
		if err != nil {
			accountName = "Unknown"
			accountType = "unknown"
		}

		// Get GL balance before/after from general_ledger if applicable
		var balanceBefore, balanceAfter decimal.Decimal
		if line.BalanceAfterPosting != nil {
			balanceAfter = *line.BalanceAfterPosting
			// Calculate before based on the posting
			if line.DebitAmount.GreaterThan(decimal.Zero) {
				balanceBefore = balanceAfter.Sub(line.DebitAmount)
			} else {
				balanceBefore = balanceAfter.Add(line.CreditAmount)
			}
		}

		glImpact := GLImpact{
			AccountCode:   line.AccountCode,
			AccountName:   accountName,
			AccountType:   accountType,
			DebitAmount:   line.DebitAmount,
			CreditAmount:  line.CreditAmount,
			BalanceBefore: balanceBefore,
			BalanceAfter:  balanceAfter,
		}
		trace.GeneralLedgerImpact = append(trace.GeneralLedgerImpact, glImpact)
	}

	// Get wallet ledger entries related to this journal entry
	walletQuery := `
		SELECT
			w.id, w.wallet_id, w.customer_id as owner_id, w.currency,
			w.transaction_date, w.transaction_type, w.debit_amount, w.credit_amount,
			w.balance_before, w.balance_after, w.journal_entry_line_id,
			w.reference, 'customer' as owner_type
		FROM customer_wallet_ledger w
		WHERE w.journal_entry_id = $1
		UNION ALL
		SELECT
			w.id, w.wallet_id, w.business_id as owner_id, w.currency,
			w.transaction_date, w.transaction_type, w.debit_amount, w.credit_amount,
			w.balance_before, w.balance_after, w.journal_entry_line_id,
			w.reference, 'business' as owner_type
		FROM business_wallet_ledger w
		WHERE w.journal_entry_id = $1
		ORDER BY transaction_date DESC
	`

	rows, err := s.db.QueryContext(ctx, walletQuery, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var wle WalletLedgerEntry
		var journalLineID int64
		err := rows.Scan(
			&wle.ID, &wle.WalletID, &wle.OwnerID, &wle.Currency,
			&wle.TransactionDate, &wle.TransactionType, &wle.DebitAmount, &wle.CreditAmount,
			&wle.BalanceBefore, &wle.BalanceAfter, &journalLineID,
			&wle.Reference, &wle.OwnerType,
		)
		if err != nil {
			return nil, err
		}
		wle.JournalLineID = journalLineID
		trace.WalletLedgerEntries = append(trace.WalletLedgerEntries, wle)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Get related transactions
	txnQuery := `
		SELECT
			t.id, t.transaction_type, t.customer_id, t.business_id,
			t.amount, t.currency, t.status, t.created_at
		FROM transaction t
		WHERE t.journal_entry_id = $1
		ORDER BY t.created_at DESC
	`

	txnRows, err := s.db.QueryContext(ctx, txnQuery, id)
	if err != nil {
		return nil, err
	}
	defer txnRows.Close()

	for txnRows.Next() {
		var txn TransactionLink
		var customerID, businessID sql.NullString
		err := txnRows.Scan(
			&txn.TransactionID, &txn.TransactionType, &customerID, &businessID,
			&txn.Amount, &txn.Currency, &txn.Status, &txn.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		if customerID.Valid {
			txn.CustomerID = &customerID.String
		}
		if businessID.Valid {
			txn.BusinessID = &businessID.String
		}
		trace.Transactions = append(trace.Transactions, txn)
	}

	if err := txnRows.Err(); err != nil {
		return nil, err
	}

	// Get reversal chain
	if entry.IsReversal || entry.ReversedEntryID != nil {
		reversalQuery := `
			SELECT
				id, entry_number, is_reversal, reversed_entry_id,
				reversal_reason, posting_date
			FROM journal_entry
			WHERE id = $1 OR reversed_entry_id = $1 OR id = $2
			ORDER BY posting_date ASC
		`
		reversedID := entry.ReversedEntryID
		if reversedID == nil {
			reversedID = &id
		}

		revRows, err := s.db.QueryContext(ctx, reversalQuery, id, *reversedID)
		if err != nil {
			return nil, err
		}
		defer revRows.Close()

		for revRows.Next() {
			var rev ReversalInfo
			var reversedEntryID sql.NullInt64
			var reversalReason sql.NullString
			err := revRows.Scan(
				&rev.EntryID, &rev.EntryNumber, &rev.IsReversal, &reversedEntryID,
				&reversalReason, &rev.PostedAt,
			)
			if err != nil {
				return nil, err
			}
			if reversedEntryID.Valid {
				rev.ReversedEntryID = &reversedEntryID.Int64
			}
			if reversalReason.Valid {
				rev.ReversalReason = &reversalReason.String
			}
			trace.ReversalChain = append(trace.ReversalChain, rev)
		}

		if err := revRows.Err(); err != nil {
			return nil, err
		}
	}

	return trace, nil
}
