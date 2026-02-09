package posting

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// getRule retrieves a posting rule by ID.
func (s *Service) getRule(ctx context.Context, id int64) (*Rule, error) {
	query := `
		SELECT
			id, name, transaction_type, config, is_active, description, version, created_at, updated_at
		FROM posting_rule
		WHERE id = $1
	`

	var rule Rule
	var configJSON []byte
	var description sql.NullString

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&rule.ID, &rule.Name, &rule.TransactionType, &configJSON,
		&rule.IsActive, &description, &rule.Version, &rule.CreatedAt, &rule.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRuleNotFound
		}
		return nil, err
	}

	if err := json.Unmarshal(configJSON, &rule.Config); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	if description.Valid {
		rule.Description = &description.String
	}

	return &rule, nil
}

// getActiveRule retrieves an active posting rule by transaction type.
func (s *Service) getActiveRule(ctx context.Context, transactionType string) (*Rule, error) {
	query := `
		SELECT
			id, name, transaction_type, config, is_active, description, version, created_at, updated_at
		FROM posting_rule
		WHERE transaction_type = $1 AND is_active = true
	`

	var rule Rule
	var configJSON []byte
	var description sql.NullString

	err := s.db.QueryRowContext(ctx, query, transactionType).Scan(
		&rule.ID, &rule.Name, &rule.TransactionType, &configJSON,
		&rule.IsActive, &description, &rule.Version, &rule.CreatedAt, &rule.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNoActiveRule
		}
		return nil, err
	}

	if err := json.Unmarshal(configJSON, &rule.Config); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	if description.Valid {
		rule.Description = &description.String
	}

	return &rule, nil
}

// listRules lists posting rules with optional filtering.
func (s *Service) listRules(ctx context.Context, filter Filter) ([]Rule, int64, error) {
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

	// Count query
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM posting_rule %s`, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Data query
	query := fmt.Sprintf(`
		SELECT
			id, name, transaction_type, config, is_active, description, version, created_at, updated_at
		FROM posting_rule
		%s
		ORDER BY name
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var rules []Rule
	for rows.Next() {
		var rule Rule
		var configJSON []byte
		var description sql.NullString

		err := rows.Scan(
			&rule.ID, &rule.Name, &rule.TransactionType, &configJSON,
			&rule.IsActive, &description, &rule.Version, &rule.CreatedAt, &rule.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if err := json.Unmarshal(configJSON, &rule.Config); err != nil {
			return nil, 0, fmt.Errorf("unmarshal config: %w", err)
		}

		if description.Valid {
			rule.Description = &description.String
		}

		rules = append(rules, rule)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return rules, total, nil
}

// createRule creates a new posting rule.
func (s *Service) createRule(ctx context.Context, params CreateParams) (*Rule, error) {
	configJSON, err := json.Marshal(params.Config)
	if err != nil {
		return nil, fmt.Errorf("marshal config: %w", err)
	}

	query := `
		INSERT INTO posting_rule (name, transaction_type, config, is_active, description, version)
		VALUES ($1, $2, $3, true, $4, 1)
		RETURNING id, name, transaction_type, config, is_active, description, version, created_at, updated_at
	`

	var rule Rule
	var returnedConfigJSON []byte
	var description sql.NullString

	err = s.db.QueryRowContext(ctx, query,
		params.Name, params.TransactionType, configJSON, params.Description,
	).Scan(
		&rule.ID, &rule.Name, &rule.TransactionType, &returnedConfigJSON,
		&rule.IsActive, &description, &rule.Version, &rule.CreatedAt, &rule.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.ConstraintName == "uq_pr_transaction_type" {
				return nil, ErrDuplicateTransactionType
			}
		}
		return nil, err
	}

	if err := json.Unmarshal(returnedConfigJSON, &rule.Config); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	if description.Valid {
		rule.Description = &description.String
	}

	return &rule, nil
}

// updateRule updates an existing posting rule.
func (s *Service) updateRule(ctx context.Context, id int64, params UpdateParams) (*Rule, error) {
	// Get current rule for versioning
	current, err := s.getRule(ctx, id)
	if err != nil {
		return nil, err
	}

	// Build update query
	var setClauses []string
	var args []any
	argIndex := 1

	if params.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, *params.Name)
		argIndex++
	}
	if params.Config != nil {
		configJSON, err := json.Marshal(params.Config)
		if err != nil {
			return nil, fmt.Errorf("marshal config: %w", err)
		}
		setClauses = append(setClauses, fmt.Sprintf("config = $%d", argIndex))
		args = append(args, configJSON)
		argIndex++
	}
	if params.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIndex))
		args = append(args, *params.Description)
		argIndex++
	}
	if params.IsActive != nil {
		setClauses = append(setClauses, fmt.Sprintf("is_active = $%d", argIndex))
		args = append(args, *params.IsActive)
		argIndex++
	}

	// Always increment version
	setClauses = append(setClauses, fmt.Sprintf("version = $%d", argIndex))
	args = append(args, current.Version+1)
	argIndex++

	setClauses = append(setClauses, "updated_at = CURRENT_TIMESTAMP")

	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE posting_rule
		SET %s
		WHERE id = $%d
		RETURNING id, name, transaction_type, config, is_active, description, version, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIndex)

	var rule Rule
	var configJSON []byte
	var description sql.NullString

	err = s.db.QueryRowContext(ctx, query, args...).Scan(
		&rule.ID, &rule.Name, &rule.TransactionType, &configJSON,
		&rule.IsActive, &description, &rule.Version, &rule.CreatedAt, &rule.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRuleNotFound
		}
		return nil, err
	}

	if err := json.Unmarshal(configJSON, &rule.Config); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	if description.Valid {
		rule.Description = &description.String
	}

	return &rule, nil
}
