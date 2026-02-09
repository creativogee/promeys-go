package points

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/shopspring/decimal"
)

// getBalance retrieves the points balance for an owner.
func (s *Service) getBalance(ctx context.Context, ownerID string, ownerType OwnerType) (*PointsBalance, error) {
	table := s.getBalanceTable(ownerType)
	ownerCol := s.getOwnerColumn(ownerType)

	query := fmt.Sprintf(`
		SELECT id, %s, total_earned, total_redeemed, total_expired,
			current_balance, lifetime_value, tier, tier_expires_at,
			last_activity_at, points_converted_at, created_at, updated_at
		FROM %s
		WHERE %s = $1
	`, ownerCol, table, ownerCol)

	var b PointsBalance
	err := s.db.QueryRowContext(ctx, query, ownerID).Scan(
		&b.ID,
		&b.OwnerID,
		&b.TotalEarned,
		&b.TotalRedeemed,
		&b.TotalExpired,
		&b.CurrentBalance,
		&b.LifetimeValue,
		&b.Tier,
		&b.TierExpiresAt,
		&b.LastActivityAt,
		&b.PointsConvertedAt,
		&b.CreatedAt,
		&b.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBalanceNotFound
		}
		return nil, err
	}

	b.OwnerType = ownerType
	return &b, nil
}

// ensureBalance ensures a points balance exists for an owner.
func (s *Service) ensureBalance(ctx context.Context, ownerID string, ownerType OwnerType) (*PointsBalance, error) {
	// Try to get existing balance
	balance, err := s.getBalance(ctx, ownerID, ownerType)
	if err == nil {
		return balance, nil
	}

	if !errors.Is(err, ErrBalanceNotFound) {
		return nil, err
	}

	// Create new balance
	table := s.getBalanceTable(ownerType)
	ownerCol := s.getOwnerColumn(ownerType)

	query := fmt.Sprintf(`
		INSERT INTO %s (%s, total_earned, total_redeemed, total_expired, current_balance, lifetime_value)
		VALUES ($1, 0, 0, 0, 0, 0)
		ON CONFLICT (%s) DO NOTHING
		RETURNING id, %s, total_earned, total_redeemed, total_expired,
			current_balance, lifetime_value, tier, tier_expires_at,
			last_activity_at, points_converted_at, created_at, updated_at
	`, table, ownerCol, ownerCol, ownerCol)

	var b PointsBalance
	err = s.db.QueryRowContext(ctx, query, ownerID).Scan(
		&b.ID,
		&b.OwnerID,
		&b.TotalEarned,
		&b.TotalRedeemed,
		&b.TotalExpired,
		&b.CurrentBalance,
		&b.LifetimeValue,
		&b.Tier,
		&b.TierExpiresAt,
		&b.LastActivityAt,
		&b.PointsConvertedAt,
		&b.CreatedAt,
		&b.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Concurrent insert, retry get
			return s.getBalance(ctx, ownerID, ownerType)
		}
		return nil, err
	}

	b.OwnerType = ownerType
	return &b, nil
}

