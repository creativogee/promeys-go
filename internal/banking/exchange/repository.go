package exchange

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"
)

// create inserts a new exchange rate into the database.
func (s *Service) create(ctx context.Context, params CreateParams) (*Rate, error) {
	query := `
		INSERT INTO exchange_rate (
			country, base_currency, target_currency, rate, rate_date, effective_at, source
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, country, base_currency, target_currency, rate, rate_date, effective_at, source, created_at, updated_at
	`

	var rate Rate
	var effectiveAt sql.NullTime
	var source sql.NullString

	err := s.db.QueryRowContext(ctx, query,
		params.Country,
		params.BaseCurrency,
		params.TargetCurrency,
		params.Rate,
		params.RateDate,
		params.EffectiveAt,
		params.Source,
	).Scan(
		&rate.ID,
		&rate.Country,
		&rate.BaseCurrency,
		&rate.TargetCurrency,
		&rate.Rate,
		&rate.RateDate,
		&effectiveAt,
		&source,
		&rate.CreatedAt,
		&rate.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateRate
		}
		return nil, err
	}

	if effectiveAt.Valid {
		rate.EffectiveAt = &effectiveAt.Time
	}
	if source.Valid {
		rate.Source = &source.String
	}

	return &rate, nil
}

// getByID retrieves an exchange rate by ID.
func (s *Service) getByID(ctx context.Context, id int64) (*Rate, error) {
	query := `
		SELECT id, country, base_currency, target_currency, rate, rate_date, effective_at, source, created_at, updated_at
		FROM exchange_rate
		WHERE id = $1
	`

	var rate Rate
	var effectiveAt sql.NullTime
	var source sql.NullString

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&rate.ID,
		&rate.Country,
		&rate.BaseCurrency,
		&rate.TargetCurrency,
		&rate.Rate,
		&rate.RateDate,
		&effectiveAt,
		&source,
		&rate.CreatedAt,
		&rate.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if effectiveAt.Valid {
		rate.EffectiveAt = &effectiveAt.Time
	}
	if source.Valid {
		rate.Source = &source.String
	}

	return &rate, nil
}

