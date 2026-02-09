package wallet

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"
)

// createCustomerWallet creates a customer wallet.
func (s *Service) createCustomerWallet(ctx context.Context, params CreateParams) (*Wallet, error) {
	query := `
		INSERT INTO customer_wallet (customer_id, currency, status)
		VALUES ($1, $2, 'active')
		RETURNING id, customer_id, currency, status, created_at, updated_at
	`

	var w Wallet
	var ownerID string
	err := s.db.QueryRowContext(ctx, query, params.OwnerID, params.Currency).Scan(
		&w.ID,
		&ownerID,
		&w.Currency,
		&w.Status,
		&w.CreatedAt,
		&w.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.ConstraintName == "uq_cw_customer_currency" {
				return nil, ErrAlreadyExists
			}
		}
		return nil, err
	}

	w.OwnerID = ownerID
	w.OwnerType = WalletTypeCustomer
	return &w, nil
}

// createBusinessWallet creates a business wallet.
func (s *Service) createBusinessWallet(ctx context.Context, params CreateParams) (*Wallet, error) {
	query := `
		INSERT INTO business_wallet (business_id, currency, status)
		VALUES ($1, $2, 'active')
		RETURNING id, business_id, currency, status, created_at, updated_at
	`

	var w Wallet
	var ownerID string
	err := s.db.QueryRowContext(ctx, query, params.OwnerID, params.Currency).Scan(
		&w.ID,
		&ownerID,
		&w.Currency,
		&w.Status,
		&w.CreatedAt,
		&w.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.ConstraintName == "uq_bw_business_currency" {
				return nil, ErrAlreadyExists
			}
		}
		return nil, err
	}

	w.OwnerID = ownerID
	w.OwnerType = WalletTypeBusiness
	return &w, nil
}

