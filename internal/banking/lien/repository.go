package lien

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// sqlQuerier matches *postgres.DB and *postgres.Tx so lien reads/writes can run inside a caller transaction.
type sqlQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// placeCustomerLien places a lien on a customer wallet using the stored procedure (pool connection).
func (s *Service) placeCustomerLien(ctx context.Context, params CreateParams) (*Lien, error) {
	return s.placeCustomerLienWith(ctx, s.db, params)
}

// placeCustomerLienWith places a customer lien using the given querier (pool or open transaction).
func (s *Service) placeCustomerLienWith(ctx context.Context, q sqlQuerier, params CreateParams) (*Lien, error) {
	query := `SELECT place_customer_wallet_lien($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	var jsonResult []byte
	err := q.QueryRowContext(ctx, query,
		params.OwnerID,
		params.Amount,
		params.Reason,
		params.Currency,
		params.Country,
		params.Description,
		params.PlacedBy,
		params.ExpiresAt,
		params.ConsumerReference,
	).Scan(&jsonResult)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(jsonResult, &result); err != nil {
		return nil, fmt.Errorf("unmarshal lien result: %w", err)
	}

	if success, ok := result["success"].(bool); !ok || !success {
		if errMsg, ok := result["error"].(string); ok {
			if strings.Contains(errMsg, "Insufficient") {
				return nil, ErrInsufficientBalance
			}
			if strings.Contains(errMsg, "not found") {
				return nil, ErrWalletNotFound
			}
			return nil, fmt.Errorf("%s", errMsg)
		}
		return nil, fmt.Errorf("failed to place lien")
	}

	lienRef := result["lien_reference"].(string)
	return s.getLienByReferenceWith(ctx, q, lienRef, OwnerTypeCustomer)
}

// placeBusinessLien places a lien on a business wallet using the stored procedure (pool connection).
func (s *Service) placeBusinessLien(ctx context.Context, params CreateParams) (*Lien, error) {
	return s.placeBusinessLienWith(ctx, s.db, params)
}

// placeBusinessLienWith places a business lien using the given querier (pool or open transaction).
func (s *Service) placeBusinessLienWith(ctx context.Context, q sqlQuerier, params CreateParams) (*Lien, error) {
	query := `SELECT place_business_wallet_lien($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	var jsonResult []byte
	err := q.QueryRowContext(ctx, query,
		params.OwnerID,
		params.Amount,
		params.Reason,
		params.Currency,
		params.Country,
		params.Description,
		params.PlacedBy,
		params.ExpiresAt,
		params.ConsumerReference,
	).Scan(&jsonResult)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(jsonResult, &result); err != nil {
		return nil, fmt.Errorf("unmarshal lien result: %w", err)
	}

	if success, ok := result["success"].(bool); !ok || !success {
		if errMsg, ok := result["error"].(string); ok {
			if strings.Contains(errMsg, "Insufficient") {
				return nil, ErrInsufficientBalance
			}
			if strings.Contains(errMsg, "not found") {
				return nil, ErrWalletNotFound
			}
			return nil, fmt.Errorf("%s", errMsg)
		}
		return nil, fmt.Errorf("failed to place lien")
	}

	lienRef := result["lien_reference"].(string)
	return s.getLienByReferenceWith(ctx, q, lienRef, OwnerTypeBusiness)
}

// releaseCustomerLien releases a customer lien using the stored procedure.
func (s *Service) releaseCustomerLien(ctx context.Context, reference, releasedBy string) error {
	return s.releaseCustomerLienWith(ctx, s.db, reference, releasedBy)
}

// releaseCustomerLienWith releases a customer lien using the given querier.
func (s *Service) releaseCustomerLienWith(ctx context.Context, q sqlQuerier, reference, releasedBy string) error {
	query := `SELECT release_customer_wallet_lien($1, $2)`

	var jsonResult []byte
	err := q.QueryRowContext(ctx, query, reference, releasedBy).Scan(&jsonResult)
	if err != nil {
		return err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(jsonResult, &result); err != nil {
		return fmt.Errorf("unmarshal release result: %w", err)
	}

	if success, ok := result["success"].(bool); !ok || !success {
		if errMsg, ok := result["error"].(string); ok {
			if strings.Contains(errMsg, "not found") {
				return ErrNotFound
			}
			if strings.Contains(errMsg, "already released") {
				return ErrAlreadyReleased
			}
			return fmt.Errorf("%s", errMsg)
		}
		return fmt.Errorf("failed to release lien")
	}

	return nil
}

// releaseBusinessLien releases a business lien using the stored procedure.
func (s *Service) releaseBusinessLien(ctx context.Context, reference, releasedBy string) error {
	return s.releaseBusinessLienWith(ctx, s.db, reference, releasedBy)
}

// releaseBusinessLienWith releases a business lien using the given querier.
func (s *Service) releaseBusinessLienWith(ctx context.Context, q sqlQuerier, reference, releasedBy string) error {
	query := `SELECT release_business_wallet_lien($1, $2)`

	var jsonResult []byte
	err := q.QueryRowContext(ctx, query, reference, releasedBy).Scan(&jsonResult)
	if err != nil {
		return err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(jsonResult, &result); err != nil {
		return fmt.Errorf("unmarshal release result: %w", err)
	}

	if success, ok := result["success"].(bool); !ok || !success {
		if errMsg, ok := result["error"].(string); ok {
			if strings.Contains(errMsg, "not found") {
				return ErrNotFound
			}
			if strings.Contains(errMsg, "already released") {
				return ErrAlreadyReleased
			}
			return fmt.Errorf("%s", errMsg)
		}
		return fmt.Errorf("failed to release lien")
	}

	return nil
}

// getLienByID retrieves a lien by its ID.
// metadata is scanned via []byte then json.RawMessage — same pattern as notification_template.variables
// in internal/operations/notification/repository.go (pgx/stdlib does not scan jsonb into json.RawMessage).
func (s *Service) getLienByID(ctx context.Context, id int64, ownerType OwnerType) (*Lien, error) {
	table := s.getLienTable(ownerType)
	ownerCol := s.getOwnerColumn(ownerType)

	query := fmt.Sprintf(`
		SELECT id, %s, wallet_id, lien_reference, amount, country, currency,
			status, reason, description, placed_by, placed_at, released_by, released_at,
			expires_at, consumer_reference, metadata, created_at, updated_at
		FROM %s
		WHERE id = $1
	`, ownerCol, table)

	var l Lien
	var metadata []byte
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&l.ID,
		&l.OwnerID,
		&l.WalletID,
		&l.LienReference,
		&l.Amount,
		&l.Country,
		&l.Currency,
		&l.Status,
		&l.Reason,
		&l.Description,
		&l.PlacedBy,
		&l.PlacedAt,
		&l.ReleasedBy,
		&l.ReleasedAt,
		&l.ExpiresAt,
		&l.ConsumerReference,
		&metadata,
		&l.CreatedAt,
		&l.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	l.Metadata = json.RawMessage(metadata)

	l.OwnerType = ownerType
	return &l, nil
}

// getLienByReference retrieves a lien by its reference (pool connection).
func (s *Service) getLienByReference(ctx context.Context, reference string, ownerType OwnerType) (*Lien, error) {
	return s.getLienByReferenceWith(ctx, s.db, reference, ownerType)
}

// getLienByReferenceWith retrieves a lien by reference using the given querier (pool or open transaction).
func (s *Service) getLienByReferenceWith(ctx context.Context, q sqlQuerier, reference string, ownerType OwnerType) (*Lien, error) {
	table := s.getLienTable(ownerType)
	ownerCol := s.getOwnerColumn(ownerType)

	query := fmt.Sprintf(`
		SELECT id, %s, wallet_id, lien_reference, amount, country, currency,
			status, reason, description, placed_by, placed_at, released_by, released_at,
			expires_at, consumer_reference, metadata, created_at, updated_at
		FROM %s
		WHERE lien_reference = $1
	`, ownerCol, table)

	var l Lien
	var metadata []byte
	err := q.QueryRowContext(ctx, query, reference).Scan(
		&l.ID,
		&l.OwnerID,
		&l.WalletID,
		&l.LienReference,
		&l.Amount,
		&l.Country,
		&l.Currency,
		&l.Status,
		&l.Reason,
		&l.Description,
		&l.PlacedBy,
		&l.PlacedAt,
		&l.ReleasedBy,
		&l.ReleasedAt,
		&l.ExpiresAt,
		&l.ConsumerReference,
		&metadata,
		&l.CreatedAt,
		&l.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	l.Metadata = json.RawMessage(metadata)

	l.OwnerType = ownerType
	return &l, nil
}

// extendLien extends the expiration of a lien.
func (s *Service) extendLien(ctx context.Context, id int64, ownerType OwnerType, params ExtendParams) error {
	table := s.getLienTable(ownerType)

	query := fmt.Sprintf(`
		UPDATE %s
		SET expires_at = $2, updated_at = NOW()
		WHERE id = $1 AND status = 'active'
	`, table)

	result, err := s.db.ExecContext(ctx, query, id, params.ExpiresAt)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		// Check if lien exists
		lien, err := s.getLienByID(ctx, id, ownerType)
		if err != nil {
			return ErrNotFound
		}
		if lien.Status == LienStatusReleased {
			return ErrAlreadyReleased
		}
		if lien.Status == LienStatusExpired {
			return ErrAlreadyExpired
		}
		return ErrInvalidStatus
	}

	return nil
}

// listLiens lists liens with filters.
func (s *Service) listLiens(ctx context.Context, filter Filter) ([]Lien, int64, error) {
	var liens []Lien
	var total int64

	// We need to query both tables and combine results
	customerLiens, customerTotal, err := s.listLiensFromTable(ctx, "customer_wallet_lien", "customer_id", OwnerTypeCustomer, filter)
	if err != nil {
		return nil, 0, err
	}

	businessLiens, businessTotal, err := s.listLiensFromTable(ctx, "business_wallet_lien", "business_id", OwnerTypeBusiness, filter)
	if err != nil {
		return nil, 0, err
	}

	// Filter by owner type if specified
	if filter.OwnerType != nil {
		switch *filter.OwnerType {
		case OwnerTypeCustomer:
			return customerLiens, customerTotal, nil
		case OwnerTypeBusiness:
			return businessLiens, businessTotal, nil
		}
	}

	// Combine and apply pagination
	liens = append(liens, customerLiens...)
	liens = append(liens, businessLiens...)
	total = customerTotal + businessTotal

	return liens, total, nil
}

// listLiensFromTable lists liens from a specific table.
func (s *Service) listLiensFromTable(ctx context.Context, table, ownerCol string, ownerType OwnerType, filter Filter) ([]Lien, int64, error) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	if filter.OwnerID != nil {
		conditions = append(conditions, fmt.Sprintf("%s = $%d", ownerCol, argIndex))
		args = append(args, *filter.OwnerID)
		argIndex++
	}

	if filter.WalletID != nil {
		conditions = append(conditions, fmt.Sprintf("wallet_id = $%d", argIndex))
		args = append(args, *filter.WalletID)
		argIndex++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}

	if filter.Currency != nil {
		conditions = append(conditions, fmt.Sprintf("currency = $%d", argIndex))
		args = append(args, *filter.Currency)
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
		return []Lien{}, 0, nil
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, %s, wallet_id, lien_reference, amount, country, currency,
			status, reason, description, placed_by, placed_at, released_by, released_at,
			expires_at, consumer_reference, metadata, created_at, updated_at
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

	liens := []Lien{}
	for rows.Next() {
		var l Lien
		var metadata []byte
		if err := rows.Scan(
			&l.ID,
			&l.OwnerID,
			&l.WalletID,
			&l.LienReference,
			&l.Amount,
			&l.Country,
			&l.Currency,
			&l.Status,
			&l.Reason,
			&l.Description,
			&l.PlacedBy,
			&l.PlacedAt,
			&l.ReleasedBy,
			&l.ReleasedAt,
			&l.ExpiresAt,
			&l.ConsumerReference,
			&metadata,
			&l.CreatedAt,
			&l.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		l.Metadata = json.RawMessage(metadata)
		l.OwnerType = ownerType
		liens = append(liens, l)
	}

	return liens, total, rows.Err()
}

// listActiveLiensByWallet lists active liens for a wallet.
func (s *Service) listActiveLiensByWallet(ctx context.Context, walletID int64, ownerType OwnerType) ([]Lien, error) {
	table := s.getLienTable(ownerType)
	ownerCol := s.getOwnerColumn(ownerType)

	query := fmt.Sprintf(`
		SELECT id, %s, wallet_id, lien_reference, amount, country, currency,
			status, reason, description, placed_by, placed_at, released_by, released_at,
			expires_at, consumer_reference, metadata, created_at, updated_at
		FROM %s
		WHERE wallet_id = $1 AND status = 'active'
			AND (expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP)
		ORDER BY created_at DESC
	`, ownerCol, table)

	rows, err := s.db.QueryContext(ctx, query, walletID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var liens []Lien
	for rows.Next() {
		var l Lien
		var metadata []byte
		if err := rows.Scan(
			&l.ID,
			&l.OwnerID,
			&l.WalletID,
			&l.LienReference,
			&l.Amount,
			&l.Country,
			&l.Currency,
			&l.Status,
			&l.Reason,
			&l.Description,
			&l.PlacedBy,
			&l.PlacedAt,
			&l.ReleasedBy,
			&l.ReleasedAt,
			&l.ExpiresAt,
			&l.ConsumerReference,
			&metadata,
			&l.CreatedAt,
			&l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		l.Metadata = json.RawMessage(metadata)
		l.OwnerType = ownerType
		liens = append(liens, l)
	}

	return liens, rows.Err()
}

// getTotalLienAmount returns the sum of active liens for a wallet.
func (s *Service) getTotalLienAmount(ctx context.Context, walletID int64, ownerType OwnerType) (decimal.Decimal, error) {
	table := s.getLienTable(ownerType)

	query := fmt.Sprintf(`
		SELECT COALESCE(SUM(amount), 0)
		FROM %s
		WHERE wallet_id = $1 AND status = 'active'
			AND (expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP)
	`, table)

	var amount decimal.Decimal
	err := s.db.QueryRowContext(ctx, query, walletID).Scan(&amount)
	if err != nil {
		return decimal.Zero, err
	}

	return amount, nil
}

// getLienSummary returns aggregate lien information for a wallet.
func (s *Service) getLienSummary(ctx context.Context, walletID int64, ownerType OwnerType) (*LienSummary, error) {
	table := s.getLienTable(ownerType)
	walletTable := s.getWalletTable(ownerType)
	ownerCol := s.getOwnerColumn(ownerType)

	query := fmt.Sprintf(`
		SELECT
			w.id,
			w.%s,
			w.currency,
			COALESCE(SUM(l.amount) FILTER (WHERE l.status = 'active' AND (l.expires_at IS NULL OR l.expires_at > CURRENT_TIMESTAMP)), 0) as total_liens,
			COUNT(l.id) FILTER (WHERE l.status = 'active' AND (l.expires_at IS NULL OR l.expires_at > CURRENT_TIMESTAMP)) as active_count
		FROM %s w
		LEFT JOIN %s l ON l.wallet_id = w.id
		WHERE w.id = $1
		GROUP BY w.id, w.%s, w.currency
	`, ownerCol, walletTable, table, ownerCol)

	var summary LienSummary
	err := s.db.QueryRowContext(ctx, query, walletID).Scan(
		&summary.WalletID,
		&summary.OwnerID,
		&summary.Currency,
		&summary.TotalLiens,
		&summary.ActiveCount,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrWalletNotFound
		}
		return nil, err
	}

	summary.OwnerType = ownerType
	summary.HasActiveLiens = summary.ActiveCount > 0

	return &summary, nil
}

// expireOverdueLiens expires all liens that have passed their expiration date.
func (s *Service) expireOverdueLiens(ctx context.Context) (int64, error) {
	var totalExpired int64

	// Expire customer liens
	customerQuery := `
		UPDATE customer_wallet_lien
		SET status = 'expired', updated_at = NOW()
		WHERE status = 'active' AND expires_at IS NOT NULL AND expires_at <= CURRENT_TIMESTAMP
	`
	result, err := s.db.ExecContext(ctx, customerQuery)
	if err != nil {
		return 0, err
	}
	rows, _ := result.RowsAffected()
	totalExpired += rows

	// Expire business liens
	businessQuery := `
		UPDATE business_wallet_lien
		SET status = 'expired', updated_at = NOW()
		WHERE status = 'active' AND expires_at IS NOT NULL AND expires_at <= CURRENT_TIMESTAMP
	`
	result, err = s.db.ExecContext(ctx, businessQuery)
	if err != nil {
		return totalExpired, err
	}
	rows, _ = result.RowsAffected()
	totalExpired += rows

	return totalExpired, nil
}

// listCustomerLiens lists all liens for a customer wallet.
func (s *Service) listCustomerLiens(ctx context.Context, customerID, currency string) ([]Lien, error) {
	query := `
		SELECT l.id, l.customer_id, l.wallet_id, l.lien_reference, l.amount, l.country, l.currency,
			l.status, l.reason, l.description, l.placed_by, l.placed_at, l.released_by, l.released_at,
			l.expires_at, l.consumer_reference, l.metadata, l.created_at, l.updated_at
		FROM customer_wallet_lien l
		JOIN customer_wallet w ON l.wallet_id = w.id
		WHERE l.customer_id = $1 AND w.currency = $2 AND l.status = 'active'
			AND (l.expires_at IS NULL OR l.expires_at > CURRENT_TIMESTAMP)
		ORDER BY l.created_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query, customerID, currency)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	liens := []Lien{}
	for rows.Next() {
		var l Lien
		var metadata []byte
		if err := rows.Scan(
			&l.ID,
			&l.OwnerID,
			&l.WalletID,
			&l.LienReference,
			&l.Amount,
			&l.Country,
			&l.Currency,
			&l.Status,
			&l.Reason,
			&l.Description,
			&l.PlacedBy,
			&l.PlacedAt,
			&l.ReleasedBy,
			&l.ReleasedAt,
			&l.ExpiresAt,
			&l.ConsumerReference,
			&metadata,
			&l.CreatedAt,
			&l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		l.Metadata = json.RawMessage(metadata)
		l.OwnerType = OwnerTypeCustomer
		liens = append(liens, l)
	}

	return liens, rows.Err()
}

// listBusinessLiens lists all liens for a business wallet.
func (s *Service) listBusinessLiens(ctx context.Context, businessID, currency string) ([]Lien, error) {
	query := `
		SELECT l.id, l.business_id, l.wallet_id, l.lien_reference, l.amount, l.country, l.currency,
			l.status, l.reason, l.description, l.placed_by, l.placed_at, l.released_by, l.released_at,
			l.expires_at, l.consumer_reference, l.metadata, l.created_at, l.updated_at
		FROM business_wallet_lien l
		JOIN business_wallet w ON l.wallet_id = w.id
		WHERE l.business_id = $1 AND w.currency = $2 AND l.status = 'active'
			AND (l.expires_at IS NULL OR l.expires_at > CURRENT_TIMESTAMP)
		ORDER BY l.created_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query, businessID, currency)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	liens := []Lien{}
	for rows.Next() {
		var l Lien
		var metadata []byte
		if err := rows.Scan(
			&l.ID,
			&l.OwnerID,
			&l.WalletID,
			&l.LienReference,
			&l.Amount,
			&l.Country,
			&l.Currency,
			&l.Status,
			&l.Reason,
			&l.Description,
			&l.PlacedBy,
			&l.PlacedAt,
			&l.ReleasedBy,
			&l.ReleasedAt,
			&l.ExpiresAt,
			&l.ConsumerReference,
			&metadata,
			&l.CreatedAt,
			&l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		l.Metadata = json.RawMessage(metadata)
		l.OwnerType = OwnerTypeBusiness
		liens = append(liens, l)
	}

	return liens, rows.Err()
}

// getGlobalSummary returns cross-wallet lien summary statistics.
func (s *Service) getGlobalSummary(ctx context.Context) (*GlobalSummary, error) {
	summary := &GlobalSummary{
		Timestamp: time.Now(),
	}

	// Count by status from both tables
	statusQuery := `
		SELECT 
			(SELECT COUNT(*) FROM customer_wallet_lien WHERE status = 'active') +
			(SELECT COUNT(*) FROM business_wallet_lien WHERE status = 'active') as total_active,
			(SELECT COUNT(*) FROM customer_wallet_lien WHERE status = 'released') +
			(SELECT COUNT(*) FROM business_wallet_lien WHERE status = 'released') as total_released,
			(SELECT COUNT(*) FROM customer_wallet_lien WHERE status = 'expired') +
			(SELECT COUNT(*) FROM business_wallet_lien WHERE status = 'expired') as total_expired
	`
	err := s.db.QueryRowContext(ctx, statusQuery).Scan(
		&summary.TotalActiveLiens,
		&summary.TotalReleasedLiens,
		&summary.TotalExpiredLiens,
	)
	if err != nil {
		return nil, err
	}

	// Sum amounts by currency for active liens
	currencyQuery := `
		SELECT currency, SUM(amount) as total
		FROM (
			SELECT currency, amount FROM customer_wallet_lien WHERE status = 'active'
			UNION ALL
			SELECT currency, amount FROM business_wallet_lien WHERE status = 'active'
		) combined
		GROUP BY currency
	`
	rows, err := s.db.QueryContext(ctx, currencyQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totalAmount := decimal.Zero
	for rows.Next() {
		var currency string
		var amount decimal.Decimal
		if err := rows.Scan(&currency, &amount); err != nil {
			return nil, err
		}
		totalAmount = totalAmount.Add(amount)
		switch currency {
		case "NGN":
			summary.TotalLienAmountNGN = amount
		case "USD":
			summary.TotalLienAmountUSD = amount
		case "EUR":
			summary.TotalLienAmountEUR = amount
		case "GBP":
			summary.TotalLienAmountGBP = amount
		}
	}
	summary.TotalLienAmount = totalAmount

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Count by owner type for active liens
	ownerQuery := `
		SELECT 
			(SELECT COUNT(*) FROM customer_wallet_lien WHERE status = 'active') as customer_count,
			(SELECT COUNT(*) FROM business_wallet_lien WHERE status = 'active') as business_count
	`
	err = s.db.QueryRowContext(ctx, ownerQuery).Scan(
		&summary.CustomerLienCount,
		&summary.BusinessLienCount,
	)
	if err != nil {
		return nil, err
	}

	// Count expiring soon (within 24 hours)
	expiringSoonQuery := `
		SELECT 
			(SELECT COUNT(*) FROM customer_wallet_lien WHERE status = 'active' AND expires_at IS NOT NULL AND expires_at <= CURRENT_TIMESTAMP + INTERVAL '24 hours') +
			(SELECT COUNT(*) FROM business_wallet_lien WHERE status = 'active' AND expires_at IS NOT NULL AND expires_at <= CURRENT_TIMESTAMP + INTERVAL '24 hours')
	`
	err = s.db.QueryRowContext(ctx, expiringSoonQuery).Scan(&summary.ExpiringSoonCount)
	if err != nil {
		return nil, err
	}

	// Count recently placed (last 24 hours)
	recentQuery := `
		SELECT 
			(SELECT COUNT(*) FROM customer_wallet_lien WHERE created_at >= CURRENT_TIMESTAMP - INTERVAL '24 hours') +
			(SELECT COUNT(*) FROM business_wallet_lien WHERE created_at >= CURRENT_TIMESTAMP - INTERVAL '24 hours')
	`
	err = s.db.QueryRowContext(ctx, recentQuery).Scan(&summary.RecentlyPlacedCount)
	if err != nil {
		return nil, err
	}

	return summary, nil
}

// listGlobalLiens lists all liens across wallets with filters.
func (s *Service) listGlobalLiens(ctx context.Context, filter GlobalFilter) ([]Lien, int64, error) {
	// Build conditions for both tables
	var conditions []string
	var args []interface{}
	argIndex := 1

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}
	if filter.Currency != nil {
		conditions = append(conditions, fmt.Sprintf("currency = $%d", argIndex))
		args = append(args, *filter.Currency)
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

	// Determine which tables to query
	var customerLiens, businessLiens []Lien
	var customerTotal, businessTotal int64
	var err error

	if filter.OwnerType == nil || *filter.OwnerType == OwnerTypeCustomer {
		customerLiens, customerTotal, err = s.listGlobalLiensFromTable(ctx, "customer_wallet_lien", "customer_id", OwnerTypeCustomer, whereClause, args)
		if err != nil {
			return nil, 0, err
		}
	}

	if filter.OwnerType == nil || *filter.OwnerType == OwnerTypeBusiness {
		businessLiens, businessTotal, err = s.listGlobalLiensFromTable(ctx, "business_wallet_lien", "business_id", OwnerTypeBusiness, whereClause, args)
		if err != nil {
			return nil, 0, err
		}
	}

	// Combine and paginate
	allLiens := append(customerLiens, businessLiens...)
	total := customerTotal + businessTotal

	// Sort by created_at desc
	sort.Slice(allLiens, func(i, j int) bool {
		return allLiens[i].CreatedAt.After(allLiens[j].CreatedAt)
	})

	// Apply pagination
	offset := filter.Offset()
	limit := filter.Limit()
	if offset >= len(allLiens) {
		return []Lien{}, total, nil
	}
	end := offset + limit
	if end > len(allLiens) {
		end = len(allLiens)
	}

	return allLiens[offset:end], total, nil
}

// listGlobalLiensFromTable lists liens from a specific table for global listing.
func (s *Service) listGlobalLiensFromTable(ctx context.Context, table, ownerCol string, ownerType OwnerType, whereClause string, baseArgs []interface{}) ([]Lien, int64, error) {
	// Count query
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s %s", table, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, baseArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []Lien{}, 0, nil
	}

	// Data query - get all for manual sorting/pagination
	query := fmt.Sprintf(`
		SELECT id, %s, wallet_id, lien_reference, amount, country, currency,
			status, reason, description, placed_by, placed_at, released_by, released_at,
			expires_at, consumer_reference, metadata, created_at, updated_at
		FROM %s
		%s
		ORDER BY created_at DESC
	`, ownerCol, table, whereClause)

	rows, err := s.db.QueryContext(ctx, query, baseArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	liens := []Lien{}
	for rows.Next() {
		var l Lien
		var metadata []byte
		if err := rows.Scan(
			&l.ID,
			&l.OwnerID,
			&l.WalletID,
			&l.LienReference,
			&l.Amount,
			&l.Country,
			&l.Currency,
			&l.Status,
			&l.Reason,
			&l.Description,
			&l.PlacedBy,
			&l.PlacedAt,
			&l.ReleasedBy,
			&l.ReleasedAt,
			&l.ExpiresAt,
			&l.ConsumerReference,
			&metadata,
			&l.CreatedAt,
			&l.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		l.Metadata = json.RawMessage(metadata)
		l.OwnerType = ownerType
		liens = append(liens, l)
	}

	return liens, total, rows.Err()
}

// Helper methods

func (s *Service) getLienTable(ownerType OwnerType) string {
	if ownerType == OwnerTypeBusiness {
		return "business_wallet_lien"
	}
	return "customer_wallet_lien"
}

func (s *Service) getWalletTable(ownerType OwnerType) string {
	if ownerType == OwnerTypeBusiness {
		return "business_wallet"
	}
	return "customer_wallet"
}

func (s *Service) getOwnerColumn(ownerType OwnerType) string {
	if ownerType == OwnerTypeBusiness {
		return "business_id"
	}
	return "customer_id"
}
