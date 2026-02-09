package funding

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// --- Virtual Account Repository Methods ---

func (s *Service) createVirtualAccount(ctx context.Context, params CreateVirtualAccountParams) (*VirtualAccount, error) {
	query := `
		INSERT INTO virtual_account (
			funding_method_id, owner_type, wallet_id, account_number, account_name,
			bank_name, bank_code, expected_amount, permanent, provider, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, funding_method_id, owner_type, wallet_id, account_number, account_name,
			bank_name, bank_code, expected_amount, permanent, provider,
			expires_at, deleted_at, created_at, updated_at
	`

	var va VirtualAccount
	var bankCode, fundingMethodID sql.NullString
	var expiresAt, deletedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, query,
		params.FundingMethodID,
		params.OwnerType,
		params.WalletID,
		params.AccountNumber,
		params.AccountName,
		params.BankName,
		params.BankCode,
		params.ExpectedAmount,
		params.Permanent,
		params.Provider,
		params.ExpiresAt,
	).Scan(
		&va.ID,
		&fundingMethodID,
		&va.OwnerType,
		&va.WalletID,
		&va.AccountNumber,
		&va.AccountName,
		&va.BankName,
		&bankCode,
		&va.ExpectedAmount,
		&va.Permanent,
		&va.Provider,
		&expiresAt,
		&deletedAt,
		&va.CreatedAt,
		&va.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert virtual account: %w", err)
	}

	if bankCode.Valid {
		va.BankCode = &bankCode.String
	}
	if fundingMethodID.Valid {
		va.FundingMethodID = &fundingMethodID.String
	}
	if expiresAt.Valid {
		va.ExpiresAt = &expiresAt.Time
	}
	if deletedAt.Valid {
		va.DeletedAt = &deletedAt.Time
	}

	return &va, nil
}

func (s *Service) getVirtualAccountByReference(ctx context.Context, transactionRef string) (*VirtualAccount, error) {
	// VA link is in transaction.metadata.virtual_account_id
	tx, err := s.transaction.GetByReference(ctx, transactionRef)
	if err != nil {
		return nil, nil
	}
	vaID, err := extractVirtualAccountIDFromMetadata(tx.Metadata)
	if err != nil || vaID == 0 {
		return nil, nil
	}
	return s.getVirtualAccountByID(ctx, vaID)
}

func (s *Service) getVirtualAccountByID(ctx context.Context, id int64) (*VirtualAccount, error) {
	query := `
		SELECT id, funding_method_id, owner_type, wallet_id, account_number, account_name,
			bank_name, bank_code, expected_amount, permanent, provider,
			expires_at, deleted_at, created_at, updated_at
		FROM virtual_account
		WHERE id = $1 AND deleted_at IS NULL
	`

	var va VirtualAccount
	var bankCode, fundingMethodID sql.NullString
	var expiresAt, deletedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&va.ID,
		&fundingMethodID,
		&va.OwnerType,
		&va.WalletID,
		&va.AccountNumber,
		&va.AccountName,
		&va.BankName,
		&bankCode,
		&va.ExpectedAmount,
		&va.Permanent,
		&va.Provider,
		&expiresAt,
		&deletedAt,
		&va.CreatedAt,
		&va.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get virtual account: %w", err)
	}

	if bankCode.Valid {
		va.BankCode = &bankCode.String
	}
	if fundingMethodID.Valid {
		va.FundingMethodID = &fundingMethodID.String
	}
	if expiresAt.Valid {
		va.ExpiresAt = &expiresAt.Time
	}
	if deletedAt.Valid {
		va.DeletedAt = &deletedAt.Time
	}

	return &va, nil
}

func (s *Service) getPermanentVAByWalletIDAndProvider(ctx context.Context, ownerType string, walletID int64, provider string) (*VirtualAccount, error) {
	query := `
		SELECT id, funding_method_id, owner_type, wallet_id, account_number, account_name,
			bank_name, bank_code, expected_amount, permanent, provider,
			expires_at, deleted_at, created_at, updated_at
		FROM virtual_account
		WHERE owner_type = $1 AND wallet_id = $2 AND provider = $3 AND permanent = TRUE AND deleted_at IS NULL
		LIMIT 1
	`

	var va VirtualAccount
	var bankCode, fundingMethodID sql.NullString
	var expiresAt, deletedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, query, ownerType, walletID, provider).Scan(
		&va.ID,
		&fundingMethodID,
		&va.OwnerType,
		&va.WalletID,
		&va.AccountNumber,
		&va.AccountName,
		&va.BankName,
		&bankCode,
		&va.ExpectedAmount,
		&va.Permanent,
		&va.Provider,
		&expiresAt,
		&deletedAt,
		&va.CreatedAt,
		&va.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get permanent VA: %w", err)
	}

	if bankCode.Valid {
		va.BankCode = &bankCode.String
	}
	if fundingMethodID.Valid {
		va.FundingMethodID = &fundingMethodID.String
	}
	if expiresAt.Valid {
		va.ExpiresAt = &expiresAt.Time
	}
	if deletedAt.Valid {
		va.DeletedAt = &deletedAt.Time
	}

	return &va, nil
}

