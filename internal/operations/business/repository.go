package business

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// queryRowContext runs the query on tx if non-nil, otherwise on db.
func queryRowContext(ctx context.Context, db *postgres.DB, tx *postgres.Tx, query string, args ...interface{}) *sql.Row {
	if tx != nil {
		return tx.QueryRowContext(ctx, query, args...)
	}
	return db.QueryRowContext(ctx, query, args...)
}

// create inserts a new business into the database.
func (s *Service) create(ctx context.Context, id string, params CreateParams) (*Business, error) {
	return s.createWithTx(ctx, nil, id, params)
}

// createWithTx inserts a new business using the given transaction, or s.db if tx is nil.
func (s *Service) createWithTx(ctx context.Context, tx *postgres.Tx, id string, params CreateParams) (*Business, error) {
	query := `
		INSERT INTO business (
			id, external_id, holding_id, email, name, address,
			country, location, registration_number, phone_number,
			password, status, kyb_level, category, zone, metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10,
			$11, 'active', 1, $12, $13, COALESCE($14, '{}'::jsonb)
		)
		RETURNING id, external_id, holding_id, email, name, address,
			country, location, registration_number, rc_number, phone_number,
			status, kyb_level, category, zone, metadata, created_at, updated_at
	`

	var b Business
	err := queryRowContext(ctx, s.db, tx, query,
		id,
		params.ExternalID,
		params.HoldingID,
		params.Email,
		params.Name,
		params.Address,
		params.Country,
		params.Location,
		params.RegistrationNumber,
		params.PhoneNumber,
		params.Password, // Will be hashed by database trigger
		params.Category,
		params.Zone,
		params.Metadata,
	).Scan(
		&b.ID,
		&b.ExternalID,
		&b.HoldingID,
		&b.Email,
		&b.Name,
		&b.Address,
		&b.Country,
		&b.Location,
		&b.RegistrationNumber,
		&b.RCNumber,
		&b.PhoneNumber,
		&b.Status,
		&b.KYBLevel,
		&b.Category,
		&b.Zone,
		&b.Metadata,
		&b.CreatedAt,
		&b.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.ConstraintName {
			case "business_phone_number_key":
				return nil, ErrPhoneExists
			case "business_name_key":
				return nil, ErrNameExists
			case "idx_business_email_unique":
				return nil, ErrEmailExists
			case "business_external_id_key":
				return nil, ErrExternalIDExists
			case "uq_business_country_registration":
				return nil, ErrRegistrationNumberExists
			case "fk_business_holding":
				return nil, ErrHoldingNotFound
			}
		}
		return nil, err
	}

	return &b, nil
}

// getByID retrieves a business by ID.
func (s *Service) getByID(ctx context.Context, id string) (*Business, error) {
	query := `
		SELECT id, external_id, holding_id, email, name, address,
			country, location, registration_number, rc_number, phone_number,
			status, kyb_level, category, zone, metadata, created_at, updated_at
		FROM business
		WHERE id = $1 AND status != 'deleted'
	`

	var b Business
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&b.ID,
		&b.ExternalID,
		&b.HoldingID,
		&b.Email,
		&b.Name,
		&b.Address,
		&b.Country,
		&b.Location,
		&b.RegistrationNumber,
		&b.RCNumber,
		&b.PhoneNumber,
		&b.Status,
		&b.KYBLevel,
		&b.Category,
		&b.Zone,
		&b.Metadata,
		&b.CreatedAt,
		&b.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &b, nil
}

