package account

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// create inserts a new account into the database.
func (s *Service) create(ctx context.Context, params CreateParams) (*Account, error) {
	query := `
		INSERT INTO chart_of_account (
			account_code, account_name, account_name_ar, account_type, account_class,
			level_1, level_2, level_3, level_4, level_5,
			parent_account_code, normal_balance, is_control_account, is_suspense_account,
			currency, allows_manual_entry, requires_sub_ledger, is_active, is_system_account,
			description, reconciliation_frequency, ifrs_classification, is_current,
			statement_section, display_order, created_by
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13, $14,
			$15, $16, $17, TRUE, FALSE,
			$18, $19, $20, $21,
			$22, $23, $24
		)
		RETURNING id, account_code, account_name, account_name_ar, account_type, account_class,
			level_1, level_2, level_3, level_4, level_5,
			parent_account_code, normal_balance, is_control_account, is_suspense_account,
			currency, allows_manual_entry, requires_sub_ledger, is_active, is_system_account,
			description, reconciliation_frequency, ifrs_classification, is_current,
			statement_section, display_order, created_by, updated_by, created_at, updated_at
	`

	var a Account
	err := s.db.QueryRowContext(ctx, query,
		params.AccountCode,
		params.AccountName,
		params.AccountNameAr,
		params.AccountType,
		params.AccountClass,
		params.Level1,
		params.Level2,
		params.Level3,
		params.Level4,
		params.Level5,
		params.ParentAccountCode,
		params.NormalBalance,
		params.IsControlAccount,
		params.IsSuspenseAccount,
		params.Currency,
		params.AllowsManualEntry,
		params.RequiresSubLedger,
		params.Description,
		params.ReconciliationFrequency,
		params.IFRSClassification,
		params.IsCurrent,
		params.StatementSection,
		params.DisplayOrder,
		params.CreatedBy,
	).Scan(
		&a.ID,
		&a.AccountCode,
		&a.AccountName,
		&a.AccountNameAr,
		&a.AccountType,
		&a.AccountClass,
		&a.Level1,
		&a.Level2,
		&a.Level3,
		&a.Level4,
		&a.Level5,
		&a.ParentAccountCode,
		&a.NormalBalance,
		&a.IsControlAccount,
		&a.IsSuspenseAccount,
		&a.Currency,
		&a.AllowsManualEntry,
		&a.RequiresSubLedger,
		&a.IsActive,
		&a.IsSystemAccount,
		&a.Description,
		&a.ReconciliationFrequency,
		&a.IFRSClassification,
		&a.IsCurrent,
		&a.StatementSection,
		&a.DisplayOrder,
		&a.CreatedBy,
		&a.UpdatedBy,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.ConstraintName {
			case "chart_of_account_account_code_key":
				return nil, ErrCodeExists
			case "fk_coa_parent":
				return nil, ErrParentNotFound
			case "chk_coa_hierarchy":
				return nil, ErrInvalidHierarchy
			}
		}
		return nil, err
	}

	return &a, nil
}