// extractVirtualAccountIDFromMetadata extracts virtual_account_id from transaction metadata.
func extractVirtualAccountIDFromMetadata(metadata json.RawMessage) (int64, error) {
	if len(metadata) == 0 {
		return 0, nil
	}
	var m map[string]any
	if err := json.Unmarshal(metadata, &m); err != nil {
		return 0, err
	}
	v, ok := m["virtual_account_id"]
	if !ok || v == nil {
		return 0, nil
	}
	switch n := v.(type) {
	case float64:
		return int64(n), nil
	case int:
		return int64(n), nil
	case int64:
		return n, nil
	default:
		return 0, nil
	}
}

func (s *Service) softDeleteVirtualAccount(ctx context.Context, id int64) error {
	query := `UPDATE virtual_account SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}

// --- Funding Method Repository Methods ---

func (s *Service) createMethod(ctx context.Context, params CreateMethodParams) (*Method, error) {
	var detailsJSON, metadataJSON []byte
	var err error

	detailsJSON, err = json.Marshal(params.Details)
	if err != nil {
		return nil, fmt.Errorf("marshal details: %w", err)
	}

	if params.Metadata != nil {
		metadataJSON, err = json.Marshal(params.Metadata)
		if err != nil {
			return nil, fmt.Errorf("marshal metadata: %w", err)
		}
	}

	query := `
		INSERT INTO funding_method (
			customer_id, business_id, channel, provider_id, authorization_code,
			details, is_active, is_default, expires_at, nickname, metadata
		) VALUES ($1, $2, $3, $4, $5, $6, true, false, $7, $8, $9)
		RETURNING id, customer_id, business_id, channel, provider_id, authorization_code,
			details, is_active, is_default, expires_at, nickname, metadata,
			created_at, updated_at, last_used_at
	`

	var method Method
	var customerID, businessID, nickname sql.NullString
	var expiresAt, lastUsedAt sql.NullTime
	var details, metadata []byte

	err = s.db.QueryRowContext(ctx, query,
		params.CustomerID,
		params.BusinessID,
		params.Channel,
		params.ProviderID,
		params.AuthorizationCode,
		detailsJSON,
		params.ExpiresAt,
		params.Nickname,
		metadataJSON,
	).Scan(
		&method.ID,
		&customerID,
		&businessID,
		&method.Channel,
		&method.ProviderID,
		&method.AuthorizationCode,
		&details,
		&method.IsActive,
		&method.IsDefault,
		&expiresAt,
		&nickname,
		&metadata,
		&method.CreatedAt,
		&method.UpdatedAt,
		&lastUsedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateMethod
		}
		return nil, err
	}

	if customerID.Valid {
		method.CustomerID = &customerID.String
	}
	if businessID.Valid {
		method.BusinessID = &businessID.String
	}
	method.Details = details
	if expiresAt.Valid {
		method.ExpiresAt = &expiresAt.Time
	}
	if nickname.Valid {
		method.Nickname = &nickname.String
	}
	method.Metadata = metadata
	if lastUsedAt.Valid {
		method.LastUsedAt = &lastUsedAt.Time
	}

	return &method, nil
}

func (s *Service) getMethod(ctx context.Context, id int64) (*Method, error) {
	query := `
		SELECT id, customer_id, business_id, channel, provider_id, authorization_code,
			details, is_active, is_default, expires_at, nickname, metadata,
			created_at, updated_at, last_used_at
		FROM funding_method
		WHERE id = $1
	`

	var method Method
	var customerID, businessID, nickname sql.NullString
	var expiresAt, lastUsedAt sql.NullTime
	var details, metadata []byte

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&method.ID,
		&customerID,
		&businessID,
		&method.Channel,
		&method.ProviderID,
		&method.AuthorizationCode,
		&details,
		&method.IsActive,
		&method.IsDefault,
		&expiresAt,
		&nickname,
		&metadata,
		&method.CreatedAt,
		&method.UpdatedAt,
		&lastUsedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrMethodNotFound
		}
		return nil, err
	}

	if customerID.Valid {
		method.CustomerID = &customerID.String
	}
	if businessID.Valid {
		method.BusinessID = &businessID.String
	}
	method.Details = details
	if expiresAt.Valid {
		method.ExpiresAt = &expiresAt.Time
	}
	if nickname.Valid {
		method.Nickname = &nickname.String
	}
	method.Metadata = metadata
	if lastUsedAt.Valid {
		method.LastUsedAt = &lastUsedAt.Time
	}

	return &method, nil
}

func (s *Service) getDefaultMethod(ctx context.Context, ownerID string, ownerType string) (*Method, error) {
	var query string
	if ownerType == "customer" {
		query = `
			SELECT id, customer_id, business_id, channel, provider_id, authorization_code,
				details, is_active, is_default, expires_at, nickname, metadata,
				created_at, updated_at, last_used_at
			FROM funding_method
			WHERE customer_id = $1 AND is_default = true AND is_active = true
		`
	} else {
		query = `
			SELECT id, customer_id, business_id, channel, provider_id, authorization_code,
				details, is_active, is_default, expires_at, nickname, metadata,
				created_at, updated_at, last_used_at
			FROM funding_method
			WHERE business_id = $1 AND is_default = true AND is_active = true
		`
	}

	var method Method
	var customerID, businessID, nickname sql.NullString
	var expiresAt, lastUsedAt sql.NullTime
	var details, metadata []byte

	err := s.db.QueryRowContext(ctx, query, ownerID).Scan(
		&method.ID,
		&customerID,
		&businessID,
		&method.Channel,
		&method.ProviderID,
		&method.AuthorizationCode,
		&details,
		&method.IsActive,
		&method.IsDefault,
		&expiresAt,
		&nickname,
		&metadata,
		&method.CreatedAt,
		&method.UpdatedAt,
		&lastUsedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrMethodNotFound
		}
		return nil, err
	}

	if customerID.Valid {
		method.CustomerID = &customerID.String
	}
	if businessID.Valid {
		method.BusinessID = &businessID.String
	}
	method.Details = details
	if expiresAt.Valid {
		method.ExpiresAt = &expiresAt.Time
	}
	if nickname.Valid {
		method.Nickname = &nickname.String
	}
	method.Metadata = metadata
	if lastUsedAt.Valid {
		method.LastUsedAt = &lastUsedAt.Time
	}

	return &method, nil
}

func (s *Service) listMethods(ctx context.Context, ownerID string, ownerType string) ([]Method, error) {
	var query string
	if ownerType == "customer" {
		query = `
			SELECT id, customer_id, business_id, channel, provider_id, authorization_code,
				details, is_active, is_default, expires_at, nickname, metadata,
				created_at, updated_at, last_used_at
			FROM funding_method
			WHERE customer_id = $1 AND is_active = true
			ORDER BY is_default DESC, last_used_at DESC NULLS LAST
		`
	} else {
		query = `
			SELECT id, customer_id, business_id, channel, provider_id, authorization_code,
				details, is_active, is_default, expires_at, nickname, metadata,
				created_at, updated_at, last_used_at
			FROM funding_method
			WHERE business_id = $1 AND is_active = true
			ORDER BY is_default DESC, last_used_at DESC NULLS LAST
		`
	}

	rows, err := s.db.QueryContext(ctx, query, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var methods []Method
	for rows.Next() {
		var method Method
		var customerID, businessID, nickname sql.NullString
		var expiresAt, lastUsedAt sql.NullTime
		var details, metadata []byte

		err := rows.Scan(
			&method.ID,
			&customerID,
			&businessID,
			&method.Channel,
			&method.ProviderID,
			&method.AuthorizationCode,
			&details,
			&method.IsActive,
			&method.IsDefault,
			&expiresAt,
			&nickname,
			&metadata,
			&method.CreatedAt,
			&method.UpdatedAt,
			&lastUsedAt,
		)
		if err != nil {
			return nil, err
		}

		if customerID.Valid {
			method.CustomerID = &customerID.String
		}
		if businessID.Valid {
			method.BusinessID = &businessID.String
		}
		method.Details = details
		if expiresAt.Valid {
			method.ExpiresAt = &expiresAt.Time
		}
		if nickname.Valid {
			method.Nickname = &nickname.String
		}
		method.Metadata = metadata
		if lastUsedAt.Valid {
			method.LastUsedAt = &lastUsedAt.Time
		}

		methods = append(methods, method)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return methods, nil
}

func (s *Service) setDefaultMethod(ctx context.Context, id int64, ownerID string, ownerType string) error {
	return s.db.WithTx(ctx, nil, func(tx *postgres.Tx) error {
		// Unset current default
		var unsetQuery string
		if ownerType == "customer" {
			unsetQuery = `UPDATE funding_method SET is_default = false, updated_at = NOW() WHERE customer_id = $1 AND is_default = true`
		} else {
			unsetQuery = `UPDATE funding_method SET is_default = false, updated_at = NOW() WHERE business_id = $1 AND is_default = true`
		}

		if _, err := tx.ExecContext(ctx, unsetQuery, ownerID); err != nil {
			return err
		}

		// Set new default
		result, err := tx.ExecContext(ctx,
			`UPDATE funding_method SET is_default = true, updated_at = NOW() WHERE id = $1`,
			id,
		)
		if err != nil {
			return err
		}

		rows, err := result.RowsAffected()
		if err != nil {
			return err
		}

		if rows == 0 {
			return ErrMethodNotFound
		}

		return nil
	})
}

func (s *Service) deactivateMethod(ctx context.Context, id int64) error {
	query := `UPDATE funding_method SET is_active = false, is_default = false, updated_at = NOW() WHERE id = $1`
	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrMethodNotFound
	}

	return nil
}

func (s *Service) updateMethodLastUsed(ctx context.Context, id int64) error {
	query := `UPDATE funding_method SET last_used_at = NOW(), updated_at = NOW() WHERE id = $1`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}