// getCustomerWallet retrieves a customer wallet by currency.
func (s *Service) getCustomerWallet(ctx context.Context, customerID, currency string) (*Wallet, error) {
	query := `
		SELECT id, customer_id, currency, status, created_at, updated_at
		FROM customer_wallet
		WHERE customer_id = $1 AND currency = $2
	`

	var w Wallet
	var ownerID string
	err := s.db.QueryRowContext(ctx, query, customerID, currency).Scan(
		&w.ID,
		&ownerID,
		&w.Currency,
		&w.Status,
		&w.CreatedAt,
		&w.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	w.OwnerID = ownerID
	w.OwnerType = WalletTypeCustomer
	return &w, nil
}

// getBusinessWallet retrieves a business wallet by currency.
func (s *Service) getBusinessWallet(ctx context.Context, businessID, currency string) (*Wallet, error) {
	query := `
		SELECT id, business_id, currency, status, created_at, updated_at
		FROM business_wallet
		WHERE business_id = $1 AND currency = $2
	`

	var w Wallet
	var ownerID string
	err := s.db.QueryRowContext(ctx, query, businessID, currency).Scan(
		&w.ID,
		&ownerID,
		&w.Currency,
		&w.Status,
		&w.CreatedAt,
		&w.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	w.OwnerID = ownerID
	w.OwnerType = WalletTypeBusiness
	return &w, nil
}

// getCustomerWallets retrieves all wallets for a customer.
func (s *Service) getCustomerWallets(ctx context.Context, customerID string) ([]Wallet, error) {
	query := `
		SELECT id, customer_id, currency, status, created_at, updated_at
		FROM customer_wallet
		WHERE customer_id = $1
		ORDER BY currency
	`

	rows, err := s.db.QueryContext(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	wallets := []Wallet{}
	for rows.Next() {
		var w Wallet
		var ownerID string
		if err := rows.Scan(
			&w.ID,
			&ownerID,
			&w.Currency,
			&w.Status,
			&w.CreatedAt,
			&w.UpdatedAt,
		); err != nil {
			return nil, err
		}
		w.OwnerID = ownerID
		w.OwnerType = WalletTypeCustomer
		wallets = append(wallets, w)
	}

	return wallets, rows.Err()
}

// getBusinessWallets retrieves all wallets for a business.
func (s *Service) getBusinessWallets(ctx context.Context, businessID string) ([]Wallet, error) {
	query := `
		SELECT id, business_id, currency, status, created_at, updated_at
		FROM business_wallet
		WHERE business_id = $1
		ORDER BY currency
	`

	rows, err := s.db.QueryContext(ctx, query, businessID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	wallets := []Wallet{}
	for rows.Next() {
		var w Wallet
		var ownerID string
		if err := rows.Scan(
			&w.ID,
			&ownerID,
			&w.Currency,
			&w.Status,
			&w.CreatedAt,
			&w.UpdatedAt,
		); err != nil {
			return nil, err
		}
		w.OwnerID = ownerID
		w.OwnerType = WalletTypeBusiness
		wallets = append(wallets, w)
	}

	return wallets, rows.Err()
}

// getCustomerBalance uses the database function to get available balance.
func (s *Service) getCustomerBalance(ctx context.Context, customerID, currency string) (decimal.Decimal, error) {
	query := `SELECT get_customer_balance($1, $2)`

	var balance decimal.Decimal
	err := s.db.QueryRowContext(ctx, query, customerID, currency).Scan(&balance)
	if err != nil {
		return decimal.Zero, err
	}

	return balance, nil
}

// getBusinessBalance uses the database function to get available balance.
func (s *Service) getBusinessBalance(ctx context.Context, businessID, currency string) (decimal.Decimal, error) {
	query := `SELECT get_business_balance($1, $2)`

	var balance decimal.Decimal
	err := s.db.QueryRowContext(ctx, query, businessID, currency).Scan(&balance)
	if err != nil {
		return decimal.Zero, err
	}

	return balance, nil
}

// getCustomerWalletBalances uses the database function to get comprehensive balance info.
func (s *Service) getCustomerWalletBalances(ctx context.Context, customerID, currency string) (*WalletBalance, error) {
	query := `SELECT get_customer_wallet_balances($1, $2)`

	var jsonResult []byte
	err := s.db.QueryRowContext(ctx, query, customerID, currency).Scan(&jsonResult)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(jsonResult, &result); err != nil {
		return nil, fmt.Errorf("unmarshal balance result: %w", err)
	}

	balance := &WalletBalance{
		OwnerID:          customerID,
		Currency:         currency,
		TotalBalance:     parseDecimal(result["total_balance"]),
		TotalLiens:       parseDecimal(result["total_liens"]),
		AvailableBalance: parseDecimal(result["available_balance"]),
		PendingLiens:     parseDecimal(result["pending_liens"]),
		UnsettledBalance: parseDecimal(result["unsettled_balance"]),
		HasLiens:         parseBool(result["has_liens"]),
	}

	if walletID, ok := result["wallet_id"].(float64); ok {
		id := int64(walletID)
		balance.WalletID = &id
	}

	if ref, ok := result["last_transaction_reference"].(string); ok && ref != "" {
		balance.LastTransactionReference = &ref
	}

	if jeID, ok := result["last_journal_entry_id"].(float64); ok {
		id := int64(jeID)
		balance.LastJournalEntryID = &id
	}

	return balance, nil
}

// getBusinessWalletBalances uses the database function to get comprehensive balance info.
func (s *Service) getBusinessWalletBalances(ctx context.Context, businessID, currency string) (*WalletBalance, error) {
	query := `SELECT get_business_wallet_balances($1, $2)`

	var jsonResult []byte
	err := s.db.QueryRowContext(ctx, query, businessID, currency).Scan(&jsonResult)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(jsonResult, &result); err != nil {
		return nil, fmt.Errorf("unmarshal balance result: %w", err)
	}

	balance := &WalletBalance{
		OwnerID:          businessID,
		Currency:         currency,
		TotalBalance:     parseDecimal(result["total_balance"]),
		TotalLiens:       parseDecimal(result["total_liens"]),
		AvailableBalance: parseDecimal(result["available_balance"]),
		PendingLiens:     parseDecimal(result["pending_liens"]),
		UnsettledBalance: parseDecimal(result["unsettled_balance"]),
		HasLiens:         parseBool(result["has_liens"]),
	}

	if walletID, ok := result["wallet_id"].(float64); ok {
		id := int64(walletID)
		balance.WalletID = &id
	}

	if ref, ok := result["last_transaction_reference"].(string); ok && ref != "" {
		balance.LastTransactionReference = &ref
	}

	if jeID, ok := result["last_journal_entry_id"].(float64); ok {
		id := int64(jeID)
		balance.LastJournalEntryID = &id
	}

	return balance, nil
}

// placeCustomerLien uses the database function to place a lien.
func (s *Service) placeCustomerLien(ctx context.Context, customerID string, params PlaceLienParams) (*Lien, error) {
	query := `
		SELECT place_customer_wallet_lien($1, $2, $3, $4, $5, $6, $7, $8)
	`

	var jsonResult []byte
	err := s.db.QueryRowContext(ctx, query,
		customerID,
		params.Amount,
		params.Reason,
		params.Currency,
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
				return nil, ErrNotFound
			}
			return nil, errors.New(errMsg)
		}
		return nil, fmt.Errorf("failed to place lien")
	}

	// Retrieve the created lien
	lienRef := result["lien_reference"].(string)
	return s.getCustomerLienByRef(ctx, lienRef)
}

// releaseCustomerLien uses the database function to release a lien.
func (s *Service) releaseCustomerLien(ctx context.Context, lienReference, releasedBy string) error {
	query := `SELECT release_customer_wallet_lien($1, $2)`

	var jsonResult []byte
	err := s.db.QueryRowContext(ctx, query, lienReference, releasedBy).Scan(&jsonResult)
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
				return ErrLienNotFound
			}
			if strings.Contains(errMsg, "already released") {
				return ErrLienAlreadyReleased
			}
			return errors.New(errMsg)
		}
		return fmt.Errorf("failed to release lien")
	}

	return nil
}