// earnPoints records a points earn transaction.
func (s *Service) earnPoints(ctx context.Context, txn *PointsTransaction) error {
	// Start transaction
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Update balance
	balanceTable := s.getBalanceTable(txn.OwnerType)
	ownerCol := s.getOwnerColumn(txn.OwnerType)

	updateQuery := fmt.Sprintf(`
		UPDATE %s
		SET current_balance = current_balance + $2,
			total_earned = total_earned + $2,
			lifetime_value = lifetime_value + $2,
			last_activity_at = NOW(),
			updated_at = NOW()
		WHERE %s = $1
	`, balanceTable, ownerCol)

	_, err = tx.ExecContext(ctx, updateQuery, txn.OwnerID, txn.Points)
	if err != nil {
		return err
	}

	// Record transaction
	txnTable := s.getTransactionTable(txn.OwnerType)

	insertQuery := fmt.Sprintf(`
		INSERT INTO %s (
			transaction_reference, %s, type, points, balance_before, balance_after,
			reference, rule_id, description, metadata
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at
	`, txnTable, ownerCol)

	err = tx.QueryRowContext(ctx, insertQuery,
		txn.TransactionID,
		txn.OwnerID,
		txn.Type,
		txn.Points,
		txn.BalanceBefore,
		txn.BalanceAfter,
		txn.Reference,
		txn.RuleID,
		txn.Description,
		txn.Metadata,
	).Scan(&txn.ID, &txn.CreatedAt)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// earnPointsTx records a points earn transaction within an existing transaction.
func (s *Service) earnPointsTx(ctx context.Context, tx *postgres.Tx, txn *PointsTransaction) error {
	// Update balance
	balanceTable := s.getBalanceTable(txn.OwnerType)
	ownerCol := s.getOwnerColumn(txn.OwnerType)

	updateQuery := fmt.Sprintf(`
		UPDATE %s
		SET current_balance = current_balance + $2,
			total_earned = total_earned + $2,
			lifetime_value = lifetime_value + $2,
			last_activity_at = NOW(),
			updated_at = NOW()
		WHERE %s = $1
	`, balanceTable, ownerCol)

	_, err := tx.ExecContext(ctx, updateQuery, txn.OwnerID, txn.Points)
	if err != nil {
		return err
	}

	// Record transaction
	txnTable := s.getTransactionTable(txn.OwnerType)

	insertQuery := fmt.Sprintf(`
		INSERT INTO %s (
			transaction_reference, %s, type, points, balance_before, balance_after,
			reference, rule_id, description, metadata
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at
	`, txnTable, ownerCol)

	return tx.QueryRowContext(ctx, insertQuery,
		txn.TransactionID,
		txn.OwnerID,
		txn.Type,
		txn.Points,
		txn.BalanceBefore,
		txn.BalanceAfter,
		txn.Reference,
		txn.RuleID,
		txn.Description,
		txn.Metadata,
	).Scan(&txn.ID, &txn.CreatedAt)
}

// redeemPointsTx redeems points within an existing transaction.
func (s *Service) redeemPointsTx(ctx context.Context, tx *postgres.Tx, txn *PointsTransaction) error {
	// Update balance
	balanceTable := s.getBalanceTable(txn.OwnerType)
	ownerCol := s.getOwnerColumn(txn.OwnerType)

	updateQuery := fmt.Sprintf(`
		UPDATE %s
		SET current_balance = current_balance - $2,
			total_redeemed = total_redeemed + $2,
			points_converted_at = NOW(),
			last_activity_at = NOW(),
			updated_at = NOW()
		WHERE %s = $1
	`, balanceTable, ownerCol)

	_, err := tx.ExecContext(ctx, updateQuery, txn.OwnerID, txn.Points)
	if err != nil {
		return err
	}

	// Record transaction
	txnTable := s.getTransactionTable(txn.OwnerType)

	insertQuery := fmt.Sprintf(`
		INSERT INTO %s (
			reference, %s, type, points, balance_before, balance_after,
			description, metadata
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`, txnTable, ownerCol)

	return tx.QueryRowContext(ctx, insertQuery,
		txn.TransactionID,
		txn.OwnerID,
		txn.Type,
		txn.Points,
		txn.BalanceBefore,
		txn.BalanceAfter,
		txn.Description,
		txn.Metadata,
	).Scan(&txn.ID, &txn.CreatedAt)
}

// redeemPoints redeems points and posts a journal entry.
func (s *Service) redeemPoints(ctx context.Context, txn *PointsTransaction, moneyAmount decimal.Decimal, narration *string) error {
	// Start transaction
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Update balance
	balanceTable := s.getBalanceTable(txn.OwnerType)
	ownerCol := s.getOwnerColumn(txn.OwnerType)

	updateQuery := fmt.Sprintf(`
		UPDATE %s
		SET current_balance = current_balance - $2,
			total_redeemed = total_redeemed + $2,
			points_converted_at = NOW(),
			last_activity_at = NOW(),
			updated_at = NOW()
		WHERE %s = $1
	`, balanceTable, ownerCol)

	_, err = tx.ExecContext(ctx, updateQuery, txn.OwnerID, txn.Points)
	if err != nil {
		return err
	}

	// Record transaction
	txnTable := s.getTransactionTable(txn.OwnerType)

	insertQuery := fmt.Sprintf(`
		INSERT INTO %s (
			reference, %s, type, points, balance_before, balance_after,
			description, metadata
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`, txnTable, ownerCol)

	err = tx.QueryRowContext(ctx, insertQuery,
		txn.TransactionID,
		txn.OwnerID,
		txn.Type,
		txn.Points,
		txn.BalanceBefore,
		txn.BalanceAfter,
		txn.Description,
		txn.Metadata,
	).Scan(&txn.ID, &txn.CreatedAt)
	if err != nil {
		return err
	}

	// Post journal entry for the monetary value
	// Note: This would use the posting rule engine and post_journal_entry()
	// For now, we'll just commit the points deduction
	// The actual journal entry posting depends on the posting rule configuration

	return tx.Commit()
}

// adjustPoints adjusts the points balance.
func (s *Service) adjustPoints(ctx context.Context, txn *PointsTransaction) error {
	// Start transaction
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Update balance
	balanceTable := s.getBalanceTable(txn.OwnerType)
	ownerCol := s.getOwnerColumn(txn.OwnerType)

	// Positive adjustment increases, negative decreases
	updateQuery := fmt.Sprintf(`
		UPDATE %s
		SET current_balance = current_balance + $2,
			last_activity_at = NOW(),
			updated_at = NOW()
		WHERE %s = $1
	`, balanceTable, ownerCol)

	_, err = tx.ExecContext(ctx, updateQuery, txn.OwnerID, txn.Points)
	if err != nil {
		return err
	}

	// Record transaction
	txnTable := s.getTransactionTable(txn.OwnerType)

	insertQuery := fmt.Sprintf(`
		INSERT INTO %s (
			reference, %s, type, points, balance_before, balance_after,
			description, metadata
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`, txnTable, ownerCol)

	err = tx.QueryRowContext(ctx, insertQuery,
		txn.TransactionID,
		txn.OwnerID,
		txn.Type,
		txn.Points,
		txn.BalanceBefore,
		txn.BalanceAfter,
		txn.Description,
		txn.Metadata,
	).Scan(&txn.ID, &txn.CreatedAt)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// listTransactions lists points transactions with filters.
func (s *Service) listTransactions(ctx context.Context, filter TransactionFilter) ([]PointsTransaction, int64, error) {
	if filter.OwnerType == nil {
		return nil, 0, ErrInvalidOwnerType
	}

	table := s.getTransactionTable(*filter.OwnerType)
	ownerCol := s.getOwnerColumn(*filter.OwnerType)

	var conditions []string
	var args []any
	argIndex := 1

	if filter.OwnerID != nil {
		conditions = append(conditions, fmt.Sprintf("%s = $%d", ownerCol, argIndex))
		args = append(args, *filter.OwnerID)
		argIndex++
	}

	if filter.Type != nil {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argIndex))
		args = append(args, *filter.Type)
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
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s %s", table, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []PointsTransaction{}, 0, nil
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, transaction_reference, %s, type, points, balance_before, balance_after,
			reference, rule_id, description, expires_at, metadata, created_at
		FROM %s
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, ownerCol, table, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var transactions []PointsTransaction
	for rows.Next() {
		var t PointsTransaction
		if err := rows.Scan(
			&t.ID,
			&t.TransactionID,
			&t.OwnerID,
			&t.Type,
			&t.Points,
			&t.BalanceBefore,
			&t.BalanceAfter,
			&t.Reference,
			&t.RuleID,
			&t.Description,
			&t.ExpiresAt,
			&t.Metadata,
			&t.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		t.OwnerType = *filter.OwnerType
		transactions = append(transactions, t)
	}

	return transactions, total, rows.Err()
}

// expirePoints expires points that have passed their expiration date.
// Processes both customer and business points tables.
func (s *Service) expirePoints(ctx context.Context) (int64, error) {
	var totalExpired int64

	for _, ownerType := range []OwnerType{OwnerTypeCustomer, OwnerTypeBusiness} {
		count, err := s.expirePointsForOwnerType(ctx, ownerType)
		if err != nil {
			return totalExpired, fmt.Errorf("expire %s points: %w", ownerType, err)
		}
		totalExpired += count
	}

	return totalExpired, nil
}

// expirePointsForOwnerType expires points for a specific owner type.
func (s *Service) expirePointsForOwnerType(ctx context.Context, ownerType OwnerType) (int64, error) {
	txnTable := s.getTransactionTable(ownerType)
	balanceTable := s.getBalanceTable(ownerType)
	ownerCol := s.getOwnerColumn(ownerType)

	// Find owners with expiring earn transactions, grouped by owner
	query := fmt.Sprintf(`
		SELECT %s, SUM(points) as expiring_points
		FROM %s
		WHERE type = 'earn'
			AND expires_at IS NOT NULL
			AND expires_at <= NOW()
		GROUP BY %s
	`, ownerCol, txnTable, ownerCol)

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	type ownerExpiry struct {
		ownerID string
		points  decimal.Decimal
	}

	var expiries []ownerExpiry
	for rows.Next() {
		var e ownerExpiry
		if err := rows.Scan(&e.ownerID, &e.points); err != nil {
			return 0, err
		}
		expiries = append(expiries, e)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	if len(expiries) == 0 {
		return 0, nil
	}

	var count int64
	for _, e := range expiries {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return count, err
		}

		// Get current balance
		var currentBalance decimal.Decimal
		balanceQuery := fmt.Sprintf(`SELECT current_balance FROM %s WHERE %s = $1 FOR UPDATE`, balanceTable, ownerCol)
		if err := tx.QueryRowContext(ctx, balanceQuery, e.ownerID).Scan(&currentBalance); err != nil {
			tx.Rollback()
			continue // Skip if no balance record
		}

		// Cap expiring points at current balance
		expiringPoints := e.points
		if expiringPoints.GreaterThan(currentBalance) {
			expiringPoints = currentBalance
		}

		if expiringPoints.LessThanOrEqual(decimal.Zero) {
			tx.Rollback()
			continue
		}

		// Update balance
		updateQuery := fmt.Sprintf(`
			UPDATE %s
			SET current_balance = current_balance - $2,
				total_expired = total_expired + $2,
				last_activity_at = NOW(),
				updated_at = NOW()
			WHERE %s = $1
		`, balanceTable, ownerCol)

		if _, err := tx.ExecContext(ctx, updateQuery, e.ownerID, expiringPoints); err != nil {
			tx.Rollback()
			return count, err
		}

		// Create expire transaction record (no CBS transaction; transaction_reference is NULL)
		insertQuery := fmt.Sprintf(`
			INSERT INTO %s (
				transaction_reference, %s, type, points, balance_before, balance_after,
				description
			) VALUES (NULL, $1, 'expire', $2, $3, $4, 'Points expired')
		`, txnTable, ownerCol)

		balanceAfter := currentBalance.Sub(expiringPoints)

		if _, err := tx.ExecContext(ctx, insertQuery,
			e.ownerID, expiringPoints, currentBalance, balanceAfter,
		); err != nil {
			tx.Rollback()
			return count, err
		}

		// Clear expires_at on processed earn transactions
		clearQuery := fmt.Sprintf(`
			UPDATE %s
			SET expires_at = NULL
			WHERE %s = $1 AND type = 'earn'
				AND expires_at IS NOT NULL AND expires_at <= NOW()
		`, txnTable, ownerCol)

		if _, err := tx.ExecContext(ctx, clearQuery, e.ownerID); err != nil {
			tx.Rollback()
			return count, err
		}

		if err := tx.Commit(); err != nil {
			return count, err
		}
		count++
	}

	return count, nil
}

// Earn Rules Repository

// createRule creates a new earn rule.
func (s *Service) createRule(ctx context.Context, params CreateRuleParams) (*EarnRule, error) {
	query := `
		INSERT INTO points_earn_rule (
			name, description, transaction_type, points_amount, multiplier,
			min_amount, max_amount, is_active, starts_at, ends_at, metadata
		) VALUES ($1, $2, $3, $4, $5, $6, $7, true, $8, $9, $10)
		RETURNING id, name, description, transaction_type, points_amount, multiplier,
			min_amount, max_amount, is_active, starts_at, ends_at, metadata, created_at, updated_at
	`

	var r EarnRule
	err := s.db.QueryRowContext(ctx, query,
		params.Name,
		params.Description,
		params.TransactionType,
		params.PointsAmount,
		params.Multiplier,
		params.MinAmount,
		params.MaxAmount,
		params.StartsAt,
		params.EndsAt,
		params.Metadata,
	).Scan(
		&r.ID,
		&r.Name,
		&r.Description,
		&r.TransactionType,
		&r.PointsAmount,
		&r.Multiplier,
		&r.MinAmount,
		&r.MaxAmount,
		&r.IsActive,
		&r.StartsAt,
		&r.EndsAt,
		&r.Metadata,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &r, nil
}

// getRule retrieves an earn rule by ID.
func (s *Service) getRule(ctx context.Context, id int64) (*EarnRule, error) {
	query := `
		SELECT id, name, description, transaction_type, points_amount, multiplier,
			min_amount, max_amount, is_active, starts_at, ends_at, metadata, created_at, updated_at
		FROM points_earn_rule
		WHERE id = $1
	`

	var r EarnRule
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&r.ID,
		&r.Name,
		&r.Description,
		&r.TransactionType,
		&r.PointsAmount,
		&r.Multiplier,
		&r.MinAmount,
		&r.MaxAmount,
		&r.IsActive,
		&r.StartsAt,
		&r.EndsAt,
		&r.Metadata,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRuleNotFound
		}
		return nil, err
	}

	return &r, nil
}

// getActiveRule retrieves an active earn rule for a transaction type.
func (s *Service) getActiveRule(ctx context.Context, transactionType string) (*EarnRule, error) {
	query := `
		SELECT id, name, description, transaction_type, points_amount, multiplier,
			min_amount, max_amount, is_active, starts_at, ends_at, metadata, created_at, updated_at
		FROM points_earn_rule
		WHERE transaction_type = $1 AND is_active = true
			AND (starts_at IS NULL OR starts_at <= NOW())
			AND (ends_at IS NULL OR ends_at > NOW())
		ORDER BY created_at DESC
		LIMIT 1
	`

	var r EarnRule
	err := s.db.QueryRowContext(ctx, query, transactionType).Scan(
		&r.ID,
		&r.Name,
		&r.Description,
		&r.TransactionType,
		&r.PointsAmount,
		&r.Multiplier,
		&r.MinAmount,
		&r.MaxAmount,
		&r.IsActive,
		&r.StartsAt,
		&r.EndsAt,
		&r.Metadata,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRuleNotFound
		}
		return nil, err
	}

	return &r, nil
}

