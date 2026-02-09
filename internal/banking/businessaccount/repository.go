package businessaccount

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Service) createBusinessAccount(ctx context.Context, params CreateParams) error {
	query := `
		INSERT INTO business_account (
			business_id, email, country, kyb_level, account_number, phone_number,
			name, address, location, category
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := s.db.ExecContext(ctx, query,
		params.BusinessID,
		params.Email,
		params.Country,
		params.KYBLevel,
		params.AccountNumber,
		params.PhoneNumber,
		params.Name,
		params.Address,
		params.Location,
		params.Category,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.ConstraintName == "business_account_business_id_key" {
			return ErrAlreadyExists
		}
		return fmt.Errorf("insert business account: %w", err)
	}
	return nil
}