// placeBusinessLien uses the database function to place a lien.
func (s *Service) placeBusinessLien(ctx context.Context, businessID string, params PlaceLienParams) (*Lien, error) {
	query := `
		SELECT place_business_wallet_lien($1, $2, $3, $4, $5, $6, $7, $8)
	`

	var jsonResult []byte
	err := s.db.QueryRowContext(ctx, query,
		businessID,
		params.Amount,
		params.Reason,
		params.Currency,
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
				return nil, ErrNotFound
			}
			return nil, errors.New(errMsg)
		}
		return nil, fmt.Errorf("failed to place lien")
	}

	// Retrieve the created lien
	lienRef := result["lien_reference"].(string)
	return s.getBusinessLienByRef(ctx, lienRef)
}

// releaseBusinessLien uses the database function to release a lien.
func (s *Service) releaseBusinessLien(ctx context.Context, lienReference, releasedBy string) error {
	query := `SELECT release_business_wallet_lien($1, $2)`

	var jsonResult []byte
	err := s.db.QueryRowContext(ctx, query, lienReference, releasedBy).Scan(&jsonResult)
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
				return ErrLienNotFound
			}
			if strings.Contains(errMsg, "already released") {
				return ErrLienAlreadyReleased
			}
			return errors.New(errMsg)
		}
		return fmt.Errorf("failed to release lien")
	}

	return nil
}

// getCustomerLienByRef retrieves a customer lien by reference.
func (s *Service) getCustomerLienByRef(ctx context.Context, lienReference string) (*Lien, error) {
	query := `
		SELECT id, customer_id, wallet_id, lien_reference, amount, country, currency,
			status, reason, description, placed_by, placed_at, released_by, released_at,
			expires_at, consumer_reference, metadata, created_at, updated_at
		FROM customer_wallet_lien
		WHERE lien_reference = $1
	`

	var l Lien
	err := s.db.QueryRowContext(ctx, query, lienReference).Scan(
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
		&l.Metadata,
		&l.CreatedAt,
		&l.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLienNotFound
		}
		return nil, err
	}

	return &l, nil
}