// getByEmail retrieves a business by email.
func (s *Service) getByEmail(ctx context.Context, email string) (*Business, error) {
	query := `
		SELECT id, external_id, holding_id, email, name, address,
			country, location, registration_number, rc_number, phone_number,
			status, kyb_level, category, zone, metadata, created_at, updated_at
		FROM business
		WHERE email = $1 AND status != 'deleted'
	`

	var b Business
	err := s.db.QueryRowContext(ctx, query, email).Scan(
		&b.ID,
		&b.ExternalID,
		&b.HoldingID,
		&b.Email,
		&b.Name,
		&b.Address,
		&b.Country,
		&b.Location,
		&b.RegistrationNumber,
		&b.RCNumber,
		&b.PhoneNumber,
		&b.Status,
		&b.KYBLevel,
		&b.Category,
		&b.Zone,
		&b.Metadata,
		&b.CreatedAt,
		&b.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &b, nil
}

// getByPhone retrieves a business by phone number.
func (s *Service) getByPhone(ctx context.Context, phoneNumber string) (*Business, error) {
	query := `
		SELECT id, external_id, holding_id, email, name, address,
			country, location, registration_number, rc_number, phone_number,
			status, kyb_level, category, zone, metadata, created_at, updated_at
		FROM business
		WHERE phone_number = $1 AND status != 'deleted'
	`

	var b Business
	err := s.db.QueryRowContext(ctx, query, phoneNumber).Scan(
		&b.ID,
		&b.ExternalID,
		&b.HoldingID,
		&b.Email,
		&b.Name,
		&b.Address,
		&b.Country,
		&b.Location,
		&b.RegistrationNumber,
		&b.RCNumber,
		&b.PhoneNumber,
		&b.Status,
		&b.KYBLevel,
		&b.Category,
		&b.Zone,
		&b.Metadata,
		&b.CreatedAt,
		&b.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &b, nil
}

// update updates a business's profile.
func (s *Service) update(ctx context.Context, id string, params UpdateParams) (*Business, error) {
	query := `
		UPDATE business
		SET name = COALESCE($2, name),
			address = COALESCE($3, address),
			location = COALESCE($4, location),
			category = COALESCE($5, category),
			zone = COALESCE($6, zone),
			metadata = COALESCE($7, metadata),
			updated_at = NOW()
		WHERE id = $1 AND status != 'deleted'
		RETURNING id, external_id, holding_id, email, name, address,
			country, location, registration_number, rc_number, phone_number,
			status, kyb_level, category, zone, metadata, created_at, updated_at
	`

	var b Business
	err := s.db.QueryRowContext(ctx, query,
		id,
		params.Name,
		params.Address,
		params.Location,
		params.Category,
		params.Zone,
		params.Metadata,
	).Scan(
		&b.ID,
		&b.ExternalID,
		&b.HoldingID,
		&b.Email,
		&b.Name,
		&b.Address,
		&b.Country,
		&b.Location,
		&b.RegistrationNumber,
		&b.RCNumber,
		&b.PhoneNumber,
		&b.Status,
		&b.KYBLevel,
		&b.Category,
		&b.Zone,
		&b.Metadata,
		&b.CreatedAt,
		&b.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.ConstraintName == "business_name_key" {
				return nil, ErrNameExists
			}
		}
		return nil, err
	}

	return &b, nil
}

// updateKYB updates a business's KYB data.
func (s *Service) updateKYB(ctx context.Context, id string, rcNumberHash, registrationNumber *string, kybLevel KYBLevel) (*Business, error) {
	query := `
		UPDATE business
		SET rc_number = COALESCE($2, rc_number),
			registration_number = COALESCE($3, registration_number),
			kyb_level = CASE WHEN $4 > 0 THEN $4 ELSE kyb_level END,
			updated_at = NOW()
		WHERE id = $1 AND status != 'deleted'
		RETURNING id, external_id, holding_id, email, name, address,
			country, location, registration_number, rc_number, phone_number,
			status, kyb_level, category, zone, metadata, created_at, updated_at
	`

	var b Business
	err := s.db.QueryRowContext(ctx, query,
		id,
		rcNumberHash,
		registrationNumber,
		kybLevel,
	).Scan(
		&b.ID,
		&b.ExternalID,
		&b.HoldingID,
		&b.Email,
		&b.Name,
		&b.Address,
		&b.Country,
		&b.Location,
		&b.RegistrationNumber,
		&b.RCNumber,
		&b.PhoneNumber,
		&b.Status,
		&b.KYBLevel,
		&b.Category,
		&b.Zone,
		&b.Metadata,
		&b.CreatedAt,
		&b.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.ConstraintName == "idx_business_rc_number" {
				return nil, ErrRCNumberExists
			}
		}
		return nil, err
	}

	return &b, nil
}