// updateRule updates an earn rule.
func (s *Service) updateRule(ctx context.Context, id int64, params UpdateRuleParams) (*EarnRule, error) {
	query := `
		UPDATE points_earn_rule
		SET name = COALESCE($2, name),
			description = COALESCE($3, description),
			points_amount = COALESCE($4, points_amount),
			multiplier = COALESCE($5, multiplier),
			min_amount = COALESCE($6, min_amount),
			max_amount = COALESCE($7, max_amount),
			is_active = COALESCE($8, is_active),
			starts_at = COALESCE($9, starts_at),
			ends_at = COALESCE($10, ends_at),
			metadata = COALESCE($11, metadata),
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, description, transaction_type, points_amount, multiplier,
			min_amount, max_amount, is_active, starts_at, ends_at, metadata, created_at, updated_at
	`

	var r EarnRule
	err := s.db.QueryRowContext(ctx, query,
		id,
		params.Name,
		params.Description,
		params.PointsAmount,
		params.Multiplier,
		params.MinAmount,
		params.MaxAmount,
		params.IsActive,
		params.StartsAt,
		params.EndsAt,
		params.Metadata,
	).Scan(
		&r.ID,
		&r.Name,
		&r.Description,
		&r.TransactionType,
		&r.PointsAmount,
		&r.Multiplier,
		&r.MinAmount,
		&r.MaxAmount,
		&r.IsActive,
		&r.StartsAt,
		&r.EndsAt,
		&r.Metadata,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRuleNotFound
		}
		return nil, err
	}

	return &r, nil
}