// getBusinessLienByRef retrieves a business lien by reference.
func (s *Service) getBusinessLienByRef(ctx context.Context, lienReference string) (*Lien, error) {
	query := `
		SELECT id, business_id, wallet_id, lien_reference, amount, country, currency,
			status, reason, description, placed_by, placed_at, released_by, released_at,
			expires_at, consumer_reference, metadata, created_at, updated_at
		FROM business_wallet_lien
		WHERE lien_reference = $1
	`

	var l Lien
	err := s.db.QueryRowContext(ctx, query, lienReference).Scan(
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
		&l.Metadata,
		&l.CreatedAt,
		&l.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLienNotFound
		}
		return nil, err
	}

	return &l, nil
}

// getCustomerLedger retrieves ledger entries for a customer wallet.
func (s *Service) getCustomerLedger(ctx context.Context, customerID, currency string, filter LedgerFilter) ([]LedgerEntry, int64, error) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	conditions = append(conditions, fmt.Sprintf("customer_id = $%d", argIndex))
	args = append(args, customerID)
	argIndex++

	conditions = append(conditions, fmt.Sprintf("currency = $%d", argIndex))
	args = append(args, currency)
	argIndex++

	if filter.TransactionType != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_type = $%d", argIndex))
		args = append(args, *filter.TransactionType)
		argIndex++
	}

	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_date >= $%d", argIndex))
		args = append(args, *filter.FromDate)
		argIndex++
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_date <= $%d", argIndex))
		args = append(args, *filter.ToDate)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := "SELECT COUNT(*) FROM customer_wallet_ledger " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, customer_wallet_id, customer_id, currency, transaction_date,
			transaction_type, debit_amount, credit_amount, balance_before, balance_after,
			country, exchange_rate, journal_entry_id, journal_entry_line_id,
			reference, narration, metadata, created_at
		FROM customer_wallet_ledger
		%s
		ORDER BY transaction_date DESC, id DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	entries := []LedgerEntry{}
	for rows.Next() {
		var e LedgerEntry
		var metadata []byte
		if err := rows.Scan(
			&e.ID,
			&e.WalletID,
			&e.OwnerID,
			&e.Currency,
			&e.TransactionDate,
			&e.TransactionType,
			&e.DebitAmount,
			&e.CreditAmount,
			&e.BalanceBefore,
			&e.BalanceAfter,
			&e.Country,
			&e.ExchangeRate,
			&e.JournalEntryID,
			&e.JournalLineID,
			&e.Reference,
			&e.Narration,
			&metadata,
			&e.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		if metadata != nil {
			e.Metadata = metadata
		}
		entries = append(entries, e)
	}

	return entries, total, rows.Err()
}

// getBusinessLedger retrieves ledger entries for a business wallet.
func (s *Service) getBusinessLedger(ctx context.Context, businessID, currency string, filter LedgerFilter) ([]LedgerEntry, int64, error) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	conditions = append(conditions, fmt.Sprintf("business_id = $%d", argIndex))
	args = append(args, businessID)
	argIndex++

	conditions = append(conditions, fmt.Sprintf("currency = $%d", argIndex))
	args = append(args, currency)
	argIndex++

	if filter.TransactionType != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_type = $%d", argIndex))
		args = append(args, *filter.TransactionType)
		argIndex++
	}

	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_date >= $%d", argIndex))
		args = append(args, *filter.FromDate)
		argIndex++
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_date <= $%d", argIndex))
		args = append(args, *filter.ToDate)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := "SELECT COUNT(*) FROM business_wallet_ledger " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, business_wallet_id, business_id, currency, transaction_date,
			transaction_type, debit_amount, credit_amount, balance_before, balance_after,
			country, exchange_rate, journal_entry_id, journal_entry_line_id,
			reference, narration, metadata, created_at
		FROM business_wallet_ledger
		%s
		ORDER BY transaction_date DESC, id DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	entries := []LedgerEntry{}
	for rows.Next() {
		var e LedgerEntry
		var metadata []byte
		if err := rows.Scan(
			&e.ID,
			&e.WalletID,
			&e.OwnerID,
			&e.Currency,
			&e.TransactionDate,
			&e.TransactionType,
			&e.DebitAmount,
			&e.CreditAmount,
			&e.BalanceBefore,
			&e.BalanceAfter,
			&e.Country,
			&e.ExchangeRate,
			&e.JournalEntryID,
			&e.JournalLineID,
			&e.Reference,
			&e.Narration,
			&metadata,
			&e.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		if metadata != nil {
			e.Metadata = metadata
		}
		entries = append(entries, e)
	}

	return entries, total, rows.Err()
}

