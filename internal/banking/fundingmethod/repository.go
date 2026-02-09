package fundingmethod

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
)

// create inserts a new funding method into the database.
func (s *Service) create(ctx context.Context, params CreateFundingMethodParams) (*FundingMethod, error) {
	id := idgen.New()

	// Types requiring mandate (bank_account, direct_debit, card) start as inactive
	status := string(MethodStatusActive)
	if params.Type == MethodTypeBankAccount || params.Type == MethodTypeDirectDebit || params.Type == MethodTypeCard {
		status = string(MethodStatusInactive)
	}

	query := `
		INSERT INTO funding_method (
			id, owner_id, owner_type, type, provider, status,
			label, last4, expiry_month, expiry_year, card_brand, bank_name,
			bank_code, account_number, account_name, currency,
			country, usage_count, metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12,
			$13, $14, $15, $16,
			$17, 0, $18
		)
		RETURNING id, owner_id, owner_type, type, provider, status, is_default,
			label, last4, expiry_month, expiry_year, card_brand, bank_name,
			bank_code, account_number, account_name, currency,
			country, last_used_at, usage_count, metadata, created_at, updated_at, deleted_at
	`

	var fm FundingMethod
	var metadata []byte
	var deletedAt sql.NullTime
	err := s.db.QueryRowContext(ctx, query,
		id,
		params.OwnerID,
		params.OwnerType,
		params.Type,
		params.Provider,
		status,
		params.Label,
		params.Last4,
		params.ExpiryMonth,
		params.ExpiryYear,
		params.CardBrand,
		params.BankName,
		params.BankCode,
		params.AccountNumber,
		params.AccountName,
		params.Currency,
		params.Country,
		params.Metadata,
	).Scan(
		&fm.ID,
		&fm.OwnerID,
		&fm.OwnerType,
		&fm.Type,
		&fm.Provider,
		&fm.Status,
		&fm.IsDefault,
		&fm.Label,
		&fm.Last4,
		&fm.ExpiryMonth,
		&fm.ExpiryYear,
		&fm.CardBrand,
		&fm.BankName,
		&fm.BankCode,
		&fm.AccountNumber,
		&fm.AccountName,
		&fm.Currency,
		&fm.Country,
		&fm.LastUsedAt,
		&fm.UsageCount,
		&metadata,
		&fm.CreatedAt,
		&fm.UpdatedAt,
		&deletedAt,
	)
	if err != nil {
		return nil, err
	}
	fm.Metadata = metadata
	fm.DeletedAt = nullTimePtr(deletedAt)

	return &fm, nil
}

// get retrieves a funding method by ID (non-deleted rows only).
func (s *Service) get(ctx context.Context, id string) (*FundingMethod, error) {
	query := `
		SELECT id, owner_id, owner_type, type, provider, status, is_default,
			label, last4, expiry_month, expiry_year, card_brand, bank_name,
			bank_code, account_number, account_name, currency,
			country, last_used_at, usage_count, metadata, created_at, updated_at, deleted_at
		FROM funding_method
		WHERE id = $1 AND deleted_at IS NULL
	`

	var fm FundingMethod
	var metadata []byte
	var deletedAt sql.NullTime
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&fm.ID,
		&fm.OwnerID,
		&fm.OwnerType,
		&fm.Type,
		&fm.Provider,
		&fm.Status,
		&fm.IsDefault,
		&fm.Label,
		&fm.Last4,
		&fm.ExpiryMonth,
		&fm.ExpiryYear,
		&fm.CardBrand,
		&fm.BankName,
		&fm.BankCode,
		&fm.AccountNumber,
		&fm.AccountName,
		&fm.Currency,
		&fm.Country,
		&fm.LastUsedAt,
		&fm.UsageCount,
		&metadata,
		&fm.CreatedAt,
		&fm.UpdatedAt,
		&deletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrFundingMethodNotFound
		}
		return nil, err
	}
	fm.Metadata = metadata
	fm.DeletedAt = nullTimePtr(deletedAt)

	return &fm, nil
}

