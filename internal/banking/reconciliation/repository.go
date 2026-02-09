package reconciliation

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

type execQuerier interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
}

type activeNostroAccount struct {
	SponsorID       int64
	NostroAccountID int64
	AccountCode     string
	Country         string
	Currency        string
}

// createSession creates a new reconciliation session.
func (s *Service) createSession(ctx context.Context, sessionID string, params CreateSessionParams) (*ReconciliationSession, error) {
	query := `
		INSERT INTO reconciliation_record (
			reconciliation_id, reconciliation_type, reconciliation_date,
			sponsor_id, nostro_account_id, account_code,
			period_start, period_end, opening_balance, closing_balance,
			statement_balance, total_items, matched_items, unmatched_items,
			exception_items, status, country, currency, created_by
		) VALUES ($1, 'sponsor_bank', $2, $3, $4, $5, $6, $7, 0, 0, 0, 0, 0, 0, 0, 'pending', $8, $9, $10)
		RETURNING id, reconciliation_id, sponsor_id, nostro_account_id, account_code,
			period_start, period_end, opening_balance, closing_balance,
			statement_balance, total_items, matched_items, unmatched_items,
			exception_items, status, notes, country, currency, approved_at, approved_by,
			completed_at, completed_by, metadata, created_at, updated_at, created_by
	`

	var sess ReconciliationSession
	err := s.db.QueryRowContext(ctx, query,
		sessionID,
		params.PeriodEnd,
		params.SponsorID,
		params.NostroAccountID,
		params.AccountCode,
		params.PeriodStart,
		params.PeriodEnd,
		params.Country,
		params.Currency,
		params.CreatedBy,
	).Scan(
		&sess.ID,
		&sess.SessionID,
		&sess.SponsorID,
		&sess.NostroAccountID,
		&sess.AccountCode,
		&sess.PeriodStart,
		&sess.PeriodEnd,
		&sess.OpeningBalance,
		&sess.ClosingBalance,
		&sess.StatementBalance,
		&sess.TotalItems,
		&sess.MatchedItems,
		&sess.UnmatchedItems,
		&sess.ExceptionItems,
		&sess.Status,
		&sess.Notes,
		&sess.Country,
		&sess.Currency,
		&sess.ApprovedAt,
		&sess.ApprovedBy,
		&sess.CompletedAt,
		&sess.CompletedBy,
		&sess.Metadata,
		&sess.CreatedAt,
		&sess.UpdatedAt,
		&sess.CreatedBy,
	)
	if err != nil {
		return nil, err
	}

	return &sess, nil
}

// getSessionByID retrieves a reconciliation session by ID.
func (s *Service) getSessionByID(ctx context.Context, id int64) (*ReconciliationSession, error) {
	query := `
		SELECT id, reconciliation_id, sponsor_id, nostro_account_id, account_code,
			period_start, period_end, opening_balance, closing_balance,
			statement_balance, total_items, matched_items, unmatched_items,
			exception_items, status, notes, country, currency, approved_at, approved_by,
			completed_at, completed_by, metadata, created_at, updated_at, created_by
		FROM reconciliation_record
		WHERE id = $1
	`

	var sess ReconciliationSession
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&sess.ID,
		&sess.SessionID,
		&sess.SponsorID,
		&sess.NostroAccountID,
		&sess.AccountCode,
		&sess.PeriodStart,
		&sess.PeriodEnd,
		&sess.OpeningBalance,
		&sess.ClosingBalance,
		&sess.StatementBalance,
		&sess.TotalItems,
		&sess.MatchedItems,
		&sess.UnmatchedItems,
		&sess.ExceptionItems,
		&sess.Status,
		&sess.Notes,
		&sess.Country,
		&sess.Currency,
		&sess.ApprovedAt,
		&sess.ApprovedBy,
		&sess.CompletedAt,
		&sess.CompletedBy,
		&sess.Metadata,
		&sess.CreatedAt,
		&sess.UpdatedAt,
		&sess.CreatedBy,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	return &sess, nil
}

