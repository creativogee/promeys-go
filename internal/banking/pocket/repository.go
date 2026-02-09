package pocket

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// create creates a new pocket.
func (s *Service) create(ctx context.Context, params CreateParams) (*Pocket, error) {
	query := `
		INSERT INTO customer_pocket (customer_id, pocket_name, currency, status, description)
		VALUES ($1, $2, $3, 'active', $4)
		RETURNING id, customer_id, pocket_name, currency, status, description, created_at, updated_at
	`

	var pocket Pocket
	var description sql.NullString

	err := s.db.QueryRowContext(ctx, query,
		params.CustomerID, params.PocketName, params.Currency, params.Description,
	).Scan(
		&pocket.ID, &pocket.CustomerID, &pocket.PocketName, &pocket.Currency,
		&pocket.Status, &description, &pocket.CreatedAt, &pocket.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.ConstraintName == "uq_cp_customer_name" {
				return nil, ErrAlreadyExists
			}
		}
		return nil, err
	}

	if description.Valid {
		pocket.Description = &description.String
	}

	return &pocket, nil
}

// getByID retrieves a pocket by ID.
func (s *Service) getByID(ctx context.Context, id int64) (*Pocket, error) {
	query := `
		SELECT id, customer_id, pocket_name, currency, status, description, created_at, updated_at, deleted_at
		FROM customer_pocket
		WHERE id = $1 AND deleted_at IS NULL
	`

	var pocket Pocket
	var description sql.NullString
	var deletedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&pocket.ID, &pocket.CustomerID, &pocket.PocketName, &pocket.Currency,
		&pocket.Status, &description, &pocket.CreatedAt, &pocket.UpdatedAt, &deletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if description.Valid {
		pocket.Description = &description.String
	}
	if deletedAt.Valid {
		pocket.DeletedAt = &deletedAt.Time
	}

	return &pocket, nil
}

// getByIDAndCustomer retrieves a pocket by ID and customer ID.
func (s *Service) getByIDAndCustomer(ctx context.Context, id int64, customerID string) (*Pocket, error) {
	query := `
		SELECT id, customer_id, pocket_name, currency, status, description, created_at, updated_at, deleted_at
		FROM customer_pocket
		WHERE id = $1 AND customer_id = $2 AND deleted_at IS NULL
	`

	var pocket Pocket
	var description sql.NullString
	var deletedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, query, id, customerID).Scan(
		&pocket.ID, &pocket.CustomerID, &pocket.PocketName, &pocket.Currency,
		&pocket.Status, &description, &pocket.CreatedAt, &pocket.UpdatedAt, &deletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if description.Valid {
		pocket.Description = &description.String
	}
	if deletedAt.Valid {
		pocket.DeletedAt = &deletedAt.Time
	}

	return &pocket, nil
}