// getDefault retrieves the default funding method for an owner.
func (s *Service) getDefault(ctx context.Context, ownerID string, ownerType OwnerType) (*FundingMethod, error) {
	query := `
		SELECT id, owner_id, owner_type, type, provider, status, is_default,
			label, last4, expiry_month, expiry_year, card_brand, bank_name,
			bank_code, account_number, account_name, currency,
			country, last_used_at, usage_count, metadata, created_at, updated_at, deleted_at
		FROM funding_method
		WHERE owner_id = $1 AND owner_type = $2 AND is_default = true AND status = 'active'
			AND deleted_at IS NULL
		LIMIT 1
	`

	var fm FundingMethod
	var metadata []byte
	var deletedAt sql.NullTime
	err := s.db.QueryRowContext(ctx, query, ownerID, ownerType).Scan(
		&fm.ID,
		&fm.OwnerID,
		&fm.OwnerType,
		&fm.Type,
		&fm.Provider,
		&fm.Status,
		&fm.IsDefault,
		&fm.Label,
		&fm.Last4,
		&fm.ExpiryMonth,
		&fm.ExpiryYear,
		&fm.CardBrand,
		&fm.BankName,
		&fm.BankCode,
		&fm.AccountNumber,
		&fm.AccountName,
		&fm.Currency,
		&fm.Country,
		&fm.LastUsedAt,
		&fm.UsageCount,
		&metadata,
		&fm.CreatedAt,
		&fm.UpdatedAt,
		&deletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	fm.Metadata = metadata
	fm.DeletedAt = nullTimePtr(deletedAt)

	return &fm, nil
}

// list retrieves a paginated list of funding methods.
func (s *Service) list(ctx context.Context, filter Filter) ([]FundingMethod, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	conditions = append(conditions, "deleted_at IS NULL")

	if filter.OwnerID != nil {
		conditions = append(conditions, fmt.Sprintf("owner_id = $%d", argIdx))
		args = append(args, *filter.OwnerID)
		argIdx++
	}

	if filter.OwnerType != nil {
		conditions = append(conditions, fmt.Sprintf("owner_type = $%d", argIdx))
		args = append(args, *filter.OwnerType)
		argIdx++
	}

	if filter.Type != nil {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argIdx))
		args = append(args, *filter.Type)
		argIdx++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}

	if filter.IsDefault != nil {
		conditions = append(conditions, fmt.Sprintf("is_default = $%d", argIdx))
		args = append(args, *filter.IsDefault)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM funding_method " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, owner_id, owner_type, type, provider, status, is_default,
			label, last4, expiry_month, expiry_year, card_brand, bank_name,
			bank_code, account_number, account_name, currency,
			country, last_used_at, usage_count, metadata, created_at, updated_at, deleted_at
		FROM funding_method
		%s
		ORDER BY is_default DESC, created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var methods []FundingMethod
	for rows.Next() {
		var fm FundingMethod
		var metadata []byte
		var deletedAt sql.NullTime
		if err := rows.Scan(
			&fm.ID,
			&fm.OwnerID,
			&fm.OwnerType,
			&fm.Type,
			&fm.Provider,
			&fm.Status,
			&fm.IsDefault,
			&fm.Label,
			&fm.Last4,
			&fm.ExpiryMonth,
			&fm.ExpiryYear,
			&fm.CardBrand,
			&fm.BankName,
			&fm.BankCode,
			&fm.AccountNumber,
			&fm.AccountName,
			&fm.Currency,
			&fm.Country,
			&fm.LastUsedAt,
			&fm.UsageCount,
			&metadata,
			&fm.CreatedAt,
			&fm.UpdatedAt,
			&deletedAt,
		); err != nil {
			return nil, 0, err
		}
		fm.Metadata = metadata
		fm.DeletedAt = nullTimePtr(deletedAt)
		methods = append(methods, fm)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return methods, total, nil
}

// update updates a funding method.
func (s *Service) update(ctx context.Context, id string, params UpdateFundingMethodParams) (*FundingMethod, error) {
	var setClauses []string
	var args []any
	argIdx := 1

	if params.Label != nil {
		setClauses = append(setClauses, fmt.Sprintf("label = $%d", argIdx))
		args = append(args, *params.Label)
		argIdx++
	}

	if params.IsDefault != nil {
		setClauses = append(setClauses, fmt.Sprintf("is_default = $%d", argIdx))
		args = append(args, *params.IsDefault)
		argIdx++
	}

	if params.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *params.Status)
		argIdx++
	}

	if params.AccountNumber != nil {
		setClauses = append(setClauses, fmt.Sprintf("account_number = $%d", argIdx))
		args = append(args, *params.AccountNumber)
		argIdx++
	}

	if params.AccountName != nil {
		setClauses = append(setClauses, fmt.Sprintf("account_name = $%d", argIdx))
		args = append(args, *params.AccountName)
		argIdx++
	}

	if params.BankName != nil {
		setClauses = append(setClauses, fmt.Sprintf("bank_name = $%d", argIdx))
		args = append(args, *params.BankName)
		argIdx++
	}

	if params.BankCode != nil {
		setClauses = append(setClauses, fmt.Sprintf("bank_code = $%d", argIdx))
		args = append(args, *params.BankCode)
		argIdx++
	}

	if len(setClauses) == 0 {
		return s.get(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE funding_method
		SET %s
		WHERE id = $%d AND deleted_at IS NULL
		RETURNING id, owner_id, owner_type, type, provider, status, is_default,
			label, last4, expiry_month, expiry_year, card_brand, bank_name,
			bank_code, account_number, account_name, currency,
			country, last_used_at, usage_count, metadata, created_at, updated_at, deleted_at
	`, strings.Join(setClauses, ", "), argIdx)

	var fm FundingMethod
	var metadata []byte
	var deletedAt sql.NullTime
	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&fm.ID,
		&fm.OwnerID,
		&fm.OwnerType,
		&fm.Type,
		&fm.Provider,
		&fm.Status,
		&fm.IsDefault,
		&fm.Label,
		&fm.Last4,
		&fm.ExpiryMonth,
		&fm.ExpiryYear,
		&fm.CardBrand,
		&fm.BankName,
		&fm.BankCode,
		&fm.AccountNumber,
		&fm.AccountName,
		&fm.Currency,
		&fm.Country,
		&fm.LastUsedAt,
		&fm.UsageCount,
		&metadata,
		&fm.CreatedAt,
		&fm.UpdatedAt,
		&deletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrFundingMethodNotFound
		}
		return nil, err
	}
	fm.Metadata = metadata
	fm.DeletedAt = nullTimePtr(deletedAt)

	return &fm, nil
}

// unsetDefaultsForOwner unsets the default flag for all funding methods of an owner.
func (s *Service) unsetDefaultsForOwner(ctx context.Context, ownerID string, ownerType OwnerType) error {
	query := `
		UPDATE funding_method
		SET is_default = false, updated_at = NOW()
		WHERE owner_id = $1 AND owner_type = $2 AND is_default = true AND deleted_at IS NULL
	`

	_, err := s.db.ExecContext(ctx, query, ownerID, ownerType)
	return err
}

// delete soft deletes a funding method (sets deleted_at; preserves status for audit).
func (s *Service) delete(ctx context.Context, id string) error {
	query := `UPDATE funding_method SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrFundingMethodNotFound
	}

	return nil
}

// recordUsage increments usage count and updates last_used_at.
func (s *Service) recordUsage(ctx context.Context, id string) error {
	query := `
		UPDATE funding_method
		SET usage_count = usage_count + 1, last_used_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrFundingMethodNotFound
	}

	return nil
}

// markExpired marks expired cards.
func (s *Service) markExpired(ctx context.Context) (int, error) {
	query := `
		UPDATE funding_method
		SET status = 'expired', updated_at = NOW()
		WHERE type = 'card'
			AND status = 'active'
			AND deleted_at IS NULL
			AND expiry_year IS NOT NULL
			AND expiry_month IS NOT NULL
			AND (
				expiry_year < EXTRACT(YEAR FROM NOW())
				OR (expiry_year = EXTRACT(YEAR FROM NOW()) AND expiry_month < EXTRACT(MONTH FROM NOW()))
			)
	`

	result, err := s.db.ExecContext(ctx, query)
	if err != nil {
		return 0, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return int(rows), nil
}

func nullTimePtr(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time
	return &t
}