// listRules lists earn rules with filters.
func (s *Service) listRules(ctx context.Context, filter RuleFilter) ([]EarnRule, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	if filter.TransactionType != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_type = $%d", argIndex))
		args = append(args, *filter.TransactionType)
		argIndex++
	}

	if filter.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", argIndex))
		args = append(args, *filter.IsActive)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM points_earn_rule %s", whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []EarnRule{}, 0, nil
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, name, description, transaction_type, points_amount, multiplier,
			min_amount, max_amount, is_active, starts_at, ends_at, metadata, created_at, updated_at
		FROM points_earn_rule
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

	var rules []EarnRule
	for rows.Next() {
		var r EarnRule
		if err := rows.Scan(
			&r.ID,
			&r.Name,
			&r.Description,
			&r.TransactionType,
			&r.PointsAmount,
			&r.Multiplier,
			&r.MinAmount,
			&r.MaxAmount,
			&r.IsActive,
			&r.StartsAt,
			&r.EndsAt,
			&r.Metadata,
			&r.CreatedAt,
			&r.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		rules = append(rules, r)
	}

	return rules, total, rows.Err()
}

// Helper methods

func (s *Service) getBalanceTable(ownerType OwnerType) string {
	if ownerType == OwnerTypeBusiness {
		return "business_points_balance"
	}
	return "customer_points_balance"
}

func (s *Service) getTransactionTable(ownerType OwnerType) string {
	if ownerType == OwnerTypeBusiness {
		return "business_points_transaction"
	}
	return "customer_points_transaction"
}

func (s *Service) getOwnerColumn(ownerType OwnerType) string {
	if ownerType == OwnerTypeBusiness {
		return "business_id"
	}
	return "customer_id"
}
