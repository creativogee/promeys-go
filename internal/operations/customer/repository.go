package customer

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

// queryRowContext runs the query on tx if non-nil, otherwise on db. Returns *sql.Row for Scan.
func queryRowContext(ctx context.Context, db *postgres.DB, tx *postgres.Tx, query string, args ...interface{}) *sql.Row {
	if tx != nil {
		return tx.QueryRowContext(ctx, query, args...)
	}
	return db.QueryRowContext(ctx, query, args...)
}

// execContext runs Exec on tx when non-nil, otherwise on db.
func execContext(ctx context.Context, db *postgres.DB, tx *postgres.Tx, query string, args ...interface{}) (sql.Result, error) {
	if tx != nil {
		return tx.ExecContext(ctx, query, args...)
	}
	return db.ExecContext(ctx, query, args...)
}

// track appends one audit/support row for a customer.
func (s *Service) track(ctx context.Context, tx *postgres.Tx, p Track) error {
	var meta interface{}
	if len(p.Metadata) > 0 {
		meta = []byte(p.Metadata)
	}
	q := `
		INSERT INTO customer_activity (customer_id, activity_type, description, metadata, ip_address, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := execContext(ctx, s.db, tx, q,
		p.CustomerID,
		p.ActivityType,
		p.Description,
		meta,
		p.IPAddress,
		p.UserAgent,
	)
	return err
}

// createWithTx inserts a new customer using the given transaction, or s.db if tx is nil.
func (s *Service) createWithTx(ctx context.Context, tx *postgres.Tx, id string, params CreateParams) (*Customer, error) {
	query := `
		INSERT INTO customer (
			id, external_id, business_id, email, phone_number,
			first_name, last_name, country, password, kyc_level,
			status, metadata
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, 1,
			'active', COALESCE($10, '{}'::jsonb)
		)
		RETURNING id, external_id, business_id, email, phone_number,
			first_name, last_name, country, bvn, nin,
			kyc_level, status, metadata, created_at, updated_at
	`

	rower := queryRowContext(ctx, s.db, tx, query,
		id,
		params.ExternalID,
		params.BusinessID,
		params.Email,
		params.PhoneNumber,
		params.FirstName,
		params.LastName,
		params.Country,
		params.Password, // Will be hashed by database trigger
		params.Metadata,
	)
	var c Customer
	err := rower.Scan(
		&c.ID,
		&c.ExternalID,
		&c.BusinessID,
		&c.Email,
		&c.PhoneNumber,
		&c.FirstName,
		&c.LastName,
		&c.Country,
		&c.BVN,
		&c.NIN,
		&c.KYCLevel,
		&c.Status,
		&c.Metadata,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.ConstraintName {
			case "customer_phone_number_key":
				return nil, ErrPhoneExists
			case "idx_customer_email_unique":
				return nil, ErrEmailExists
			case "uq_customer_business_external", "idx_customer_business_external_unique":
				return nil, ErrExternalIDExists
			}
		}
		return nil, err
	}

	return &c, nil
}

// getByID retrieves a customer by ID.
func (s *Service) getByID(ctx context.Context, id string) (*Customer, error) {
	query := `
		SELECT id, external_id, business_id, email, phone_number,
			first_name, last_name, country, bvn, nin,
			kyc_level, status, metadata, created_at, updated_at
		FROM customer
		WHERE id = $1 AND status != 'deleted'
	`

	var c Customer
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&c.ID,
		&c.ExternalID,
		&c.BusinessID,
		&c.Email,
		&c.PhoneNumber,
		&c.FirstName,
		&c.LastName,
		&c.Country,
		&c.BVN,
		&c.NIN,
		&c.KYCLevel,
		&c.Status,
		&c.Metadata,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &c, nil
}

// getByEmail retrieves a customer by email.
func (s *Service) getByEmail(ctx context.Context, email string) (*Customer, error) {
	query := `
		SELECT id, external_id, business_id, email, phone_number,
			first_name, last_name, country, bvn, nin,
			kyc_level, status, metadata, created_at, updated_at
		FROM customer
		WHERE email = $1 AND status != 'deleted'
	`

	var c Customer
	err := s.db.QueryRowContext(ctx, query, email).Scan(
		&c.ID,
		&c.ExternalID,
		&c.BusinessID,
		&c.Email,
		&c.PhoneNumber,
		&c.FirstName,
		&c.LastName,
		&c.Country,
		&c.BVN,
		&c.NIN,
		&c.KYCLevel,
		&c.Status,
		&c.Metadata,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &c, nil
}

// getByPhone retrieves a customer by phone number.
func (s *Service) getByPhone(ctx context.Context, phoneNumber string) (*Customer, error) {
	query := `
		SELECT id, external_id, business_id, email, phone_number,
			first_name, last_name, country, bvn, nin,
			kyc_level, status, metadata, created_at, updated_at
		FROM customer
		WHERE phone_number = $1 AND status != 'deleted'
	`

	var c Customer
	err := s.db.QueryRowContext(ctx, query, phoneNumber).Scan(
		&c.ID,
		&c.ExternalID,
		&c.BusinessID,
		&c.Email,
		&c.PhoneNumber,
		&c.FirstName,
		&c.LastName,
		&c.Country,
		&c.BVN,
		&c.NIN,
		&c.KYCLevel,
		&c.Status,
		&c.Metadata,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &c, nil
}

// updateWithTx updates a customer's profile using the given transaction, or s.db if tx is nil.
func (s *Service) updateWithTx(ctx context.Context, tx *postgres.Tx, id string, params UpdateParams) (*Customer, error) {
	query := `
		UPDATE customer
		SET first_name = COALESCE($2, first_name),
			last_name = COALESCE($3, last_name),
			email = COALESCE($4, email),
			metadata = COALESCE($5, metadata),
			updated_at = NOW()
		WHERE id = $1 AND status != 'deleted'
		RETURNING id, external_id, business_id, email, phone_number,
			first_name, last_name, country, bvn, nin,
			kyc_level, status, metadata, created_at, updated_at
	`

	rower := queryRowContext(ctx, s.db, tx, query,
		id,
		params.FirstName,
		params.LastName,
		params.Email,
		params.Metadata,
	)

	var c Customer
	err := rower.Scan(
		&c.ID,
		&c.ExternalID,
		&c.BusinessID,
		&c.Email,
		&c.PhoneNumber,
		&c.FirstName,
		&c.LastName,
		&c.Country,
		&c.BVN,
		&c.NIN,
		&c.KYCLevel,
		&c.Status,
		&c.Metadata,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.ConstraintName == "idx_customer_email_unique" {
				return nil, ErrEmailExists
			}
		}
		return nil, err
	}

	return &c, nil
}

// updateKYC updates a customer's KYC data.
func (s *Service) updateKYC(ctx context.Context, id string, bvnHash, ninHash *string, kycLevel KYCLevel) (*Customer, error) {
	return s.updateKYCWithTx(ctx, nil, id, bvnHash, ninHash, kycLevel)
}

// updateKYCWithTx updates a customer's KYC data using the given transaction, or s.db if tx is nil.
func (s *Service) updateKYCWithTx(ctx context.Context, tx *postgres.Tx, id string, bvnHash, ninHash *string, kycLevel KYCLevel) (*Customer, error) {
	query := `
		UPDATE customer
		SET bvn = COALESCE($2, bvn),
			nin = COALESCE($3, nin),
			kyc_level = CASE WHEN $4 > 0 THEN $4 ELSE kyc_level END,
			updated_at = NOW()
		WHERE id = $1 AND status != 'deleted'
		RETURNING id, external_id, business_id, email, phone_number,
			first_name, last_name, country, bvn, nin,
			kyc_level, status, metadata, created_at, updated_at
	`

	rower := queryRowContext(ctx, s.db, tx, query,
		id,
		bvnHash,
		ninHash,
		kycLevel,
	)

	var c Customer
	err := rower.Scan(
		&c.ID,
		&c.ExternalID,
		&c.BusinessID,
		&c.Email,
		&c.PhoneNumber,
		&c.FirstName,
		&c.LastName,
		&c.Country,
		&c.BVN,
		&c.NIN,
		&c.KYCLevel,
		&c.Status,
		&c.Metadata,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.ConstraintName {
			case "idx_customer_bvn":
				return nil, ErrBVNExists
			case "idx_customer_nin":
				return nil, ErrNINExists
			}
		}
		return nil, err
	}

	return &c, nil
}

// updateStatus updates a customer's status.
func (s *Service) updateStatus(ctx context.Context, id string, status Status) (*Customer, error) {
	return s.updateStatusWithTx(ctx, nil, id, status)
}

// updateStatusWithTx updates a customer's status using the given transaction, or s.db if tx is nil.
func (s *Service) updateStatusWithTx(ctx context.Context, tx *postgres.Tx, id string, status Status) (*Customer, error) {
	query := `
		UPDATE customer
		SET status = $2,
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, external_id, business_id, email, phone_number,
			first_name, last_name, country, bvn, nin,
			kyc_level, status, metadata, created_at, updated_at
	`

	rower := queryRowContext(ctx, s.db, tx, query, id, status)

	var c Customer
	err := rower.Scan(
		&c.ID,
		&c.ExternalID,
		&c.BusinessID,
		&c.Email,
		&c.PhoneNumber,
		&c.FirstName,
		&c.LastName,
		&c.Country,
		&c.BVN,
		&c.NIN,
		&c.KYCLevel,
		&c.Status,
		&c.Metadata,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &c, nil
}

// list retrieves a paginated list of customers.
func (s *Service) list(ctx context.Context, filter Filter) ([]Customer, int64, error) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	conditions = append(conditions, "status != 'deleted'")

	if filter.BusinessID != nil {
		conditions = append(conditions, fmt.Sprintf("business_id = $%d", argIndex))
		args = append(args, *filter.BusinessID)
		argIndex++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}

	if filter.KYCLevel != nil {
		conditions = append(conditions, fmt.Sprintf("kyc_level = $%d", argIndex))
		args = append(args, *filter.KYCLevel)
		argIndex++
	}

	if filter.Country != nil {
		conditions = append(conditions, fmt.Sprintf("country = $%d", argIndex))
		args = append(args, *filter.Country)
		argIndex++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		conditions = append(conditions, fmt.Sprintf("(LOWER(email) LIKE $%d OR phone_number LIKE $%d OR LOWER(first_name) LIKE $%d OR LOWER(last_name) LIKE $%d)", argIndex, argIndex, argIndex, argIndex))
		args = append(args, searchPattern)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := "SELECT COUNT(*) FROM customer " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, external_id, business_id, email, phone_number,
			first_name, last_name, country, bvn, nin,
			kyc_level, status, metadata, created_at, updated_at
		FROM customer
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	customers := []Customer{}
	for rows.Next() {
		var c Customer
		if err := rows.Scan(
			&c.ID,
			&c.ExternalID,
			&c.BusinessID,
			&c.Email,
			&c.PhoneNumber,
			&c.FirstName,
			&c.LastName,
			&c.Country,
			&c.BVN,
			&c.NIN,
			&c.KYCLevel,
			&c.Status,
			&c.Metadata,
			&c.CreatedAt,
			&c.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		customers = append(customers, c)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return customers, total, nil
}

// comparePassword uses the database function to verify password.
func (s *Service) comparePassword(ctx context.Context, customerID, password string) (bool, error) {
	query := `
		SELECT compare_password($1, password)
		FROM customer
		WHERE id = $2
	`

	var valid bool
	err := s.db.QueryRowContext(ctx, query, password, customerID).Scan(&valid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return valid, nil
}

// getCustomerWallets retrieves wallets for a customer.
func (s *Service) getCustomerWallets(ctx context.Context, customerID string) ([]CustomerWalletInfo, error) {
	query := `
		SELECT w.id, w.currency, w.status,
			COALESCE((get_customer_wallet_balances(w.customer_id, w.currency)->>'available_balance')::DECIMAL(20,2), 0)
		FROM customer_wallet w
		WHERE w.customer_id = $1 AND w.status != 'closed'
	`

	rows, err := s.db.QueryContext(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	wallets := []CustomerWalletInfo{}
	for rows.Next() {
		var w CustomerWalletInfo
		if err := rows.Scan(&w.ID, &w.Currency, &w.Status, &w.Balance); err != nil {
			return nil, err
		}
		wallets = append(wallets, w)
	}

	return wallets, rows.Err()
}

// getCustomerActivities retrieves activities for a customer.
func (s *Service) getCustomerActivities(ctx context.Context, customerID string, filter ActivityFilter) ([]Activity, int64, error) {
	var conditions []string
	args := []interface{}{customerID}
	argIndex := 2

	conditions = append(conditions, "customer_id = $1")

	if filter.ActivityType != nil {
		conditions = append(conditions, fmt.Sprintf("activity_type = $%d", argIndex))
		args = append(args, *filter.ActivityType)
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

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	countQuery := "SELECT COUNT(*) FROM customer_activity " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT id, customer_id, activity_type, description, metadata, ip_address, user_agent, created_at
		FROM customer_activity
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

	activities := []Activity{}
	for rows.Next() {
		var a Activity
		var id int64
		var metadata []byte
		if err := rows.Scan(&id, &a.CustomerID, &a.ActivityType, &a.Description, &metadata, &a.IPAddress, &a.UserAgent, &a.CreatedAt); err != nil {
			return nil, 0, err
		}
		a.ID = strconv.FormatInt(id, 10)
		a.Metadata = metadata
		activities = append(activities, a)
	}

	return activities, total, rows.Err()
}

// customerTransactionPartyClause matches CBS `transaction` rows where the party is a customer (sender or recipient).
// Uses LOWER(TRIM(...)) so values remain correct if casing differs in stored rows.
const customerTransactionPartyClause = `(
	(sender_id = $1 AND LOWER(TRIM(sender_type)) = 'customer')
	OR (recipient_id = $1 AND LOWER(TRIM(COALESCE(recipient_type, ''))) = 'customer')
)`

// getCustomer360Stats returns lifetime aggregates for completed/confirmed transactions (admin Customer 360).
func (s *Service) getCustomer360Stats(ctx context.Context, customerID string) (*CustomerTransactionStats, error) {
	countCompleted := fmt.Sprintf(`
		SELECT COUNT(*) FROM transaction
		WHERE %s AND status IN ('completed', 'confirmed')
	`, customerTransactionPartyClause)
	var completedTotal int64
	if err := s.db.QueryRowContext(ctx, countCompleted, customerID).Scan(&completedTotal); err != nil {
		return nil, err
	}

	// Per leg: outbound uses total_amount (principal + sender fees debited from sender); inbound uses principal amount credited.
	statsSQL := fmt.Sprintf(`
		SELECT
			currency,
			COUNT(*) FILTER (WHERE status IN ('completed', 'confirmed')) AS completed_count,
			COALESCE(SUM(
				CASE
					WHEN status NOT IN ('completed', 'confirmed') THEN 0
					WHEN sender_id = $1 AND LOWER(TRIM(sender_type)) = 'customer' THEN total_amount
					WHEN recipient_id = $1 AND LOWER(TRIM(COALESCE(recipient_type, ''))) = 'customer' THEN amount
					ELSE 0
				END
			), 0) AS completed_volume,
			COALESCE(SUM(total_amount) FILTER (
				WHERE status IN ('completed', 'confirmed')
				AND sender_id = $1 AND LOWER(TRIM(sender_type)) = 'customer'
			), 0) AS outbound_volume,
			COALESCE(SUM(amount) FILTER (
				WHERE status IN ('completed', 'confirmed')
				AND recipient_id = $1 AND LOWER(TRIM(COALESCE(recipient_type, ''))) = 'customer'
			), 0) AS inbound_volume
		FROM transaction
		WHERE %s
		GROUP BY currency
		ORDER BY currency
	`, customerTransactionPartyClause)

	rows, err := s.db.QueryContext(ctx, statsSQL, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := &CustomerTransactionStats{
		CompletedTransactionCount: completedTotal,
		ByCurrency:                []CustomerTransactionCurrencyStats{},
	}
	for rows.Next() {
		var row CustomerTransactionCurrencyStats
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
	`, customerTransactionPartyClause)
	var last sql.NullTime
	if err := s.db.QueryRowContext(ctx, lastSQL, customerID).Scan(&last); err != nil {
		return nil, err
	}
	if last.Valid {
		t := last.Time
		out.LastCompletedAt = &t
	}

	return out, nil
}