// getCustomerLiens retrieves active liens for a customer wallet.
func (s *Service) getCustomerLiens(ctx context.Context, customerID, currency string) ([]Lien, error) {
	query := `
		SELECT l.id, l.customer_id, l.wallet_id, l.lien_reference, l.amount, l.country, l.currency,
			l.status, l.reason, l.description, l.placed_by, l.placed_at, l.released_by, l.released_at,
			l.expires_at, l.consumer_reference, l.metadata, l.created_at, l.updated_at
		FROM customer_wallet_lien l
		JOIN customer_wallet w ON l.wallet_id = w.id
		WHERE l.customer_id = $1 AND w.currency = $2 AND l.status = 'active'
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
			&l.Metadata,
			&l.CreatedAt,
			&l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		liens = append(liens, l)
	}

	return liens, rows.Err()
}

// getBusinessLiens retrieves active liens for a business wallet.
func (s *Service) getBusinessLiens(ctx context.Context, businessID, currency string) ([]Lien, error) {
	query := `
		SELECT l.id, l.business_id, l.wallet_id, l.lien_reference, l.amount, l.country, l.currency,
			l.status, l.reason, l.description, l.placed_by, l.placed_at, l.released_by, l.released_at,
			l.expires_at, l.consumer_reference, l.metadata, l.created_at, l.updated_at
		FROM business_wallet_lien l
		JOIN business_wallet w ON l.wallet_id = w.id
		WHERE l.business_id = $1 AND w.currency = $2 AND l.status = 'active'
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
			&l.Metadata,
			&l.CreatedAt,
			&l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		liens = append(liens, l)
	}

	return liens, rows.Err()
}