// getByCode retrieves an account by code.
func (s *Service) getByCode(ctx context.Context, code string) (*Account, error) {
	query := `
		SELECT id, account_code, account_name, account_name_ar, account_type, account_class,
			level_1, level_2, level_3, level_4, level_5,
			parent_account_code, normal_balance, is_control_account, is_suspense_account,
			currency, allows_manual_entry, requires_sub_ledger, is_active, is_system_account,
			description, reconciliation_frequency, ifrs_classification, is_current,
			statement_section, display_order, created_by, updated_by, created_at, updated_at
		FROM chart_of_account
		WHERE account_code = $1
	`

	var a Account
	err := s.db.QueryRowContext(ctx, query, code).Scan(
		&a.ID,
		&a.AccountCode,
		&a.AccountName,
		&a.AccountNameAr,
		&a.AccountType,
		&a.AccountClass,
		&a.Level1,
		&a.Level2,
		&a.Level3,
		&a.Level4,
		&a.Level5,
		&a.ParentAccountCode,
		&a.NormalBalance,
		&a.IsControlAccount,
		&a.IsSuspenseAccount,
		&a.Currency,
		&a.AllowsManualEntry,
		&a.RequiresSubLedger,
		&a.IsActive,
		&a.IsSystemAccount,
		&a.Description,
		&a.ReconciliationFrequency,
		&a.IFRSClassification,
		&a.IsCurrent,
		&a.StatementSection,
		&a.DisplayOrder,
		&a.CreatedBy,
		&a.UpdatedBy,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &a, nil
}

// getByID retrieves an account by ID.
func (s *Service) getByID(ctx context.Context, id int64) (*Account, error) {
	query := `
		SELECT id, account_code, account_name, account_name_ar, account_type, account_class,
			level_1, level_2, level_3, level_4, level_5,
			parent_account_code, normal_balance, is_control_account, is_suspense_account,
			currency, allows_manual_entry, requires_sub_ledger, is_active, is_system_account,
			description, reconciliation_frequency, ifrs_classification, is_current,
			statement_section, display_order, created_by, updated_by, created_at, updated_at
		FROM chart_of_account
		WHERE id = $1
	`

	var a Account
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&a.ID,
		&a.AccountCode,
		&a.AccountName,
		&a.AccountNameAr,
		&a.AccountType,
		&a.AccountClass,
		&a.Level1,
		&a.Level2,
		&a.Level3,
		&a.Level4,
		&a.Level5,
		&a.ParentAccountCode,
		&a.NormalBalance,
		&a.IsControlAccount,
		&a.IsSuspenseAccount,
		&a.Currency,
		&a.AllowsManualEntry,
		&a.RequiresSubLedger,
		&a.IsActive,
		&a.IsSystemAccount,
		&a.Description,
		&a.ReconciliationFrequency,
		&a.IFRSClassification,
		&a.IsCurrent,
		&a.StatementSection,
		&a.DisplayOrder,
		&a.CreatedBy,
		&a.UpdatedBy,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &a, nil
}

// update updates an account.
func (s *Service) update(ctx context.Context, code string, params UpdateParams) (*Account, error) {
	query := `
		UPDATE chart_of_account
		SET account_name = COALESCE($2, account_name),
			account_name_ar = COALESCE($3, account_name_ar),
			normal_balance = COALESCE($4, normal_balance),
			is_control_account = COALESCE($5, is_control_account),
			is_suspense_account = COALESCE($6, is_suspense_account),
			allows_manual_entry = COALESCE($7, allows_manual_entry),
			requires_sub_ledger = COALESCE($8, requires_sub_ledger),
			is_active = COALESCE($9, is_active),
			description = COALESCE($10, description),
			reconciliation_frequency = COALESCE($11, reconciliation_frequency),
			ifrs_classification = COALESCE($12, ifrs_classification),
			is_current = COALESCE($13, is_current),
			statement_section = COALESCE($14, statement_section),
			display_order = COALESCE($15, display_order),
			updated_by = COALESCE($16, updated_by),
			updated_at = NOW()
		WHERE account_code = $1
		RETURNING id, account_code, account_name, account_name_ar, account_type, account_class,
			level_1, level_2, level_3, level_4, level_5,
			parent_account_code, normal_balance, is_control_account, is_suspense_account,
			currency, allows_manual_entry, requires_sub_ledger, is_active, is_system_account,
			description, reconciliation_frequency, ifrs_classification, is_current,
			statement_section, display_order, created_by, updated_by, created_at, updated_at
	`

	var a Account
	err := s.db.QueryRowContext(ctx, query,
		code,
		params.AccountName,
		params.AccountNameAr,
		params.NormalBalance,
		params.IsControlAccount,
		params.IsSuspenseAccount,
		params.AllowsManualEntry,
		params.RequiresSubLedger,
		params.IsActive,
		params.Description,
		params.ReconciliationFrequency,
		params.IFRSClassification,
		params.IsCurrent,
		params.StatementSection,
		params.DisplayOrder,
		params.UpdatedBy,
	).Scan(
		&a.ID,
		&a.AccountCode,
		&a.AccountName,
		&a.AccountNameAr,
		&a.AccountType,
		&a.AccountClass,
		&a.Level1,
		&a.Level2,
		&a.Level3,
		&a.Level4,
		&a.Level5,
		&a.ParentAccountCode,
		&a.NormalBalance,
		&a.IsControlAccount,
		&a.IsSuspenseAccount,
		&a.Currency,
		&a.AllowsManualEntry,
		&a.RequiresSubLedger,
		&a.IsActive,
		&a.IsSystemAccount,
		&a.Description,
		&a.ReconciliationFrequency,
		&a.IFRSClassification,
		&a.IsCurrent,
		&a.StatementSection,
		&a.DisplayOrder,
		&a.CreatedBy,
		&a.UpdatedBy,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &a, nil
}

// list retrieves a paginated list of accounts.
func (s *Service) list(ctx context.Context, filter Filter) ([]Account, int64, error) {
	var conditions []string
	var args []interface{}
	argIndex := 1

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

	if filter.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", argIndex))
		args = append(args, *filter.IsActive)
		argIndex++
	}

	if filter.IsControlAccount != nil {
		conditions = append(conditions, fmt.Sprintf("is_control_account = $%d", argIndex))
		args = append(args, *filter.IsControlAccount)
		argIndex++
	}

	if filter.IsSystemAccount != nil {
		conditions = append(conditions, fmt.Sprintf("is_system_account = $%d", argIndex))
		args = append(args, *filter.IsSystemAccount)
		argIndex++
	}

	if filter.Currency != nil {
		conditions = append(conditions, fmt.Sprintf("currency = $%d", argIndex))
		args = append(args, *filter.Currency)
		argIndex++
	}

	if filter.ParentCode != nil {
		conditions = append(conditions, fmt.Sprintf("parent_account_code = $%d", argIndex))
		args = append(args, *filter.ParentCode)
		argIndex++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		conditions = append(conditions, fmt.Sprintf("(LOWER(account_code) LIKE $%d OR LOWER(account_name) LIKE $%d)", argIndex, argIndex))
		args = append(args, searchPattern)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM chart_of_account " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, account_code, account_name, account_name_ar, account_type, account_class,
			level_1, level_2, level_3, level_4, level_5,
			parent_account_code, normal_balance, is_control_account, is_suspense_account,
			currency, allows_manual_entry, requires_sub_ledger, is_active, is_system_account,
			description, reconciliation_frequency, ifrs_classification, is_current,
			statement_section, display_order, created_by, updated_by, created_at, updated_at
		FROM chart_of_account
		%s
		ORDER BY display_order, account_code
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	accounts := []Account{}
	for rows.Next() {
		var a Account
		if err := rows.Scan(
			&a.ID,
			&a.AccountCode,
			&a.AccountName,
			&a.AccountNameAr,
			&a.AccountType,
			&a.AccountClass,
			&a.Level1,
			&a.Level2,
			&a.Level3,
			&a.Level4,
			&a.Level5,
			&a.ParentAccountCode,
			&a.NormalBalance,
			&a.IsControlAccount,
			&a.IsSuspenseAccount,
			&a.Currency,
			&a.AllowsManualEntry,
			&a.RequiresSubLedger,
			&a.IsActive,
			&a.IsSystemAccount,
			&a.Description,
			&a.ReconciliationFrequency,
			&a.IFRSClassification,
			&a.IsCurrent,
			&a.StatementSection,
			&a.DisplayOrder,
			&a.CreatedBy,
			&a.UpdatedBy,
			&a.CreatedAt,
			&a.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		accounts = append(accounts, a)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return accounts, total, nil
}

// getChildren retrieves all child accounts for a parent code.
func (s *Service) getChildren(ctx context.Context, parentCode string) ([]Account, error) {
	query := `
		SELECT id, account_code, account_name, account_name_ar, account_type, account_class,
			level_1, level_2, level_3, level_4, level_5,
			parent_account_code, normal_balance, is_control_account, is_suspense_account,
			currency, allows_manual_entry, requires_sub_ledger, is_active, is_system_account,
			description, reconciliation_frequency, ifrs_classification, is_current,
			statement_section, display_order, created_by, updated_by, created_at, updated_at
		FROM chart_of_account
		WHERE parent_account_code = $1
		ORDER BY display_order, account_code
	`

	rows, err := s.db.QueryContext(ctx, query, parentCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []Account
	for rows.Next() {
		var a Account
		if err := rows.Scan(
			&a.ID,
			&a.AccountCode,
			&a.AccountName,
			&a.AccountNameAr,
			&a.AccountType,
			&a.AccountClass,
			&a.Level1,
			&a.Level2,
			&a.Level3,
			&a.Level4,
			&a.Level5,
			&a.ParentAccountCode,
			&a.NormalBalance,
			&a.IsControlAccount,
			&a.IsSuspenseAccount,
			&a.Currency,
			&a.AllowsManualEntry,
			&a.RequiresSubLedger,
			&a.IsActive,
			&a.IsSystemAccount,
			&a.Description,
			&a.ReconciliationFrequency,
			&a.IFRSClassification,
			&a.IsCurrent,
			&a.StatementSection,
			&a.DisplayOrder,
			&a.CreatedBy,
			&a.UpdatedBy,
			&a.CreatedAt,
			&a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}

	return accounts, rows.Err()
}

// getHierarchy retrieves the full account hierarchy using recursive CTE.
func (s *Service) getHierarchy(ctx context.Context, parentCode *string) ([]Account, error) {
	query := `
		WITH RECURSIVE account_tree AS (
			SELECT id, account_code, account_name, account_name_ar, account_type, account_class,
				level_1, level_2, level_3, level_4, level_5,
				parent_account_code, normal_balance, is_control_account, is_suspense_account,
				currency, allows_manual_entry, requires_sub_ledger, is_active, is_system_account,
				description, reconciliation_frequency, ifrs_classification, is_current,
				statement_section, display_order, created_by, updated_by, created_at, updated_at,
				0 as depth
			FROM chart_of_account
			WHERE ($1::VARCHAR IS NULL AND parent_account_code IS NULL) OR parent_account_code = $1

			UNION ALL

			SELECT c.id, c.account_code, c.account_name, c.account_name_ar, c.account_type, c.account_class,
				c.level_1, c.level_2, c.level_3, c.level_4, c.level_5,
				c.parent_account_code, c.normal_balance, c.is_control_account, c.is_suspense_account,
				c.currency, c.allows_manual_entry, c.requires_sub_ledger, c.is_active, c.is_system_account,
				c.description, c.reconciliation_frequency, c.ifrs_classification, c.is_current,
				c.statement_section, c.display_order, c.created_by, c.updated_by, c.created_at, c.updated_at,
				t.depth + 1
			FROM chart_of_account c
			INNER JOIN account_tree t ON c.parent_account_code = t.account_code
		)
		SELECT id, account_code, account_name, account_name_ar, account_type, account_class,
			level_1, level_2, level_3, level_4, level_5,
			parent_account_code, normal_balance, is_control_account, is_suspense_account,
			currency, allows_manual_entry, requires_sub_ledger, is_active, is_system_account,
			description, reconciliation_frequency, ifrs_classification, is_current,
			statement_section, display_order, created_by, updated_by, created_at, updated_at
		FROM account_tree
		ORDER BY display_order, account_code
	`

	rows, err := s.db.QueryContext(ctx, query, parentCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []Account
	for rows.Next() {
		var a Account
		if err := rows.Scan(
			&a.ID,
			&a.AccountCode,
			&a.AccountName,
			&a.AccountNameAr,
			&a.AccountType,
			&a.AccountClass,
			&a.Level1,
			&a.Level2,
			&a.Level3,
			&a.Level4,
			&a.Level5,
			&a.ParentAccountCode,
			&a.NormalBalance,
			&a.IsControlAccount,
			&a.IsSuspenseAccount,
			&a.Currency,
			&a.AllowsManualEntry,
			&a.RequiresSubLedger,
			&a.IsActive,
			&a.IsSystemAccount,
			&a.Description,
			&a.ReconciliationFrequency,
			&a.IFRSClassification,
			&a.IsCurrent,
			&a.StatementSection,
			&a.DisplayOrder,
			&a.CreatedBy,
			&a.UpdatedBy,
			&a.CreatedAt,
			&a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}

	return accounts, rows.Err()
}