// updateStatus updates a business's status.
func (s *Service) updateStatus(ctx context.Context, id string, status Status) (*Business, error) {
	query := `
		UPDATE business
		SET status = $2,
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, external_id, holding_id, email, name, address,
			country, location, registration_number, rc_number, phone_number,
			status, kyb_level, category, zone, metadata, created_at, updated_at
	`

	var b Business
	err := s.db.QueryRowContext(ctx, query, id, status).Scan(
		&b.ID,
		&b.ExternalID,
		&b.HoldingID,
		&b.Email,
		&b.Name,
		&b.Address,
		&b.Country,
		&b.Location,
		&b.RegistrationNumber,
		&b.RCNumber,
		&b.PhoneNumber,
		&b.Status,
		&b.KYBLevel,
		&b.Category,
		&b.Zone,
		&b.Metadata,
		&b.CreatedAt,
		&b.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &b, nil
}

// list retrieves a paginated list of businesses.
func (s *Service) list(ctx context.Context, filter Filter) ([]Business, int64, error) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	conditions = append(conditions, "status != 'deleted'")

	if filter.HoldingID != nil {
		conditions = append(conditions, fmt.Sprintf("holding_id = $%d", argIndex))
		args = append(args, *filter.HoldingID)
		argIndex++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}

	if filter.KYBLevel != nil {
		conditions = append(conditions, fmt.Sprintf("kyb_level = $%d", argIndex))
		args = append(args, *filter.KYBLevel)
		argIndex++
	}

	if filter.Country != nil {
		conditions = append(conditions, fmt.Sprintf("country = $%d", argIndex))
		args = append(args, *filter.Country)
		argIndex++
	}

	if filter.Category != nil {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argIndex))
		args = append(args, *filter.Category)
		argIndex++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		conditions = append(conditions, fmt.Sprintf("(LOWER(name) LIKE $%d OR LOWER(email) LIKE $%d OR phone_number LIKE $%d)", argIndex, argIndex, argIndex))
		args = append(args, searchPattern)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := "SELECT COUNT(*) FROM business " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, external_id, holding_id, email, name, address,
			country, location, registration_number, rc_number, phone_number,
			status, kyb_level, category, zone, metadata, created_at, updated_at
		FROM business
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

	businesses := []Business{}
	for rows.Next() {
		var b Business
		if err := rows.Scan(
			&b.ID,
			&b.ExternalID,
			&b.HoldingID,
			&b.Email,
			&b.Name,
			&b.Address,
			&b.Country,
			&b.Location,
			&b.RegistrationNumber,
			&b.RCNumber,
			&b.PhoneNumber,
			&b.Status,
			&b.KYBLevel,
			&b.Category,
			&b.Zone,
			&b.Metadata,
			&b.CreatedAt,
			&b.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		businesses = append(businesses, b)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return businesses, total, nil
}

// comparePassword uses the database function to verify password.
func (s *Service) comparePassword(ctx context.Context, businessID, password string) (bool, error) {
	query := `
		SELECT compare_password($1, password)
		FROM business
		WHERE id = $2
	`

	var valid bool
	err := s.db.QueryRowContext(ctx, query, password, businessID).Scan(&valid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return valid, nil
}

const businessTransactionPartyClause = `(
	(sender_id = $1 AND LOWER(TRIM(sender_type)) = 'business')
	OR (recipient_id = $1 AND LOWER(TRIM(COALESCE(recipient_type, ''))) = 'business')
)`

func (s *Service) getBusinessWallets(ctx context.Context, businessID string) ([]BusinessWalletInfo, error) {
	query := `
		SELECT w.id, w.currency, w.status,
			COALESCE((get_business_wallet_balances(w.business_id, w.currency)->>'available_balance')::DECIMAL(20,2), 0)
		FROM business_wallet w
		WHERE w.business_id = $1 AND w.status != 'closed'
	`

	rows, err := s.db.QueryContext(ctx, query, businessID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []BusinessWalletInfo{}
	for rows.Next() {
		var w BusinessWalletInfo
		if err := rows.Scan(&w.ID, &w.Currency, &w.Status, &w.Balance); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (s *Service) getBusinessKYBStatus(ctx context.Context, businessID string) (*BusinessKYBStatus, error) {
	query := `
		SELECT b.id, b.kyb_level, b.status::text, b.updated_at,
			COALESCE(get_kyc_tier_requirements(b.kyb_level::int), get_kyc_tier_requirements(1)) AS tier_limits
		FROM business b
		WHERE b.id = $1 AND b.status != 'deleted'
	`

	var st BusinessKYBStatus
	var tierLimits []byte
	err := s.db.QueryRowContext(ctx, query, businessID).Scan(
		&st.BusinessID, &st.KYBLevel, &st.Status, &st.UpdatedAt, &tierLimits,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if len(tierLimits) > 0 {
		st.TierLimits = tierLimits
	}
	return &st, nil
}

func (s *Service) getBusiness360Stats(ctx context.Context, businessID string) (*BusinessTransactionStats, error) {
	countCompleted := fmt.Sprintf(`
		SELECT COUNT(*) FROM transaction
		WHERE %s AND status IN ('completed', 'confirmed')
	`, businessTransactionPartyClause)
	var completedTotal int64
	if err := s.db.QueryRowContext(ctx, countCompleted, businessID).Scan(&completedTotal); err != nil {
		return nil, err
	}

	statsSQL := fmt.Sprintf(`
		SELECT
			currency,
			COUNT(*) FILTER (WHERE status IN ('completed', 'confirmed')) AS completed_count,
			COALESCE(SUM(
				CASE
					WHEN status NOT IN ('completed', 'confirmed') THEN 0
					WHEN sender_id = $1 AND LOWER(TRIM(sender_type)) = 'business' THEN total_amount
					WHEN recipient_id = $1 AND LOWER(TRIM(COALESCE(recipient_type, ''))) = 'business' THEN amount
					ELSE 0
				END
			), 0) AS completed_volume,
			COALESCE(SUM(total_amount) FILTER (
				WHERE status IN ('completed', 'confirmed')
				AND sender_id = $1 AND LOWER(TRIM(sender_type)) = 'business'
			), 0) AS outbound_volume,
			COALESCE(SUM(amount) FILTER (
				WHERE status IN ('completed', 'confirmed')
				AND recipient_id = $1 AND LOWER(TRIM(COALESCE(recipient_type, ''))) = 'business'
			), 0) AS inbound_volume
		FROM transaction
		WHERE %s
		GROUP BY currency
		ORDER BY currency
	`, businessTransactionPartyClause)

	rows, err := s.db.QueryContext(ctx, statsSQL, businessID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := &BusinessTransactionStats{
		CompletedTransactionCount: completedTotal,
		ByCurrency:                []BusinessTransactionCurrencyStats{},
	}
	for rows.Next() {
		var row BusinessTransactionCurrencyStats
		if err := rows.Scan(&row.Currency, &row.CompletedCount, &row.CompletedVolume, &row.OutboundVolume, &row.InboundVolume); err != nil {
			return nil, err
		}
		out.ByCurrency = append(out.ByCurrency, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	lastSQL := fmt.Sprintf(`
		SELECT MAX(completed_at) FROM transaction
		WHERE %s AND status IN ('completed', 'confirmed') AND completed_at IS NOT NULL
	`, businessTransactionPartyClause)
	var last sql.NullTime
	if err := s.db.QueryRowContext(ctx, lastSQL, businessID).Scan(&last); err != nil {
		return nil, err
	}
	if last.Valid {
		t := last.Time
		out.LastCompletedAt = &t
	}

	return out, nil
}

func (s *Service) getBusinessTransactions(ctx context.Context, businessID string, filter TransactionFilter) ([]BusinessTransaction, int64, error) {
	var conditions []string
	args := []interface{}{businessID}
	argIndex := 2

	conditions = append(conditions, businessTransactionPartyClause)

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
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIndex))
		args = append(args, *filter.FromDate)
		argIndex++
	}
	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIndex))
		args = append(args, *filter.ToDate)
		argIndex++
	}
	if filter.ExcludeSatellites {
		conditions = append(conditions, "anchor_reference IS NULL")
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	countQuery := "SELECT COUNT(*) FROM transaction " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT id, transaction_type, amount, currency, status, narration, reference, anchor_reference, created_at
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

	transactions := []BusinessTransaction{}
	for rows.Next() {
		var t BusinessTransaction
		var id int64
		var narration, anchorRef sql.NullString
		if err := rows.Scan(&id, &t.TransactionType, &t.Amount, &t.Currency, &t.Status, &narration, &t.Reference, &anchorRef, &t.CreatedAt); err != nil {
			return nil, 0, err
		}
		t.ID = strconv.FormatInt(id, 10)
		if narration.Valid {
			s := narration.String
			t.Description = &s
		}
		if anchorRef.Valid {
			s := anchorRef.String
			t.AnchorReference = &s
		}
		transactions = append(transactions, t)
	}

	return transactions, total, rows.Err()
}