// updateCustomerWalletStatus updates a customer wallet status.
func (s *Service) updateCustomerWalletStatus(ctx context.Context, customerID, currency string, status WalletStatus) error {
	query := `
		UPDATE customer_wallet
		SET status = $3, updated_at = NOW()
		WHERE customer_id = $1 AND currency = $2
	`

	result, err := s.db.ExecContext(ctx, query, customerID, currency, status)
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

// updateBusinessWalletStatus updates a business wallet status.
func (s *Service) updateBusinessWalletStatus(ctx context.Context, businessID, currency string, status WalletStatus) error {
	query := `
		UPDATE business_wallet
		SET status = $3, updated_at = NOW()
		WHERE business_id = $1 AND currency = $2
	`

	result, err := s.db.ExecContext(ctx, query, businessID, currency, status)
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

// listAllLedgerEntries retrieves all wallet ledger entries across customers and businesses.
func (s *Service) listAllLedgerEntries(ctx context.Context, filter GlobalLedgerFilter) ([]LedgerEntry, int64, error) {
	// Build the combined query from both customer and business wallet ledgers
	var conditions []string
	var args []any
	argIndex := 1

	if filter.OwnerType != nil {
		// If owner type is specified, we'll query only that table
	}
	if filter.OwnerID != nil {
		conditions = append(conditions, fmt.Sprintf("owner_id = $%d", argIndex))
		args = append(args, *filter.OwnerID)
		argIndex++
	}
	if filter.Currency != nil {
		conditions = append(conditions, fmt.Sprintf("currency = $%d", argIndex))
		args = append(args, *filter.Currency)
		argIndex++
	}
	if filter.TransactionType != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_type = $%d", argIndex))
		args = append(args, *filter.TransactionType)
		argIndex++
	}
	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_date >= $%d", argIndex))
		args = append(args, *filter.FromDate)
		argIndex++
	}
	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_date <= $%d", argIndex))
		args = append(args, *filter.ToDate)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Combined query from both tables with UNION ALL
	combinedWhere := whereClause
	if filter.OwnerID != nil {
		combinedWhere = strings.ReplaceAll(combinedWhere, "owner_id", "customer_id")
	}

	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM (
			SELECT id FROM customer_wallet_ledger %s
			UNION ALL
			SELECT id FROM business_wallet_ledger %s
		) combined
	`, combinedWhere, strings.ReplaceAll(combinedWhere, "customer_id", "business_id"))

	var total int64
	countArgs := make([]any, len(args))
	copy(countArgs, args)
	if filter.OwnerID != nil {
		countArgs = append(countArgs, *filter.OwnerID) // For business table
		if filter.Currency != nil {
			countArgs = append(countArgs, *filter.Currency)
		}
		if filter.TransactionType != nil {
			countArgs = append(countArgs, *filter.TransactionType)
		}
		if filter.FromDate != nil {
			countArgs = append(countArgs, *filter.FromDate)
		}
		if filter.ToDate != nil {
			countArgs = append(countArgs, *filter.ToDate)
		}
	} else {
		countArgs = append(countArgs, args...) // Duplicate args for business table
	}

	if err := s.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Data query with UNION ALL - we need to normalize the columns
	query := fmt.Sprintf(`
		SELECT * FROM (
			SELECT
				id, wallet_id, customer_id as owner_id, currency, transaction_date,
				transaction_type, debit_amount, credit_amount, balance_before,
				balance_after, country, exchange_rate, journal_entry_id,
				journal_entry_line_id, reference, narration, metadata, created_at,
				'customer' as owner_type
			FROM customer_wallet_ledger
			%s
			UNION ALL
			SELECT
				id, wallet_id, business_id as owner_id, currency, transaction_date,
				transaction_type, debit_amount, credit_amount, balance_before,
				balance_after, country, exchange_rate, journal_entry_id,
				journal_entry_line_id, reference, narration, metadata, created_at,
				'business' as owner_type
			FROM business_wallet_ledger
			%s
		) combined
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, combinedWhere, strings.ReplaceAll(combinedWhere, "customer_id", "business_id"), argIndex, argIndex+1)

	dataArgs := make([]any, len(args))
	copy(dataArgs, args)
	if filter.OwnerID != nil {
		dataArgs = append(dataArgs, *filter.OwnerID) // For business table
		if filter.Currency != nil {
			dataArgs = append(dataArgs, *filter.Currency)
		}
		if filter.TransactionType != nil {
			dataArgs = append(dataArgs, *filter.TransactionType)
		}
		if filter.FromDate != nil {
			dataArgs = append(dataArgs, *filter.FromDate)
		}
		if filter.ToDate != nil {
			dataArgs = append(dataArgs, *filter.ToDate)
		}
	} else {
		dataArgs = append(dataArgs, args...) // Duplicate args for business table
	}
	dataArgs = append(dataArgs, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, dataArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	entries := []LedgerEntry{}
	for rows.Next() {
		var e LedgerEntry
		var exchangeRate sql.NullString
		var narration sql.NullString
		var metadata []byte
		var ownerType string

		err := rows.Scan(
			&e.ID, &e.WalletID, &e.OwnerID, &e.Currency, &e.TransactionDate,
			&e.TransactionType, &e.DebitAmount, &e.CreditAmount, &e.BalanceBefore,
			&e.BalanceAfter, &e.Country, &exchangeRate, &e.JournalEntryID,
			&e.JournalLineID, &e.Reference, &narration, &metadata, &e.CreatedAt,
			&ownerType,
		)
		if err != nil {
			return nil, 0, err
		}

		if exchangeRate.Valid {
			rate, _ := decimal.NewFromString(exchangeRate.String)
			e.ExchangeRate = &rate
		}
		if narration.Valid {
			e.Narration = &narration.String
		}
		if metadata != nil {
			e.Metadata = metadata
		}

		entries = append(entries, e)
	}

	return entries, total, rows.Err()
}

