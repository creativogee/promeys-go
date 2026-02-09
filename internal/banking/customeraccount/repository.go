package customeraccount

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"
)

func (s *Service) getByCustomerID(ctx context.Context, customerID string) (*CustomerAccount, error) {
	query := `
		SELECT id, customer_id, kyc_level, account_number, country
		FROM customer_account
		WHERE customer_id = $1
	`

	var ca CustomerAccount
	err := s.db.QueryRowContext(ctx, query, customerID).Scan(
		&ca.ID,
		&ca.CustomerID,
		&ca.KYCLevel,
		&ca.AccountNumber,
		&ca.Country,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get customer account: %w", err)
	}

	return &ca, nil
}

func (s *Service) getEffectiveBalance(ctx context.Context, customerID, currency string) (decimal.Decimal, error) {
	query := `SELECT get_effective_balance_for_limits($1, $2)`

	var balance decimal.Decimal
	err := s.db.QueryRowContext(ctx, query, customerID, currency).Scan(&balance)
	if err != nil {
		return decimal.Zero, fmt.Errorf("get effective balance: %w", err)
	}

	return balance, nil
}

func (s *Service) checkDepositLimit(ctx context.Context, customerID string, kycLevel int, amount, balance decimal.Decimal) (*LimitResult, error) {
	query := `
		SELECT allowed, reason
		FROM check_transaction_limit($1, NULL, $2, 'deposit', $3, $4, CURRENT_DATE)
	`

	var result LimitResult
	var reason sql.NullString

	err := s.db.QueryRowContext(ctx, query,
		customerID,
		kycLevel,
		amount,
		balance,
	).Scan(&result.Allowed, &reason)
	if err != nil {
		return nil, fmt.Errorf("check deposit limit: %w", err)
	}

	if reason.Valid {
		result.Reason = &reason.String
	}

	return &result, nil
}

func (s *Service) updateKYCLevel(ctx context.Context, customerID string, kycLevel int) error {
	query := `UPDATE customer_account SET kyc_level = $1 WHERE customer_id = $2`

	_, err := s.db.ExecContext(ctx, query, kycLevel, customerID)
	if err != nil {
		return fmt.Errorf("update kyc level: %w", err)
	}

	return nil
}

func (s *Service) createCustomerAccount(ctx context.Context, params CreateParams) error {
	query := `
		INSERT INTO customer_account (
			customer_id, email, country, kyc_level, account_number, phone_number,
			first_name, last_name
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := s.db.ExecContext(ctx, query,
		params.CustomerID,
		params.Email,
		params.Country,
		params.KYCLevel,
		params.AccountNumber,
		params.PhoneNumber,
		params.FirstName,
		params.LastName,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.ConstraintName == "customer_account_customer_id_key" {
			return ErrAlreadyExists
		}
		return fmt.Errorf("insert customer account: %w", err)
	}
	return nil
}