// list lists pockets with optional filtering.
func (s *Service) list(ctx context.Context, filter Filter) ([]Pocket, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	conditions = append(conditions, "deleted_at IS NULL")

	if filter.CustomerID != nil {
		conditions = append(conditions, fmt.Sprintf("customer_id = $%d", argIndex))
		args = append(args, *filter.CustomerID)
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

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count query
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM customer_pocket %s`, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Data query
	query := fmt.Sprintf(`
		SELECT id, customer_id, pocket_name, currency, status, description, created_at, updated_at, deleted_at
		FROM customer_pocket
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

	var pockets []Pocket
	for rows.Next() {
		var pocket Pocket
		var description sql.NullString
		var deletedAt sql.NullTime

		err := rows.Scan(
			&pocket.ID, &pocket.CustomerID, &pocket.PocketName, &pocket.Currency,
			&pocket.Status, &description, &pocket.CreatedAt, &pocket.UpdatedAt, &deletedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if description.Valid {
			pocket.Description = &description.String
		}
		if deletedAt.Valid {
			pocket.DeletedAt = &deletedAt.Time
		}

		pockets = append(pockets, pocket)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return pockets, total, nil
}

// update updates a pocket.
func (s *Service) update(ctx context.Context, id int64, params UpdateParams) (*Pocket, error) {
	var setClauses []string
	var args []any
	argIndex := 1

	if params.PocketName != nil {
		setClauses = append(setClauses, fmt.Sprintf("pocket_name = $%d", argIndex))
		args = append(args, *params.PocketName)
		argIndex++
	}
	if params.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIndex))
		args = append(args, *params.Description)
		argIndex++
	}

	if len(setClauses) == 0 {
		return s.getByID(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = CURRENT_TIMESTAMP")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE customer_pocket
		SET %s
		WHERE id = $%d AND deleted_at IS NULL
		RETURNING id, customer_id, pocket_name, currency, status, description, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIndex)

	var pocket Pocket
	var description sql.NullString

	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&pocket.ID, &pocket.CustomerID, &pocket.PocketName, &pocket.Currency,
		&pocket.Status, &description, &pocket.CreatedAt, &pocket.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if description.Valid {
		pocket.Description = &description.String
	}

	return &pocket, nil
}

// getBalance retrieves the balance of a pocket.
func (s *Service) getBalance(ctx context.Context, id int64) (*Balance, error) {
	// Use database function if available, otherwise calculate from ledger
	query := `
		SELECT COALESCE(
			(SELECT balance_after FROM customer_pocket_ledger WHERE customer_pocket_id = $1 ORDER BY id DESC LIMIT 1),
			0
		)
	`

	var balance decimal.Decimal
	err := s.db.QueryRowContext(ctx, query, id).Scan(&balance)
	if err != nil {
		return nil, err
	}

	return &Balance{
		PocketID: id,
		Balance:  balance,
	}, nil
}

// delete soft-deletes a pocket.
func (s *Service) delete(ctx context.Context, id int64) error {
	query := `UPDATE customer_pocket SET status = 'deleted', deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = $1`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}

// getByIDAndCustomerTx retrieves a pocket by ID and customer ID within a transaction with FOR UPDATE lock.
func (s *Service) getByIDAndCustomerTx(ctx context.Context, tx *postgres.Tx, id int64, customerID string) (*Pocket, error) {
	query := `
		SELECT id, customer_id, pocket_name, currency, status, description, created_at, updated_at, deleted_at
		FROM customer_pocket
		WHERE id = $1 AND customer_id = $2 AND deleted_at IS NULL
		FOR UPDATE
	`

	var pocket Pocket
	var description sql.NullString
	var deletedAt sql.NullTime

	err := tx.QueryRowContext(ctx, query, id, customerID).Scan(
		&pocket.ID, &pocket.CustomerID, &pocket.PocketName, &pocket.Currency,
		&pocket.Status, &description, &pocket.CreatedAt, &pocket.UpdatedAt, &deletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if description.Valid {
		pocket.Description = &description.String
	}
	if deletedAt.Valid {
		pocket.DeletedAt = &deletedAt.Time
	}

	return &pocket, nil
}

// getBalanceForUpdate retrieves the balance of a pocket within a transaction with FOR UPDATE lock.
func (s *Service) getBalanceForUpdate(ctx context.Context, tx *postgres.Tx, id int64) (*Balance, error) {
	query := `
		SELECT COALESCE(
			(SELECT balance_after FROM customer_pocket_ledger WHERE customer_pocket_id = $1 ORDER BY id DESC LIMIT 1 FOR UPDATE),
			0
		)
	`

	var balance decimal.Decimal
	err := tx.QueryRowContext(ctx, query, id).Scan(&balance)
	if err != nil {
		return nil, err
	}

	return &Balance{
		PocketID: id,
		Balance:  balance,
	}, nil
}

// closeTx closes a pocket within a transaction.
func (s *Service) closeTx(ctx context.Context, tx *postgres.Tx, id int64) error {
	query := `UPDATE customer_pocket SET status = 'closed', updated_at = CURRENT_TIMESTAMP WHERE id = $1`
	_, err := tx.ExecContext(ctx, query, id)
	return err
}

// getLedger retrieves ledger entries for a pocket.
func (s *Service) getLedger(ctx context.Context, id int64, filter LedgerFilter) ([]LedgerEntry, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	conditions = append(conditions, fmt.Sprintf("customer_pocket_id = $%d", argIndex))
	args = append(args, id)
	argIndex++

	if filter.TransactionType != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_type = $%d", argIndex))
		args = append(args, *filter.TransactionType)
		argIndex++
	}
	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_date >= $%d", argIndex))
		args = append(args, *filter.FromDate)
		argIndex++
	}
	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_date <= $%d", argIndex))
		args = append(args, *filter.ToDate)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count query
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM customer_pocket_ledger %s`, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Data query
	query := fmt.Sprintf(`
		SELECT id, customer_pocket_id, transaction_type, debit_amount, credit_amount,
			balance_before, balance_after, reference, transaction_date,
			journal_entry_id, journal_entry_line_id, schedule_id, narration, metadata, created_at
		FROM customer_pocket_ledger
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

	var entries []LedgerEntry
	for rows.Next() {
		var entry LedgerEntry
		var journalEntryID, journalEntryLineID, scheduleID sql.NullInt64
		var narration sql.NullString
		var metadata []byte

		err := rows.Scan(
			&entry.ID, &entry.CustomerPocketID, &entry.TransactionType,
			&entry.DebitAmount, &entry.CreditAmount, &entry.BalanceBefore,
			&entry.BalanceAfter, &entry.Reference, &entry.TransactionDate,
			&journalEntryID, &journalEntryLineID, &scheduleID, &narration, &metadata, &entry.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if journalEntryID.Valid {
			entry.JournalEntryID = &journalEntryID.Int64
		}
		if journalEntryLineID.Valid {
			entry.JournalEntryLineID = &journalEntryLineID.Int64
		}
		if scheduleID.Valid {
			entry.ScheduleID = &scheduleID.Int64
		}
		if narration.Valid {
			entry.Narration = &narration.String
		}
		entry.Metadata = metadata

		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return entries, total, nil
}