// listAllWallets lists all wallets across customers and businesses.
func (s *Service) listAllWallets(ctx context.Context, filter WalletFilter) ([]WalletDetail, int64, error) {
	var wallets []WalletDetail
	var total int64

	customerWallets, customerTotal, err := s.listWalletsFromTable(ctx, "customer_wallet", "customer_id", WalletTypeCustomer, filter)
	if err != nil {
		return nil, 0, err
	}

	businessWallets, businessTotal, err := s.listWalletsFromTable(ctx, "business_wallet", "business_id", WalletTypeBusiness, filter)
	if err != nil {
		return nil, 0, err
	}

	if filter.OwnerType != nil {
		switch *filter.OwnerType {
		case WalletTypeCustomer:
			return customerWallets, customerTotal, nil
		case WalletTypeBusiness:
			return businessWallets, businessTotal, nil
		}
	}

	wallets = append(customerWallets, businessWallets...)
	total = customerTotal + businessTotal

	sort.Slice(wallets, func(i, j int) bool {
		return wallets[i].CreatedAt.After(wallets[j].CreatedAt)
	})

	offset := filter.Offset()
	limit := filter.Limit()
	if offset >= len(wallets) {
		return []WalletDetail{}, total, nil
	}
	end := offset + limit
	if end > len(wallets) {
		end = len(wallets)
	}

	return wallets[offset:end], total, nil
}

// listWalletsFromTable lists wallets from a specific table.
func (s *Service) listWalletsFromTable(ctx context.Context, table, ownerCol string, ownerType WalletType, filter WalletFilter) ([]WalletDetail, int64, error) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	if filter.OwnerID != nil {
		conditions = append(conditions, fmt.Sprintf("%s = $%d", ownerCol, argIndex))
		args = append(args, *filter.OwnerID)
		argIndex++
	}
	if filter.Currency != nil {
		conditions = append(conditions, fmt.Sprintf("currency = $%d", argIndex))
		args = append(args, *filter.Currency)
		argIndex++
	}
	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s %s", table, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []WalletDetail{}, 0, nil
	}

	query := fmt.Sprintf(`
		SELECT id, %s, currency, status, created_at, updated_at
		FROM %s
		%s
		ORDER BY created_at DESC
	`, ownerCol, table, whereClause)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	wallets := []WalletDetail{}
	for rows.Next() {
		var w WalletDetail
		if err := rows.Scan(&w.ID, &w.OwnerID, &w.Currency, &w.Status, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, 0, err
		}
		w.OwnerType = ownerType

		// Get balance
		var balance *WalletBalance
		if ownerType == WalletTypeCustomer {
			balance, _ = s.getCustomerWalletBalances(ctx, w.OwnerID, w.Currency)
		} else {
			balance, _ = s.getBusinessWalletBalances(ctx, w.OwnerID, w.Currency)
		}
		if balance != nil {
			w.Balance = *balance
		}

		// Get lien count
		lienTable := "customer_wallet_lien"
		if ownerType == WalletTypeBusiness {
			lienTable = "business_wallet_lien"
		}
		_ = s.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE wallet_id = $1 AND status = 'active'", lienTable), w.ID).Scan(&w.LienCount)

		wallets = append(wallets, w)
	}

	return wallets, total, rows.Err()
}