// getSessionBySessionID retrieves a reconciliation session by session ID.
func (s *Service) getSessionBySessionID(ctx context.Context, sessionID string) (*ReconciliationSession, error) {
	query := `
		SELECT id, reconciliation_id, sponsor_id, nostro_account_id, account_code,
			period_start, period_end, opening_balance, closing_balance,
			statement_balance, total_items, matched_items, unmatched_items,
			exception_items, status, notes, country, currency, approved_at, approved_by,
			completed_at, completed_by, metadata, created_at, updated_at, created_by
		FROM reconciliation_record
		WHERE reconciliation_id = $1
	`

	var sess ReconciliationSession
	err := s.db.QueryRowContext(ctx, query, sessionID).Scan(
		&sess.ID,
		&sess.SessionID,
		&sess.SponsorID,
		&sess.NostroAccountID,
		&sess.AccountCode,
		&sess.PeriodStart,
		&sess.PeriodEnd,
		&sess.OpeningBalance,
		&sess.ClosingBalance,
		&sess.StatementBalance,
		&sess.TotalItems,
		&sess.MatchedItems,
		&sess.UnmatchedItems,
		&sess.ExceptionItems,
		&sess.Status,
		&sess.Notes,
		&sess.Country,
		&sess.Currency,
		&sess.ApprovedAt,
		&sess.ApprovedBy,
		&sess.CompletedAt,
		&sess.CompletedBy,
		&sess.Metadata,
		&sess.CreatedAt,
		&sess.UpdatedAt,
		&sess.CreatedBy,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	return &sess, nil
}

// listSessions lists reconciliation sessions with filters.
func (s *Service) listSessions(ctx context.Context, filter SessionFilter) ([]ReconciliationSession, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	if filter.SponsorID != nil {
		conditions = append(conditions, fmt.Sprintf("sponsor_id = $%d", argIndex))
		args = append(args, *filter.SponsorID)
		argIndex++
	}

	if filter.NostroAccountID != nil {
		conditions = append(conditions, fmt.Sprintf("nostro_account_id = $%d", argIndex))
		args = append(args, *filter.NostroAccountID)
		argIndex++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}

	if filter.Currency != nil {
		conditions = append(conditions, fmt.Sprintf("currency = $%d", argIndex))
		args = append(args, *filter.Currency)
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
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM reconciliation_record %s", whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []ReconciliationSession{}, 0, nil
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, reconciliation_id, sponsor_id, nostro_account_id, account_code,
			period_start, period_end, opening_balance, closing_balance,
			statement_balance, total_items, matched_items, unmatched_items,
			exception_items, status, notes, country, currency, approved_at, approved_by,
			completed_at, completed_by, metadata, created_at, updated_at, created_by
		FROM reconciliation_record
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

	sessions := []ReconciliationSession{}
	for rows.Next() {
		var sess ReconciliationSession
		if err := rows.Scan(
			&sess.ID,
			&sess.SessionID,
			&sess.SponsorID,
			&sess.NostroAccountID,
			&sess.AccountCode,
			&sess.PeriodStart,
			&sess.PeriodEnd,
			&sess.OpeningBalance,
			&sess.ClosingBalance,
			&sess.StatementBalance,
			&sess.TotalItems,
			&sess.MatchedItems,
			&sess.UnmatchedItems,
			&sess.ExceptionItems,
			&sess.Status,
			&sess.Notes,
			&sess.Country,
			&sess.Currency,
			&sess.ApprovedAt,
			&sess.ApprovedBy,
			&sess.CompletedAt,
			&sess.CompletedBy,
			&sess.Metadata,
			&sess.CreatedAt,
			&sess.UpdatedAt,
			&sess.CreatedBy,
		); err != nil {
			return nil, 0, err
		}
		sessions = append(sessions, sess)
	}

	return sessions, total, rows.Err()
}

// completeSession marks a session as complete.
func (s *Service) completeSession(ctx context.Context, id int64, completedBy string) error {
	query := `
		UPDATE reconciliation_record
		SET completed_at = NOW(), completed_by = $2, updated_at = NOW()
		WHERE id = $1
	`

	_, err := s.db.ExecContext(ctx, query, id, completedBy)
	return err
}

// approveSession marks a session as approved.
func (s *Service) approveSession(ctx context.Context, id int64, approvedBy string) error {
	query := `
		UPDATE reconciliation_record
		SET approved_at = NOW(), approved_by = $2, updated_at = NOW()
		WHERE id = $1
	`

	_, err := s.db.ExecContext(ctx, query, id, approvedBy)
	return err
}

// deleteSession deletes a session (for cancellation).
func (s *Service) deleteSession(ctx context.Context, id int64) error {
	// First delete items
	_, err := s.db.ExecContext(ctx, "DELETE FROM reconciliation_item WHERE session_id = $1", id)
	if err != nil {
		return err
	}

	// Then delete session
	_, err = s.db.ExecContext(ctx, "DELETE FROM reconciliation_record WHERE id = $1", id)
	return err
}

// importInternalTransactions imports transactions from journal entries.
func (s *Service) importInternalTransactions(ctx context.Context, session *ReconciliationSession) (int, error) {
	query := `
		INSERT INTO reconciliation_item (
			session_id, source, transaction_date, reference, description,
			debit_amount, credit_amount, status, internal_reference
		)
		SELECT
			$1,
			'internal',
			je.posting_date,
			je.reference,
			je.narration,
			COALESCE(jel.debit_amount, 0),
			COALESCE(jel.credit_amount, 0),
			'pending',
			je.entry_number
		FROM journal_entry je
		JOIN journal_entry_line jel ON jel.journal_entry_id = je.id
		WHERE jel.account_code = $2
			AND je.posting_date >= $3
			AND je.posting_date <= $4
			AND je.status = 'posted'
			AND NOT EXISTS (
				SELECT 1
				FROM reconciliation_item ri
				WHERE ri.session_id = $1
					AND ri.source = 'internal'
					AND ri.internal_reference = je.entry_number
					AND ri.transaction_date::date = je.posting_date
					AND ri.debit_amount = COALESCE(jel.debit_amount, 0)
					AND ri.credit_amount = COALESCE(jel.credit_amount, 0)
			)
	`

	result, err := s.db.ExecContext(ctx, query,
		session.ID,
		session.AccountCode,
		session.PeriodStart,
		session.PeriodEnd,
	)
	if err != nil {
		return 0, err
	}

	rows, _ := result.RowsAffected()
	return int(rows), nil
}

// importExternalTransactions imports external statement entries from shadow_nostro_ledger.
func (s *Service) importExternalTransactions(ctx context.Context, session *ReconciliationSession) (int, error) {
	query := `
		INSERT INTO reconciliation_item (
			session_id, source, transaction_date, value_date, reference, description,
			debit_amount, credit_amount, running_balance, status, internal_reference, metadata
		)
		SELECT
			$1,
			'external',
			snl.transaction_date::timestamptz,
			snl.value_date,
			COALESCE(snl.bank_reference, snl.nostro_reference, CONCAT('SNL-', snl.id::text)),
			snl.description,
			COALESCE(snl.debit_amount, 0),
			COALESCE(snl.credit_amount, 0),
			snl.balance,
			'pending',
			snl.id::text,
			jsonb_build_object(
				'shadow_nostro_ledger_id', snl.id,
				'bank_reference', snl.bank_reference,
				'nostro_reference', snl.nostro_reference
			)
		FROM shadow_nostro_ledger snl
		WHERE snl.sponsor_nostro_account_id = $2
			AND snl.transaction_date >= $3
			AND snl.transaction_date <= $4
			AND NOT EXISTS (
				SELECT 1
				FROM reconciliation_item ri
				WHERE ri.session_id = $1
					AND ri.source = 'external'
					AND ri.internal_reference = snl.id::text
			)
	`

	result, err := s.db.ExecContext(ctx, query,
		session.ID,
		session.NostroAccountID,
		session.PeriodStart,
		session.PeriodEnd,
	)
	if err != nil {
		return 0, err
	}

	rows, _ := result.RowsAffected()
	return int(rows), nil
}

// getUnmatchedItems retrieves unmatched items for a session.
func (s *Service) getUnmatchedItems(ctx context.Context, sessionID int64, source ItemSource) ([]ReconciliationItem, error) {
	query := `
		SELECT id, session_id, source, transaction_date, value_date, reference,
			description, debit_amount, credit_amount, running_balance, status,
			matched_item_id, match_confidence, exception_reason, internal_reference,
			metadata, created_at, updated_at
		FROM reconciliation_item
		WHERE session_id = $1 AND source = $2 AND status = 'pending'
		ORDER BY transaction_date ASC
	`

	rows, err := s.db.QueryContext(ctx, query, sessionID, source)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []ReconciliationItem
	for rows.Next() {
		var item ReconciliationItem
		if err := rows.Scan(
			&item.ID,
			&item.SessionID,
			&item.Source,
			&item.TransactionDate,
			&item.ValueDate,
			&item.Reference,
			&item.Description,
			&item.DebitAmount,
			&item.CreditAmount,
			&item.RunningBalance,
			&item.Status,
			&item.MatchedItemID,
			&item.MatchConfidence,
			&item.ExceptionReason,
			&item.InternalReference,
			&item.Metadata,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

// getItemByID retrieves an item by ID.
func (s *Service) getItemByID(ctx context.Context, id int64) (*ReconciliationItem, error) {
	query := `
		SELECT id, session_id, source, transaction_date, value_date, reference,
			description, debit_amount, credit_amount, running_balance, status,
			matched_item_id, match_confidence, exception_reason, internal_reference,
			metadata, created_at, updated_at
		FROM reconciliation_item
		WHERE id = $1
	`

	var item ReconciliationItem
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.SessionID,
		&item.Source,
		&item.TransactionDate,
		&item.ValueDate,
		&item.Reference,
		&item.Description,
		&item.DebitAmount,
		&item.CreditAmount,
		&item.RunningBalance,
		&item.Status,
		&item.MatchedItemID,
		&item.MatchConfidence,
		&item.ExceptionReason,
		&item.InternalReference,
		&item.Metadata,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrItemNotFound
		}
		return nil, err
	}

	return &item, nil
}

// applyMatch updates both items as matched.
func (s *Service) applyMatch(ctx context.Context, sessionID int64, match MatchResult) error {
	return s.applyMatchWith(ctx, s.db, sessionID, match)
}

func (s *Service) applyMatchTx(ctx context.Context, tx *postgres.Tx, sessionID int64, match MatchResult) error {
	return s.applyMatchWith(ctx, tx, sessionID, match)
}

func (s *Service) applyMatchWith(ctx context.Context, q execQuerier, sessionID int64, match MatchResult) error {
	query := `
		UPDATE reconciliation_item
		SET status = 'matched',
			matched_item_id = CASE
				WHEN id = $1 THEN $2
				WHEN id = $2 THEN $1
			END,
			match_confidence = $3,
			updated_at = NOW()
		WHERE id IN ($1, $2) AND session_id = $4
	`

	result, err := q.ExecContext(ctx, query, match.InternalItemID, match.ExternalItemID, match.Confidence, sessionID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows != 2 {
		return ErrCrossSessionMatch
	}

	return nil
}

// unmatchItem removes match from an item and its pair.
func (s *Service) unmatchItem(ctx context.Context, itemID int64) error {
	// Get the matched pair
	item, err := s.getItemByID(ctx, itemID)
	if err != nil {
		return err
	}

	if item.MatchedItemID == nil {
		return nil
	}

	// Update both items
	query := `
		UPDATE reconciliation_item
		SET status = 'pending', matched_item_id = NULL, match_confidence = NULL, updated_at = NOW()
		WHERE id IN ($1, $2)
	`

	_, err = s.db.ExecContext(ctx, query, itemID, *item.MatchedItemID)
	return err
}

// markException marks an item as exception.
func (s *Service) markException(ctx context.Context, itemID int64, reason string, exceptionType ExceptionType) error {
	query := `
		UPDATE reconciliation_item
		SET status = 'exception', exception_reason = $2, updated_at = NOW()
		WHERE id = $1
	`

	_, err := s.db.ExecContext(ctx, query, itemID, reason)
	if err != nil {
		return err
	}

	insertExceptionQuery := `
		INSERT INTO reconciliation_exception_item (
			reconciliation_record_id,
			exception_type,
			reference,
			description,
			amount,
			country,
			currency,
			consumer_reference,
			exception_date,
			age_days,
			status,
			resolution_notes,
			metadata
		)
		SELECT
			ri.session_id,
			$3,
			ri.reference,
			COALESCE(ri.description, $2),
			COALESCE(ri.debit_amount, 0) + COALESCE(ri.credit_amount, 0),
			rr.country,
			rr.currency,
			ri.internal_reference,
			ri.transaction_date::date,
			GREATEST((CURRENT_DATE - ri.transaction_date::date), 0),
			'open',
			$2,
			jsonb_build_object(
				'reconciliation_item_id', ri.id,
				'exception_reason', $2
			)
		FROM reconciliation_item ri
		JOIN reconciliation_record rr ON rr.id = ri.session_id
		WHERE ri.id = $1
			AND NOT EXISTS (
				SELECT 1
				FROM reconciliation_exception_item rei
				WHERE rei.reconciliation_record_id = ri.session_id
					AND rei.reference = ri.reference
					AND rei.exception_date = ri.transaction_date::date
					AND rei.status = 'open'
			)
	`

	_, err = s.db.ExecContext(ctx, insertExceptionQuery, itemID, reason, exceptionType)
	return err
}

// listActiveNostroAccounts returns active sponsor nostro accounts for scheduled reconciliation.
func (s *Service) listActiveNostroAccounts(ctx context.Context) ([]activeNostroAccount, error) {
	query := `
		SELECT
			sna.sponsor_id,
			sna.id,
			sna.sponsor_account_code,
			sp.country,
			COALESCE(sna.currency, 'NGN')
		FROM sponsor_nostro_account sna
		JOIN sponsor sp ON sp.id = sna.sponsor_id
		WHERE sna.is_active = TRUE
			AND sp.is_active = TRUE
		ORDER BY sna.id ASC
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	accounts := []activeNostroAccount{}
	for rows.Next() {
		var account activeNostroAccount
		if err := rows.Scan(
			&account.SponsorID,
			&account.NostroAccountID,
			&account.AccountCode,
			&account.Country,
			&account.Currency,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}

	return accounts, rows.Err()
}

// listItems lists reconciliation items with filters.
func (s *Service) listItems(ctx context.Context, filter ItemFilter) ([]ReconciliationItem, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	if filter.SessionID != nil {
		conditions = append(conditions, fmt.Sprintf("session_id = $%d", argIndex))
		args = append(args, *filter.SessionID)
		argIndex++
	}

	if filter.Source != nil {
		conditions = append(conditions, fmt.Sprintf("source = $%d", argIndex))
		args = append(args, *filter.Source)
		argIndex++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM reconciliation_item %s", whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []ReconciliationItem{}, 0, nil
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, session_id, source, transaction_date, value_date, reference,
			description, debit_amount, credit_amount, running_balance, status,
			matched_item_id, match_confidence, exception_reason, internal_reference,
			metadata, created_at, updated_at
		FROM reconciliation_item
		%s
		ORDER BY transaction_date DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []ReconciliationItem{}
	for rows.Next() {
		var item ReconciliationItem
		if err := rows.Scan(
			&item.ID,
			&item.SessionID,
			&item.Source,
			&item.TransactionDate,
			&item.ValueDate,
			&item.Reference,
			&item.Description,
			&item.DebitAmount,
			&item.CreditAmount,
			&item.RunningBalance,
			&item.Status,
			&item.MatchedItemID,
			&item.MatchConfidence,
			&item.ExceptionReason,
			&item.InternalReference,
			&item.Metadata,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, rows.Err()
}

// updateSessionStats updates session statistics.
func (s *Service) updateSessionStats(ctx context.Context, sessionID int64) error {
	return s.updateSessionStatsWith(ctx, s.db, sessionID)
}

func (s *Service) updateSessionStatsTx(ctx context.Context, tx *postgres.Tx, sessionID int64) error {
	return s.updateSessionStatsWith(ctx, tx, sessionID)
}

func (s *Service) updateSessionStatsWith(ctx context.Context, q execQuerier, sessionID int64) error {
	query := `
		UPDATE reconciliation_record
		SET
			total_items = (SELECT COUNT(*) FROM reconciliation_item WHERE session_id = $1),
			matched_items = (SELECT COUNT(*) FROM reconciliation_item WHERE session_id = $1 AND status = 'matched'),
			unmatched_items = (SELECT COUNT(*) FROM reconciliation_item WHERE session_id = $1 AND status = 'pending'),
			exception_items = (SELECT COUNT(*) FROM reconciliation_item WHERE session_id = $1 AND status = 'exception'),
			unmatched_items_count = (SELECT COUNT(*) FROM reconciliation_item WHERE session_id = $1 AND status = 'pending'),
			unmatched_items_amount = (
				SELECT COALESCE(SUM(COALESCE(debit_amount, 0) + COALESCE(credit_amount, 0)), 0)
				FROM reconciliation_item
				WHERE session_id = $1 AND status = 'pending'
			),
			status = CASE
				WHEN (SELECT COUNT(*) FROM reconciliation_item WHERE session_id = $1 AND status = 'pending') = 0 THEN 'matched'
				ELSE 'unmatched'
			END,
			updated_at = NOW()
		WHERE id = $1
	`

	_, err := q.ExecContext(ctx, query, sessionID)
	return err
}

// getSummary returns reconciliation summary statistics.
func (s *Service) getSummary(ctx context.Context, sessionID int64) (*ReconciliationSummary, error) {
	query := `
		SELECT
			COALESCE(items.total, 0) as total,
			COALESCE(items.matched, 0) as matched,
			COALESCE(items.unmatched, 0) as unmatched,
			COALESCE(items.unmatched_amount, 0) as unmatched_amount,
			COALESCE(rr.difference, 0) as total_difference
		FROM reconciliation_record rr
		LEFT JOIN (
			SELECT
				session_id,
				COUNT(*) as total,
				SUM(CASE WHEN status = 'matched' THEN 1 ELSE 0 END) as matched,
				SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END) as unmatched,
				SUM(CASE WHEN status = 'pending' THEN COALESCE(debit_amount, 0) + COALESCE(credit_amount, 0) ELSE 0 END) as unmatched_amount
			FROM reconciliation_item
			WHERE session_id = $1
			GROUP BY session_id
		) items ON items.session_id = rr.id
		WHERE rr.id = $1
	`

	var total, matched, unmatched int
	var unmatchedAmount decimal.Decimal
	var totalDifference decimal.Decimal

	err := s.db.QueryRowContext(ctx, query, sessionID).Scan(&total, &matched, &unmatched, &unmatchedAmount, &totalDifference)
	if err != nil {
		return nil, err
	}

	matchRate := float64(0)
	if total > 0 {
		matchRate = float64(matched) / float64(total) * 100
	}

	return &ReconciliationSummary{
		TotalReconciliations: 1, // Single session
		MatchedCount:         matched,
		UnmatchedCount:       unmatched,
		TotalDifference:      totalDifference,
		TotalUnmatchedItems:  unmatched,
		TotalUnmatchedAmount: unmatchedAmount,
		MatchRate:            matchRate,
	}, nil
}