// getRate retrieves an exchange rate using the database function.
func (s *Service) getRate(ctx context.Context, country, baseCurrency, targetCurrency string, date time.Time) (*Rate, error) {
	// Use the database function
	query := `SELECT get_exchange_rate($1, $2, $3, $4)`

	var rateValue decimal.NullDecimal
	err := s.db.QueryRowContext(ctx, query, country, baseCurrency, targetCurrency, date).Scan(&rateValue)
	if err != nil {
		return nil, err
	}

	if !rateValue.Valid {
		return nil, ErrNotFound
	}

	// Get full record for the rate
	selectQuery := `
		SELECT id, country, base_currency, target_currency, rate, rate_date, effective_at, source, created_at, updated_at
		FROM exchange_rate
		WHERE country = $1 AND base_currency = $2 AND target_currency = $3 AND rate_date <= $4
		ORDER BY rate_date DESC
		LIMIT 1
	`

	var rate Rate
	var effectiveAt sql.NullTime
	var source sql.NullString

	err = s.db.QueryRowContext(ctx, selectQuery, country, baseCurrency, targetCurrency, date).Scan(
		&rate.ID,
		&rate.Country,
		&rate.BaseCurrency,
		&rate.TargetCurrency,
		&rate.Rate,
		&rate.RateDate,
		&effectiveAt,
		&source,
		&rate.CreatedAt,
		&rate.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if effectiveAt.Valid {
		rate.EffectiveAt = &effectiveAt.Time
	}
	if source.Valid {
		rate.Source = &source.String
	}

	return &rate, nil
}

// getLatestRate retrieves the latest exchange rate using the database function.
func (s *Service) getLatestRate(ctx context.Context, country, baseCurrency, targetCurrency string) (*Rate, error) {
	// Use the database function
	query := `SELECT get_latest_exchange_rate($1, $2, $3)`

	var rateValue decimal.NullDecimal
	err := s.db.QueryRowContext(ctx, query, country, baseCurrency, targetCurrency).Scan(&rateValue)
	if err != nil {
		return nil, err
	}

	if !rateValue.Valid {
		return nil, ErrNotFound
	}

	// Get full record for the latest rate
	selectQuery := `
		SELECT id, country, base_currency, target_currency, rate, rate_date, effective_at, source, created_at, updated_at
		FROM exchange_rate
		WHERE country = $1 AND base_currency = $2 AND target_currency = $3
		ORDER BY rate_date DESC
		LIMIT 1
	`

	var rate Rate
	var effectiveAt sql.NullTime
	var source sql.NullString

	err = s.db.QueryRowContext(ctx, selectQuery, country, baseCurrency, targetCurrency).Scan(
		&rate.ID,
		&rate.Country,
		&rate.BaseCurrency,
		&rate.TargetCurrency,
		&rate.Rate,
		&rate.RateDate,
		&effectiveAt,
		&source,
		&rate.CreatedAt,
		&rate.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if effectiveAt.Valid {
		rate.EffectiveAt = &effectiveAt.Time
	}
	if source.Valid {
		rate.Source = &source.String
	}

	return &rate, nil
}

// list retrieves exchange rates with optional filtering.
func (s *Service) list(ctx context.Context, filter Filter) ([]Rate, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	if filter.Country != nil {
		conditions = append(conditions, fmt.Sprintf("country = $%d", argIndex))
		args = append(args, *filter.Country)
		argIndex++
	}
	if filter.BaseCurrency != nil {
		conditions = append(conditions, fmt.Sprintf("base_currency = $%d", argIndex))
		args = append(args, *filter.BaseCurrency)
		argIndex++
	}
	if filter.TargetCurrency != nil {
		conditions = append(conditions, fmt.Sprintf("target_currency = $%d", argIndex))
		args = append(args, *filter.TargetCurrency)
		argIndex++
	}
	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("rate_date >= $%d", argIndex))
		args = append(args, *filter.FromDate)
		argIndex++
	}
	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("rate_date <= $%d", argIndex))
		args = append(args, *filter.ToDate)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count query
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM exchange_rate %s`, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Data query
	query := fmt.Sprintf(`
		SELECT id, country, base_currency, target_currency, rate, rate_date, effective_at, source, created_at, updated_at
		FROM exchange_rate
		%s
		ORDER BY rate_date DESC, created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var rates []Rate
	for rows.Next() {
		var rate Rate
		var effectiveAt sql.NullTime
		var source sql.NullString

		err := rows.Scan(
			&rate.ID,
			&rate.Country,
			&rate.BaseCurrency,
			&rate.TargetCurrency,
			&rate.Rate,
			&rate.RateDate,
			&effectiveAt,
			&source,
			&rate.CreatedAt,
			&rate.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if effectiveAt.Valid {
			rate.EffectiveAt = &effectiveAt.Time
		}
		if source.Valid {
			rate.Source = &source.String
		}

		rates = append(rates, rate)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return rates, total, nil
}

// update updates an exchange rate.
func (s *Service) update(ctx context.Context, id int64, params UpdateParams) (*Rate, error) {
	var setClauses []string
	var args []any
	argIndex := 1

	if params.Rate != nil {
		setClauses = append(setClauses, fmt.Sprintf("rate = $%d", argIndex))
		args = append(args, *params.Rate)
		argIndex++
	}
	if params.RateDate != nil {
		setClauses = append(setClauses, fmt.Sprintf("rate_date = $%d", argIndex))
		args = append(args, *params.RateDate)
		argIndex++
	}
	if params.EffectiveAt != nil {
		setClauses = append(setClauses, fmt.Sprintf("effective_at = $%d", argIndex))
		args = append(args, *params.EffectiveAt)
		argIndex++
	}
	if params.Source != nil {
		setClauses = append(setClauses, fmt.Sprintf("source = $%d", argIndex))
		args = append(args, *params.Source)
		argIndex++
	}

	if len(setClauses) == 0 {
		return s.getByID(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE exchange_rate
		SET %s
		WHERE id = $%d
		RETURNING id, country, base_currency, target_currency, rate, rate_date, effective_at, source, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIndex)

	var rate Rate
	var effectiveAt sql.NullTime
	var source sql.NullString

	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&rate.ID,
		&rate.Country,
		&rate.BaseCurrency,
		&rate.TargetCurrency,
		&rate.Rate,
		&rate.RateDate,
		&effectiveAt,
		&source,
		&rate.CreatedAt,
		&rate.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if effectiveAt.Valid {
		rate.EffectiveAt = &effectiveAt.Time
	}
	if source.Valid {
		rate.Source = &source.String
	}

	return &rate, nil
}

// delete removes an exchange rate.
func (s *Service) delete(ctx context.Context, id int64) error {
	query := `DELETE FROM exchange_rate WHERE id = $1`
	result, err := s.db.ExecContext(ctx, query, id)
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