// getWalletByID retrieves a wallet by ID with full details.
func (s *Service) getWalletByID(ctx context.Context, id int64) (*WalletDetail, error) {
	// Try customer wallet first
	query := `SELECT id, customer_id, currency, status, created_at, updated_at FROM customer_wallet WHERE id = $1`
	var w WalletDetail
	err := s.db.QueryRowContext(ctx, query, id).Scan(&w.ID, &w.OwnerID, &w.Currency, &w.Status, &w.CreatedAt, &w.UpdatedAt)
	if err == nil {
		w.OwnerType = WalletTypeCustomer
		balance, _ := s.getCustomerWalletBalances(ctx, w.OwnerID, w.Currency)
		if balance != nil {
			w.Balance = *balance
		}
		_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM customer_wallet_lien WHERE wallet_id = $1 AND status = 'active'`, id).Scan(&w.LienCount)
		_ = s.db.QueryRowContext(ctx, `SELECT MAX(created_at) FROM customer_wallet_ledger WHERE wallet_id = $1`, id).Scan(&w.LastActivity)
		return &w, nil
	}

	// Try business wallet
	query = `SELECT id, business_id, currency, status, created_at, updated_at FROM business_wallet WHERE id = $1`
	err = s.db.QueryRowContext(ctx, query, id).Scan(&w.ID, &w.OwnerID, &w.Currency, &w.Status, &w.CreatedAt, &w.UpdatedAt)
	if err == nil {
		w.OwnerType = WalletTypeBusiness
		balance, _ := s.getBusinessWalletBalances(ctx, w.OwnerID, w.Currency)
		if balance != nil {
			w.Balance = *balance
		}
		_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM business_wallet_lien WHERE wallet_id = $1 AND status = 'active'`, id).Scan(&w.LienCount)
		_ = s.db.QueryRowContext(ctx, `SELECT MAX(created_at) FROM business_wallet_ledger WHERE wallet_id = $1`, id).Scan(&w.LastActivity)
		return &w, nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return nil, err
}

// getWalletTransactionsByID retrieves transactions for a wallet by ID.
func (s *Service) getWalletTransactionsByID(ctx context.Context, walletID int64, ownerType WalletType, filter TransactionFilter) ([]LedgerEntry, int64, error) {
	var table, ownerIDCol string
	if ownerType == WalletTypeCustomer {
		table = "customer_wallet_ledger"
		ownerIDCol = "customer_id"
	} else {
		table = "business_wallet_ledger"
		ownerIDCol = "business_id"
	}

	var conditions []string
	args := []interface{}{walletID}
	argIndex := 2

	conditions = append(conditions, "wallet_id = $1")

	if filter.TransactionType != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_type = $%d", argIndex))
		args = append(args, *filter.TransactionType)
		argIndex++
	}
	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_date >= $%d", argIndex))
		args = append(args, *filter.FromDate)
		argIndex++
	}
	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_date <= $%d", argIndex))
		args = append(args, *filter.ToDate)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s %s", table, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT id, wallet_id, %s, currency, transaction_date, transaction_type,
			debit_amount, credit_amount, balance_before, balance_after,
			country, exchange_rate, journal_entry_id, journal_entry_line_id,
			reference, narration, metadata, created_at
		FROM %s
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, ownerIDCol, table, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	entries := []LedgerEntry{}
	for rows.Next() {
		var e LedgerEntry
		var exchangeRate sql.NullString
		var narration sql.NullString
		var metadata []byte

		err := rows.Scan(
			&e.ID, &e.WalletID, &e.OwnerID, &e.Currency, &e.TransactionDate, &e.TransactionType,
			&e.DebitAmount, &e.CreditAmount, &e.BalanceBefore, &e.BalanceAfter,
			&e.Country, &exchangeRate, &e.JournalEntryID, &e.JournalLineID,
			&e.Reference, &narration, &metadata, &e.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		if exchangeRate.Valid {
			rate, _ := decimal.NewFromString(exchangeRate.String)
			e.ExchangeRate = &rate
		}
		if narration.Valid {
			e.Narration = &narration.String
		}
		if metadata != nil {
			e.Metadata = metadata
		}
		entries = append(entries, e)
	}

	return entries, total, rows.Err()
}

// Helper functions

func parseDecimal(v interface{}) decimal.Decimal {
	switch val := v.(type) {
	case float64:
		return decimal.NewFromFloat(val)
	case string:
		d, _ := decimal.NewFromString(val)
		return d
	case nil:
		return decimal.Zero
	default:
		return decimal.Zero
	}
}

func parseBool(v interface{}) bool {
	if val, ok := v.(bool); ok {
		return val
	}
	return false
}
