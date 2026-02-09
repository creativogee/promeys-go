package fee

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Service) create(ctx context.Context, id string, params CreateParams) (*Config, error) {
	q := `
		INSERT INTO fee_config (
			id, fee_type, fee_name, country, currency, calculation_method,
			static_amount, percentage_rate, minimum_fee, maximum_fee,
			formula_expression, tier_config, description
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, fee_type, fee_name, country, currency, calculation_method,
			static_amount, percentage_rate, minimum_fee, maximum_fee,
			formula_expression, tier_config, is_active, description, version,
			created_at, updated_at
	`
	var c Config
	err := s.db.QueryRowContext(ctx, q,
		id, params.FeeType, params.FeeName, params.Country, params.Currency,
		params.CalculationMethod, params.StaticAmount, params.PercentageRate,
		params.MinimumFee, params.MaximumFee, params.FormulaExpression,
		params.TierConfig, params.Description,
	).Scan(
		&c.ID, &c.FeeType, &c.FeeName, &c.Country, &c.Currency, &c.CalculationMethod,
		&c.StaticAmount, &c.PercentageRate, &c.MinimumFee, &c.MaximumFee,
		&c.FormulaExpression, &c.TierConfig, &c.IsActive, &c.Description, &c.Version,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.ConstraintName == "uq_fee_config_type_country" {
			return nil, ErrConfigAlreadyExists
		}
		return nil, err
	}
	return &c, nil
}

func (s *Service) getByID(ctx context.Context, id string) (*Config, error) {
	q := `
		SELECT id, fee_type, fee_name, country, currency, calculation_method,
			static_amount, percentage_rate, minimum_fee, maximum_fee,
			formula_expression, tier_config, is_active, description, version,
			created_at, updated_at
		FROM fee_config WHERE id = $1
	`
	var c Config
	err := s.db.QueryRowContext(ctx, q, id).Scan(
		&c.ID, &c.FeeType, &c.FeeName, &c.Country, &c.Currency, &c.CalculationMethod,
		&c.StaticAmount, &c.PercentageRate, &c.MinimumFee, &c.MaximumFee,
		&c.FormulaExpression, &c.TierConfig, &c.IsActive, &c.Description, &c.Version,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrConfigNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (s *Service) list(ctx context.Context, filter Filter) ([]Config, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1
	if filter.FeeType != nil {
		conditions = append(conditions, fmt.Sprintf("fee_type = $%d", argIdx))
		args = append(args, *filter.FeeType)
		argIdx++
	}
	if filter.Country != nil && *filter.Country != "" {
		conditions = append(conditions, fmt.Sprintf("country = $%d", argIdx))
		args = append(args, *filter.Country)
		argIdx++
	}
	if filter.Currency != nil && *filter.Currency != "" {
		conditions = append(conditions, fmt.Sprintf("currency = $%d", argIdx))
		args = append(args, *filter.Currency)
		argIdx++
	}
	if filter.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *filter.IsActive)
		argIdx++
	}
	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}
	countQ := "SELECT COUNT(*) FROM fee_config " + where
	var total int64
	if err := s.db.QueryRowContext(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	listQ := fmt.Sprintf(`
		SELECT id, fee_type, fee_name, country, currency, calculation_method,
			static_amount, percentage_rate, minimum_fee, maximum_fee,
			formula_expression, tier_config, is_active, description, version,
			created_at, updated_at
		FROM fee_config %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d
	`, where, argIdx, argIdx+1)
	args = append(args, filter.Limit(), filter.Offset())
	rows, err := s.db.QueryContext(ctx, listQ, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var configs []Config
	for rows.Next() {
		var c Config
		if err := rows.Scan(
			&c.ID, &c.FeeType, &c.FeeName, &c.Country, &c.Currency, &c.CalculationMethod,
			&c.StaticAmount, &c.PercentageRate, &c.MinimumFee, &c.MaximumFee,
			&c.FormulaExpression, &c.TierConfig, &c.IsActive, &c.Description, &c.Version,
			&c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		configs = append(configs, c)
	}
	return configs, total, rows.Err()
}

func (s *Service) update(ctx context.Context, id string, params UpdateParams) (*Config, error) {
	q := `
		UPDATE fee_config
		SET fee_name = COALESCE($2, fee_name),
			calculation_method = COALESCE($3, calculation_method),
			static_amount = COALESCE($4, static_amount),
			percentage_rate = COALESCE($5, percentage_rate),
			minimum_fee = COALESCE($6, minimum_fee),
			maximum_fee = COALESCE($7, maximum_fee),
			formula_expression = COALESCE($8, formula_expression),
			tier_config = COALESCE($9, tier_config),
			is_active = COALESCE($10, is_active),
			description = COALESCE($11, description),
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, fee_type, fee_name, country, currency, calculation_method,
			static_amount, percentage_rate, minimum_fee, maximum_fee,
			formula_expression, tier_config, is_active, description, version,
			created_at, updated_at
	`
	var c Config
	err := s.db.QueryRowContext(ctx, q,
		id, params.FeeName, params.CalculationMethod, params.StaticAmount,
		params.PercentageRate, params.MinimumFee, params.MaximumFee,
		params.FormulaExpression, params.TierConfig, params.IsActive, params.Description,
	).Scan(
		&c.ID, &c.FeeType, &c.FeeName, &c.Country, &c.Currency, &c.CalculationMethod,
		&c.StaticAmount, &c.PercentageRate, &c.MinimumFee, &c.MaximumFee,
		&c.FormulaExpression, &c.TierConfig, &c.IsActive, &c.Description, &c.Version,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrConfigNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (s *Service) deleteConfig(ctx context.Context, id string) (*Config, error) {
	config, err := s.getByID(ctx, id)
	if err != nil {
		return nil, err
	}
	result, err := s.db.ExecContext(ctx, "DELETE FROM fee_config WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return nil, ErrConfigNotFound
	}
	return config, nil
}

func (s *Service) getHistory(ctx context.Context, feeConfigID string) ([]ConfigHistory, error) {
	q := `
		SELECT id, fee_config_id, fee_type, fee_name, country, currency, calculation_method,
			static_amount, percentage_rate, minimum_fee, maximum_fee,
			formula_expression, tier_config, is_active, description, version,
			metadata, created_at
		FROM fee_config_history
		WHERE fee_config_id = $1
		ORDER BY version DESC
	`
	rows, err := s.db.QueryContext(ctx, q, feeConfigID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ConfigHistory
	for rows.Next() {
		var h ConfigHistory
		if err := rows.Scan(
			&h.ID, &h.FeeConfigID, &h.FeeType, &h.FeeName, &h.Country, &h.Currency, &h.CalculationMethod,
			&h.StaticAmount, &h.PercentageRate, &h.MinimumFee, &h.MaximumFee,
			&h.FormulaExpression, &h.TierConfig, &h.IsActive, &h.Description, &h.Version,
			&h.Metadata, &h.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
