package transaction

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
)

// create creates a new transaction.
func (s *Service) create(ctx context.Context, params CreateParams) (*Transaction, error) {
	var metadataJSON []byte
	if params.Metadata != nil {
		var err error
		metadataJSON, err = json.Marshal(params.Metadata)
		if err != nil {
			return nil, fmt.Errorf("marshal metadata: %w", err)
		}
	}

	var geopayLocationJSON interface{}
	if params.GeopayLocation != nil {
		data, err := json.Marshal(params.GeopayLocation)
		if err != nil {
			return nil, fmt.Errorf("marshal geopay_location: %w", err)
		}
		geopayLocationJSON = data
	}

	// Calculate total amount
	totalAmount := params.Amount.Add(params.SenderFeeAmount)

	status := string(StatusPending)
	completedAt := "NULL"
	if params.Status != nil {
		status = string(*params.Status)
		if *params.Status == StatusCompleted {
			completedAt = "CURRENT_TIMESTAMP"
		}
	}

	var journalEntryID any
	if params.JournalEntryID != nil {
		journalEntryID = *params.JournalEntryID
	}
	var anchorRef any
	if params.AnchorReference != nil {
		anchorRef = *params.AnchorReference
	}

	query := fmt.Sprintf(`
		INSERT INTO transaction (
			reference, consumer_reference, provider_reference, provider,
			sender_id, sender_type,
			recipient_id, recipient_type, transaction_type,
			amount, sender_fee_amount, recipient_fee_amount, total_amount,
			currency, country, status, is_internal,
			recipient_account_number, recipient_account_name, recipient_bank_code,
			channel, narration, metadata, is_geopay, geopay_location, journal_entry_id, anchor_reference, initiated_at, completed_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17,
			$18, $19, $20, $21, $22, $23, $24, $25, $26, $27, CURRENT_TIMESTAMP, %s
		)
		RETURNING id, reference, consumer_reference, provider_reference, provider, token_id,
			sender_id, sender_type, recipient_id, recipient_type, transaction_type,
			amount, sender_fee_amount, recipient_fee_amount, total_amount,
			currency, country, exchange_rate, status, initiated_at, confirmed_at,
			completed_at, failed_at, expired_at, is_internal, recipient_account_number,
			recipient_account_name, recipient_bank_code, sponsor_instruction_id,
			channel, is_geopay, geopay_location, journal_entry_id, anchor_reference,
			narration, failure_reason, metadata, created_at, updated_at
	`, completedAt)

	return s.scanTransaction(s.db.QueryRowContext(ctx, query,
		params.Reference, params.ConsumerReference, params.ProviderReference, params.Provider,
		params.SenderID, params.SenderType,
		params.RecipientID, params.RecipientType, params.TransactionType,
		params.Amount, params.SenderFeeAmount, params.RecipientFeeAmount, totalAmount,
		params.Currency, params.Country, status, params.IsInternal,
		params.RecipientAccountNumber, params.RecipientAccountName, params.RecipientBankCode,
		params.Channel, params.Narration, metadataJSON,
		params.IsGeopay, geopayLocationJSON,
		journalEntryID, anchorRef,
	))
}

