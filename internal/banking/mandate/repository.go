package mandate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	idgen "github.com/promeys/promeys-go/internal/platform/id"
)

// create inserts a new mandate into the database.
func (s *Service) create(ctx context.Context, params CreateParams) (*Mandate, error) {
	id := idgen.New()

	var customerID, businessID *string
	if params.OwnerType == OwnerTypeCustomer {
		customerID = &params.OwnerID
	} else {
		businessID = &params.OwnerID
	}

	query := `
		INSERT INTO mandate (
			id, funding_method_id, customer_id, business_id, bank_account_number, bank_code,
			authorization_code, country, status, expires_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
		)
		RETURNING id, funding_method_id, customer_id, business_id, bank_account_number, bank_code,
			authorization_code, country, status, expires_at, created_at, updated_at
	`

	var m Mandate
	err := s.db.QueryRowContext(ctx, query,
		id, params.FundingMethodID, customerID, businessID,
		params.BankAccountNumber, params.BankCode,
		params.AuthorizationCode, params.Country, StatusActive, params.ExpiresAt,
	).Scan(
		&m.ID,
		&m.FundingMethodID,
		&m.CustomerID,
		&m.BusinessID,
		&m.BankAccountNumber,
		&m.BankCode,
		&m.AuthorizationCode,
		&m.Country,
		&m.Status,
		&m.ExpiresAt,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrAlreadyExists
		}
		return nil, err
	}

	return &m, nil
}

// get retrieves a mandate by ID.
func (s *Service) get(ctx context.Context, id string) (*Mandate, error) {
	query := `
		SELECT id, funding_method_id, customer_id, business_id, bank_account_number, bank_code,
			authorization_code, country, status, expires_at, created_at, updated_at
		FROM mandate
		WHERE id = $1
	`

	var m Mandate
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&m.ID,
		&m.FundingMethodID,
		&m.CustomerID,
		&m.BusinessID,
		&m.BankAccountNumber,
		&m.BankCode,
		&m.AuthorizationCode,
		&m.Country,
		&m.Status,
		&m.ExpiresAt,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &m, nil
}

// getByOwner retrieves the active mandate for an owner (legacy; may return any active mandate).
func (s *Service) getByOwner(ctx context.Context, ownerID string, ownerType OwnerType) (*Mandate, error) {
	var query string
	if ownerType == OwnerTypeCustomer {
		query = `
			SELECT id, funding_method_id, customer_id, business_id, bank_account_number, bank_code,
				authorization_code, country, status, expires_at, created_at, updated_at
			FROM mandate
			WHERE customer_id = $1 AND status = 'active'
			ORDER BY created_at DESC
			LIMIT 1
		`
	} else {
		query = `
			SELECT id, funding_method_id, customer_id, business_id, bank_account_number, bank_code,
				authorization_code, country, status, expires_at, created_at, updated_at
			FROM mandate
			WHERE business_id = $1 AND status = 'active'
			ORDER BY created_at DESC
			LIMIT 1
		`
	}

	var m Mandate
	err := s.db.QueryRowContext(ctx, query, ownerID).Scan(
		&m.ID,
		&m.FundingMethodID,
		&m.CustomerID,
		&m.BusinessID,
		&m.BankAccountNumber,
		&m.BankCode,
		&m.AuthorizationCode,
		&m.Country,
		&m.Status,
		&m.ExpiresAt,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &m, nil
}

// list retrieves a paginated list of mandates.
func (s *Service) list(ctx context.Context, filter Filter) ([]Mandate, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.CustomerID != nil {
		conditions = append(conditions, fmt.Sprintf("customer_id = $%d", argIdx))
		args = append(args, *filter.CustomerID)
		argIdx++
	}

	if filter.BusinessID != nil {
		conditions = append(conditions, fmt.Sprintf("business_id = $%d", argIdx))
		args = append(args, *filter.BusinessID)
		argIdx++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}

	if filter.Country != nil {
		conditions = append(conditions, fmt.Sprintf("country = $%d", argIdx))
		args = append(args, *filter.Country)
		argIdx++
	}

	if filter.FundingMethodID != nil {
		conditions = append(conditions, fmt.Sprintf("funding_method_id = $%d", argIdx))
		args = append(args, *filter.FundingMethodID)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM mandate " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, funding_method_id, customer_id, business_id, bank_account_number, bank_code,
			authorization_code, country, status, expires_at, created_at, updated_at
		FROM mandate
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var mandates []Mandate
	for rows.Next() {
		var m Mandate
		if err := rows.Scan(
			&m.ID,
			&m.FundingMethodID,
			&m.CustomerID,
			&m.BusinessID,
			&m.BankAccountNumber,
			&m.BankCode,
			&m.AuthorizationCode,
			&m.Country,
			&m.Status,
			&m.ExpiresAt,
			&m.CreatedAt,
			&m.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		mandates = append(mandates, m)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return mandates, total, nil
}

// updateStatus updates the status of a mandate.
func (s *Service) updateStatus(ctx context.Context, id string, status Status) error {
	query := `
		UPDATE mandate
		SET status = $2, updated_at = NOW()
		WHERE id = $1 AND status NOT IN ('cancelled', 'expired')
	`

	result, err := s.db.ExecContext(ctx, query, id, status)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrTerminalStatus
	}

	return nil
}

// markExpired marks all expired mandates.
func (s *Service) markExpired(ctx context.Context) (int, error) {
	query := `
		UPDATE mandate
		SET status = $1, updated_at = NOW()
		WHERE status = $2 AND expires_at IS NOT NULL AND expires_at < $3
	`

	result, err := s.db.ExecContext(ctx, query, StatusExpired, StatusActive, time.Now())
	if err != nil {
		return 0, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return int(rows), nil
}

// getActiveByFundingMethodID retrieves the active mandate for a funding method.
// Returns the most recent active mandate if multiple exist.
func (s *Service) getActiveByFundingMethodID(ctx context.Context, fundingMethodID string) (*Mandate, error) {
	query := `
		SELECT id, funding_method_id, customer_id, business_id, bank_account_number, bank_code,
			authorization_code, country, status, expires_at, created_at, updated_at
		FROM mandate
		WHERE funding_method_id = $1 AND status = 'active'
			AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY created_at DESC
		LIMIT 1
	`

	var m Mandate
	err := s.db.QueryRowContext(ctx, query, fundingMethodID).Scan(
		&m.ID,
		&m.FundingMethodID,
		&m.CustomerID,
		&m.BusinessID,
		&m.BankAccountNumber,
		&m.BankCode,
		&m.AuthorizationCode,
		&m.Country,
		&m.Status,
		&m.ExpiresAt,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &m, nil
}

// getAuthorizationCode retrieves the authorization code for a mandate.
func (s *Service) getAuthorizationCode(ctx context.Context, id string) (string, error) {
	query := `SELECT authorization_code FROM mandate WHERE id = $1 AND status = 'active'`

	var code string
	err := s.db.QueryRowContext(ctx, query, id).Scan(&code)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}

	return code, nil
}