// getCustomerTransactions retrieves transactions for a customer.
func (s *Service) getCustomerTransactions(ctx context.Context, customerID string, filter TransactionFilter) ([]CustomerTransaction, int64, error) {
	var conditions []string
	args := []interface{}{customerID}
	argIndex := 2

	conditions = append(conditions, customerTransactionPartyClause)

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

	transactions := []CustomerTransaction{}
	for rows.Next() {
		var t CustomerTransaction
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

// getKYCStatus retrieves KYC status for a customer.
func (s *Service) getKYCStatus(ctx context.Context, customerID string) (*KYCStatus, error) {
	query := `
		SELECT c.id, c.kyc_level, c.status,
			ARRAY(SELECT doc_type FROM kyc_documents_required WHERE customer_id = c.id) as docs_required,
			ARRAY(SELECT doc_type FROM kyc_documents_submitted WHERE customer_id = c.id) as docs_submitted,
			(SELECT MIN(created_at) FROM kyc_documents_required WHERE customer_id = c.id AND status = 'pending') as pending_since,
			(SELECT MAX(verified_at) FROM kyc_verification WHERE customer_id = c.id) as verified_at,
			c.updated_at,
			COALESCE(get_kyc_tier_requirements(c.kyc_level), get_kyc_tier_requirements(1)) AS tier_limits
		FROM customer c
		WHERE c.id = $1
	`

	var status KYCStatus
	var docsRequired, docsSubmitted []string
	var tierLimits []byte
	err := s.db.QueryRowContext(ctx, query, customerID).Scan(
		&status.CustomerID, &status.KYCLevel, &status.Status,
		&docsRequired, &docsSubmitted, &status.PendingSince, &status.VerifiedAt, &status.UpdatedAt,
		&tierLimits,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	status.DocumentsRequired = docsRequired
	status.DocumentsSubmitted = docsSubmitted
	if len(tierLimits) > 0 {
		status.TierLimits = tierLimits
	}
	return &status, nil
}

// getKYCPendingSummary retrieves summary of pending KYC verifications.
func (s *Service) getKYCPendingSummary(ctx context.Context) (*KYCPendingSummary, error) {
	query := `
		SELECT
			COUNT(*) FILTER (WHERE kyc_level = 1) as tier1,
			COUNT(*) FILTER (WHERE kyc_level = 2) as tier2,
			COUNT(*) FILTER (WHERE kyc_level = 3) as tier3,
			COUNT(*) FILTER (WHERE kyc_level = 1 AND created_at < CURRENT_DATE - INTERVAL '7 days') as overdue,
			COUNT(*) FILTER (WHERE DATE(updated_at) = CURRENT_DATE) as submitted_today
		FROM customer
		WHERE kyc_level < 3 AND status = 'active'
	`

	var summary KYCPendingSummary
	err := s.db.QueryRowContext(ctx, query).Scan(
		&summary.Tier1Pending, &summary.Tier2Pending, &summary.Tier3Pending,
		&summary.OverdueCount, &summary.SubmittedToday,
	)
	if err != nil {
		return nil, err
	}
	summary.TotalPending = summary.Tier1Pending + summary.Tier2Pending + summary.Tier3Pending
	return &summary, nil
}

// requestDocuments requests documents from a customer for KYC.
func (s *Service) requestDocuments(ctx context.Context, params RequestDocumentsParams) error {
	query := `
		INSERT INTO kyc_documents_required (customer_id, doc_type, reason, requested_by, status)
		SELECT $1, unnest($2::text[]), $3, $4, 'pending'
		ON CONFLICT (customer_id, doc_type) DO UPDATE SET
			reason = EXCLUDED.reason,
			requested_by = EXCLUDED.requested_by,
			status = 'pending',
			created_at = NOW()
	`

	_, err := s.db.ExecContext(ctx, query, params.CustomerID, params.DocumentTypes, params.Reason, params.RequestedBy)
	return err
}