// getByID retrieves a transaction by ID.
func (s *Service) getByID(ctx context.Context, id int64) (*Transaction, error) {
	query := `
		SELECT id, reference, consumer_reference, provider_reference, provider, token_id,
			sender_id, sender_type, recipient_id, recipient_type, transaction_type,
			amount, sender_fee_amount, recipient_fee_amount, total_amount,
			currency, country, exchange_rate, status, initiated_at, confirmed_at,
			completed_at, failed_at, expired_at, is_internal, recipient_account_number,
			recipient_account_name, recipient_bank_code, sponsor_instruction_id,
			channel, is_geopay, geopay_location, journal_entry_id, anchor_reference,
			narration, failure_reason, metadata, created_at, updated_at
		FROM transaction
		WHERE id = $1
	`

	tx, err := s.scanTransaction(s.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return tx, nil
}

// getByReference retrieves a transaction by reference.
func (s *Service) getByReference(ctx context.Context, reference string) (*Transaction, error) {
	query := `
		SELECT id, reference, consumer_reference, provider_reference, provider, token_id,
			sender_id, sender_type, recipient_id, recipient_type, transaction_type,
			amount, sender_fee_amount, recipient_fee_amount, total_amount,
			currency, country, exchange_rate, status, initiated_at, confirmed_at,
			completed_at, failed_at, expired_at, is_internal, recipient_account_number,
			recipient_account_name, recipient_bank_code, sponsor_instruction_id,
			channel, is_geopay, geopay_location, journal_entry_id, anchor_reference,
			narration, failure_reason, metadata, created_at, updated_at
		FROM transaction
		WHERE reference = $1
	`

	tx, err := s.scanTransaction(s.db.QueryRowContext(ctx, query, reference))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return tx, nil
}

// getByConsumerReference retrieves a transaction by consumer reference.
func (s *Service) getByConsumerReference(ctx context.Context, consumerReference string) (*Transaction, error) {
	query := `
		SELECT id, reference, consumer_reference, provider_reference, provider, token_id,
			sender_id, sender_type, recipient_id, recipient_type, transaction_type,
			amount, sender_fee_amount, recipient_fee_amount, total_amount,
			currency, country, exchange_rate, status, initiated_at, confirmed_at,
			completed_at, failed_at, expired_at, is_internal, recipient_account_number,
			recipient_account_name, recipient_bank_code, sponsor_instruction_id,
			channel, is_geopay, geopay_location, journal_entry_id, anchor_reference,
			narration, failure_reason, metadata, created_at, updated_at
		FROM transaction
		WHERE consumer_reference = $1
	`

	tx, err := s.scanTransaction(s.db.QueryRowContext(ctx, query, consumerReference))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return tx, nil
}

// list lists transactions with optional filtering.
func (s *Service) list(ctx context.Context, filter Filter) ([]Transaction, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	conditions = append(conditions, fmt.Sprintf("status <> $%d", argIndex))
	args = append(args, string(StatusPending))
	argIndex++

	if filter.PartyID != nil && filter.PartyType != nil {
		conditions = append(conditions, fmt.Sprintf("((sender_id = $%d AND sender_type = $%d) OR (recipient_id = $%d AND recipient_type = $%d))", argIndex, argIndex+1, argIndex, argIndex+1))
		args = append(args, *filter.PartyID, *filter.PartyType)
		argIndex += 2
	}

	if filter.SenderID != nil {
		conditions = append(conditions, fmt.Sprintf("sender_id = $%d", argIndex))
		args = append(args, *filter.SenderID)
		argIndex++
	}
	if filter.SenderType != nil {
		conditions = append(conditions, fmt.Sprintf("sender_type = $%d", argIndex))
		args = append(args, *filter.SenderType)
		argIndex++
	}
	if filter.RecipientID != nil {
		if filter.PartyID != nil && filter.PartyType != nil {
			conditions = append(conditions, fmt.Sprintf("((sender_id = $%d AND sender_type = $%d AND recipient_id = $%d) OR (recipient_id = $%d AND recipient_type = $%d AND sender_id = $%d))", argIndex, argIndex+1, argIndex+2, argIndex, argIndex+1, argIndex+2))
			args = append(args, *filter.PartyID, *filter.PartyType, *filter.RecipientID)
			argIndex += 3
		} else if filter.SenderID != nil && filter.SenderType != nil {
			conditions = append(conditions, fmt.Sprintf("((sender_id = $%d AND sender_type = $%d AND recipient_id = $%d) OR (recipient_id = $%d AND recipient_type = $%d AND sender_id = $%d))", argIndex, argIndex+1, argIndex+2, argIndex, argIndex+1, argIndex+2))
			args = append(args, *filter.SenderID, *filter.SenderType, *filter.RecipientID)
			argIndex += 3
		} else {
			conditions = append(conditions, fmt.Sprintf("(recipient_id = $%d OR sender_id = $%d)", argIndex, argIndex))
			args = append(args, *filter.RecipientID)
			argIndex++
		}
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
		conditions = append(conditions, fmt.Sprintf("initiated_at >= $%d", argIndex))
		args = append(args, *filter.FromDate)
		argIndex++
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("initiated_at <= $%d", argIndex))
		args = append(args, *filter.ToDate)
		argIndex++
	}

	if filter.Currency != nil {
		conditions = append(conditions, fmt.Sprintf("currency = $%d", argIndex))
		args = append(args, *filter.Currency)
		argIndex++
	}

	if !filter.IncludeSatellites {
		conditions = append(conditions, "anchor_reference IS NULL")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count query
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM transaction %s`, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Data query
	query := fmt.Sprintf(`
		SELECT id, reference, consumer_reference, provider_reference, provider, token_id,
			sender_id, sender_type, recipient_id, recipient_type, transaction_type,
			amount, sender_fee_amount, recipient_fee_amount, total_amount,
			currency, country, exchange_rate, status, initiated_at, confirmed_at,
			completed_at, failed_at, expired_at, is_internal, recipient_account_number,
			recipient_account_name, recipient_bank_code, sponsor_instruction_id,
			channel, is_geopay, geopay_location, journal_entry_id, anchor_reference,
			narration, failure_reason, metadata, created_at, updated_at
		FROM transaction
		%s
		ORDER BY initiated_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	transactions := []Transaction{}
	for rows.Next() {
		tx, err := s.scanTransactionRow(rows)
		if err != nil {
			return nil, 0, err
		}
		transactions = append(transactions, *tx)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// updateStatus updates the status of a transaction.
func (s *Service) updateStatus(ctx context.Context, id int64, fromStatus Status, params UpdateStatusParams) (*Transaction, error) {
	// Build update based on new status
	var statusColumn string
	switch params.Status {
	case StatusConfirmed:
		statusColumn = "confirmed_at = CURRENT_TIMESTAMP"
	case StatusCompleted:
		statusColumn = "completed_at = CURRENT_TIMESTAMP"
	case StatusFailed:
		statusColumn = "failed_at = CURRENT_TIMESTAMP"
	case StatusExpired:
		statusColumn = "expired_at = CURRENT_TIMESTAMP"
	}

	query := fmt.Sprintf(`
		UPDATE transaction
		SET status = $1, failure_reason = $2, %s, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3 AND status = $4
		RETURNING id, reference, consumer_reference, provider_reference, provider, token_id,
			sender_id, sender_type, recipient_id, recipient_type, transaction_type,
			amount, sender_fee_amount, recipient_fee_amount, total_amount,
			currency, country, exchange_rate, status, initiated_at, confirmed_at,
			completed_at, failed_at, expired_at, is_internal, recipient_account_number,
			recipient_account_name, recipient_bank_code, sponsor_instruction_id,
			channel, is_geopay, geopay_location, journal_entry_id, anchor_reference,
			narration, failure_reason, metadata, created_at, updated_at
	`, statusColumn)

	tx, err := s.scanTransaction(s.db.QueryRowContext(ctx, query, params.Status, params.FailureReason, id, fromStatus))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrStaleStateTransition
		}
		return nil, err
	}
	return tx, nil
}

// setJournalEntryID sets the journal entry ID on a transaction (the journal that settled/caused this transaction).
func (s *Service) setJournalEntryID(ctx context.Context, reference string, journalEntryID int64) error {
	const query = `UPDATE transaction SET journal_entry_id = $1, updated_at = CURRENT_TIMESTAMP WHERE reference = $2`
	result, err := s.db.ExecContext(ctx, query, journalEntryID, reference)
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

// getHistory retrieves state change history for a transaction by reference.
func (s *Service) getHistory(ctx context.Context, reference string) ([]History, error) {
	query := `
		SELECT id, reference, from_state, to_state, transition_at, reason, metadata, created_at
		FROM transaction_history
		WHERE reference = $1
		ORDER BY transition_at ASC
	`

	rows, err := s.db.QueryContext(ctx, query, reference)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	history := []History{}
	for rows.Next() {
		var h History
		var fromState sql.NullString
		var reason sql.NullString
		var metadata []byte

		err := rows.Scan(
			&h.ID, &h.TransactionRef, &fromState, &h.ToState,
			&h.TransitionAt, &reason, &metadata, &h.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if fromState.Valid {
			s := Status(fromState.String)
			h.FromState = &s
		}
		if reason.Valid {
			h.Reason = &reason.String
		}
		h.Metadata = metadata

		history = append(history, h)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return history, nil
}

// scanTransaction scans a single transaction row.
func (s *Service) scanTransaction(row *sql.Row) (*Transaction, error) {
	var tx Transaction
	var extRef, providerRef, provider, tokenID sql.NullString
	var recipientID, recipientType sql.NullString
	var exchangeRate sql.NullString
	var confirmedAt, completedAt, failedAt, expiredAt sql.NullTime
	var recipientAccountNumber, recipientAccountName, recipientBankCode sql.NullString
	var sponsorInstructionID, channel sql.NullString
	var geopayLocation []byte
	var journalEntryID sql.NullInt64
	var anchorReference sql.NullString
	var narration, failureReason sql.NullString
	var metadata []byte

	err := row.Scan(
		&tx.ID, &tx.Reference, &extRef, &providerRef, &provider, &tokenID,
		&tx.SenderID, &tx.SenderType, &recipientID, &recipientType, &tx.TransactionType,
		&tx.Amount, &tx.SenderFeeAmount, &tx.RecipientFeeAmount, &tx.TotalAmount,
		&tx.Currency, &tx.Country, &exchangeRate, &tx.Status, &tx.InitiatedAt, &confirmedAt,
		&completedAt, &failedAt, &expiredAt, &tx.IsInternal, &recipientAccountNumber,
		&recipientAccountName, &recipientBankCode, &sponsorInstructionID,
		&channel, &tx.IsGeopay, &geopayLocation, &journalEntryID, &anchorReference,
		&narration, &failureReason, &metadata, &tx.CreatedAt, &tx.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.ConstraintName == "uq_tx_reference" {
				return nil, ErrDuplicateReference
			}
		}
		return nil, err
	}

	setStringPointer(&tx.ConsumerReference, extRef)
	setStringPointer(&tx.ProviderReference, providerRef)
	setStringPointer(&tx.Provider, provider)
	setStringPointer(&tx.TokenID, tokenID)
	setStringPointer(&tx.RecipientID, recipientID)
	if recipientType.Valid {
		ot := OwnerType(recipientType.String)
		tx.RecipientType = &ot
	}
	if exchangeRate.Valid {
		rate, _ := decimal.NewFromString(exchangeRate.String)
		tx.ExchangeRate = &rate
	}
	setTimePointer(&tx.ConfirmedAt, confirmedAt)
	setTimePointer(&tx.CompletedAt, completedAt)
	setTimePointer(&tx.FailedAt, failedAt)
	setTimePointer(&tx.ExpiredAt, expiredAt)
	setStringPointer(&tx.RecipientAccountNumber, recipientAccountNumber)
	setStringPointer(&tx.RecipientAccountName, recipientAccountName)
	setStringPointer(&tx.RecipientBankCode, recipientBankCode)
	setStringPointer(&tx.SponsorInstructionID, sponsorInstructionID)
	setStringPointer(&tx.Channel, channel)
	tx.GeopayLocation = geopayLocation
	setInt64Pointer(&tx.JournalEntryID, journalEntryID)
	setStringPointer(&tx.AnchorReference, anchorReference)
	setStringPointer(&tx.Narration, narration)
	setStringPointer(&tx.FailureReason, failureReason)
	tx.Metadata = metadata

	return &tx, nil
}

// scanTransactionRow scans a transaction from rows iterator.
func (s *Service) scanTransactionRow(rows *sql.Rows) (*Transaction, error) {
	var tx Transaction
	var extRef, providerRef, provider, tokenID sql.NullString
	var recipientID, recipientType sql.NullString
	var exchangeRate sql.NullString
	var confirmedAt, completedAt, failedAt, expiredAt sql.NullTime
	var recipientAccountNumber, recipientAccountName, recipientBankCode sql.NullString
	var sponsorInstructionID, channel sql.NullString
	var geopayLocation []byte
	var journalEntryID sql.NullInt64
	var anchorReference sql.NullString
	var narration, failureReason sql.NullString
	var metadata []byte

	err := rows.Scan(
		&tx.ID, &tx.Reference, &extRef, &providerRef, &provider, &tokenID,
		&tx.SenderID, &tx.SenderType, &recipientID, &recipientType, &tx.TransactionType,
		&tx.Amount, &tx.SenderFeeAmount, &tx.RecipientFeeAmount, &tx.TotalAmount,
		&tx.Currency, &tx.Country, &exchangeRate, &tx.Status, &tx.InitiatedAt, &confirmedAt,
		&completedAt, &failedAt, &expiredAt, &tx.IsInternal, &recipientAccountNumber,
		&recipientAccountName, &recipientBankCode, &sponsorInstructionID,
		&channel, &tx.IsGeopay, &geopayLocation, &journalEntryID, &anchorReference,
		&narration, &failureReason, &metadata, &tx.CreatedAt, &tx.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	setStringPointer(&tx.ConsumerReference, extRef)
	setStringPointer(&tx.ProviderReference, providerRef)
	setStringPointer(&tx.Provider, provider)
	setStringPointer(&tx.TokenID, tokenID)
	setStringPointer(&tx.RecipientID, recipientID)
	if recipientType.Valid {
		ot := OwnerType(recipientType.String)
		tx.RecipientType = &ot
	}
	if exchangeRate.Valid {
		rate, _ := decimal.NewFromString(exchangeRate.String)
		tx.ExchangeRate = &rate
	}
	setTimePointer(&tx.ConfirmedAt, confirmedAt)
	setTimePointer(&tx.CompletedAt, completedAt)
	setTimePointer(&tx.FailedAt, failedAt)
	setTimePointer(&tx.ExpiredAt, expiredAt)
	setStringPointer(&tx.RecipientAccountNumber, recipientAccountNumber)
	setStringPointer(&tx.RecipientAccountName, recipientAccountName)
	setStringPointer(&tx.RecipientBankCode, recipientBankCode)
	setStringPointer(&tx.SponsorInstructionID, sponsorInstructionID)
	setStringPointer(&tx.Channel, channel)
	tx.GeopayLocation = geopayLocation
	setInt64Pointer(&tx.JournalEntryID, journalEntryID)
	setStringPointer(&tx.AnchorReference, anchorReference)
	setStringPointer(&tx.Narration, narration)
	setStringPointer(&tx.FailureReason, failureReason)
	tx.Metadata = metadata

	return &tx, nil
}

// Helper functions for nullable fields
func setStringPointer(dest **string, src sql.NullString) {
	if src.Valid {
		*dest = &src.String
	}
}

func setTimePointer(dest **time.Time, src sql.NullTime) {
	if src.Valid {
		*dest = &src.Time
	}
}

func setInt64Pointer(dest **int64, src sql.NullInt64) {
	if src.Valid {
		*dest = &src.Int64
	}
}

// listAll lists all transactions for admin with filtering.
func (s *Service) listAll(ctx context.Context, filter AdminFilter) ([]Transaction, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	if filter.TransactionType != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_type = $%d", argIndex))
		args = append(args, *filter.TransactionType)
		argIndex++
	}
	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, string(*filter.Status))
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
	if filter.Currency != nil {
		conditions = append(conditions, fmt.Sprintf("currency = $%d", argIndex))
		args = append(args, *filter.Currency)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM transaction " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, reference, consumer_reference, provider_reference, provider, token_id,
			sender_id, sender_type, recipient_id, recipient_type, transaction_type,
			amount, sender_fee_amount, recipient_fee_amount, total_amount,
			currency, country, exchange_rate, status, initiated_at, confirmed_at,
			completed_at, failed_at, expired_at, is_internal, recipient_account_number,
			recipient_account_name, recipient_bank_code, sponsor_instruction_id,
			channel, is_geopay, geopay_location, journal_entry_id, anchor_reference,
			narration, failure_reason, metadata, created_at, updated_at
		FROM transaction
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

	transactions := []Transaction{}
	for rows.Next() {
		tx, err := s.scanTransactionRow(rows)
		if err != nil {
			return nil, 0, err
		}
		transactions = append(transactions, *tx)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// getTodayCount returns the count and total amount of transactions for today.
func (s *Service) getTodayCount(ctx context.Context) (*TodayCountResult, error) {
	query := `
		SELECT COUNT(*), COALESCE(SUM(amount), 0)
		FROM transaction
		WHERE DATE(created_at) = CURRENT_DATE
			AND status IN ('completed', 'confirmed')
	`

	var result TodayCountResult
	err := s.db.QueryRowContext(ctx, query).Scan(&result.Count, &result.Amount)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// scanTransactionRow scans a transaction from a database row.

