package sponsor

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/shopspring/decimal"
)

// --- Sponsor Repository Methods ---

func (s *Service) createSponsor(ctx context.Context, params CreateSponsorParams) (*Sponsor, error) {
	var capabilitiesJSON []byte
	if params.Capabilities != nil {
		var err error
		capabilitiesJSON, err = json.Marshal(params.Capabilities)
		if err != nil {
			return nil, fmt.Errorf("marshal capabilities: %w", err)
		}
	}

	query := `
		INSERT INTO sponsor (
			code, name, swift_code, country, contact_person, contact_email,
			contact_phone, api_base_url, credentials_ref, capabilities, is_active
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, true)
		RETURNING id, code, name, swift_code, country, contact_person, contact_email,
			contact_phone, api_base_url, credentials_ref, capabilities, is_active,
			created_at, updated_at
	`

	var sponsor Sponsor
	var swiftCode, contactPerson, contactEmail, contactPhone, credentialsRef sql.NullString
	var capabilities []byte

	err := s.db.QueryRowContext(ctx, query,
		params.Code,
		params.Name,
		params.SwiftCode,
		params.Country,
		params.ContactPerson,
		params.ContactEmail,
		params.ContactPhone,
		params.APIBaseURL,
		params.CredentialsRef,
		capabilitiesJSON,
	).Scan(
		&sponsor.ID,
		&sponsor.Code,
		&sponsor.Name,
		&swiftCode,
		&sponsor.Country,
		&contactPerson,
		&contactEmail,
		&contactPhone,
		&sponsor.APIBaseURL,
		&credentialsRef,
		&capabilities,
		&sponsor.IsActive,
		&sponsor.CreatedAt,
		&sponsor.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateSponsorCode
		}
		return nil, err
	}

	if swiftCode.Valid {
		sponsor.SwiftCode = &swiftCode.String
	}
	if contactPerson.Valid {
		sponsor.ContactPerson = &contactPerson.String
	}
	if contactEmail.Valid {
		sponsor.ContactEmail = &contactEmail.String
	}
	if contactPhone.Valid {
		sponsor.ContactPhone = &contactPhone.String
	}
	if credentialsRef.Valid {
		sponsor.CredentialsRef = &credentialsRef.String
	}
	sponsor.Capabilities = capabilities

	return &sponsor, nil
}

func (s *Service) getSponsor(ctx context.Context, id int64) (*Sponsor, error) {
	query := `
		SELECT id, code, name, swift_code, country, contact_person, contact_email,
			contact_phone, api_base_url, credentials_ref, capabilities, is_active,
			created_at, updated_at
		FROM sponsor
		WHERE id = $1
	`

	var sponsor Sponsor
	var swiftCode, contactPerson, contactEmail, contactPhone, credentialsRef sql.NullString
	var capabilities []byte

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&sponsor.ID,
		&sponsor.Code,
		&sponsor.Name,
		&swiftCode,
		&sponsor.Country,
		&contactPerson,
		&contactEmail,
		&contactPhone,
		&sponsor.APIBaseURL,
		&credentialsRef,
		&capabilities,
		&sponsor.IsActive,
		&sponsor.CreatedAt,
		&sponsor.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSponsorNotFound
		}
		return nil, err
	}

	if swiftCode.Valid {
		sponsor.SwiftCode = &swiftCode.String
	}
	if contactPerson.Valid {
		sponsor.ContactPerson = &contactPerson.String
	}
	if contactEmail.Valid {
		sponsor.ContactEmail = &contactEmail.String
	}
	if contactPhone.Valid {
		sponsor.ContactPhone = &contactPhone.String
	}
	if credentialsRef.Valid {
		sponsor.CredentialsRef = &credentialsRef.String
	}
	sponsor.Capabilities = capabilities

	return &sponsor, nil
}

func (s *Service) getSponsorByCode(ctx context.Context, code string) (*Sponsor, error) {
	query := `
		SELECT id, code, name, swift_code, country, contact_person, contact_email,
			contact_phone, api_base_url, credentials_ref, capabilities, is_active,
			created_at, updated_at
		FROM sponsor
		WHERE code = $1
	`

	var sponsor Sponsor
	var swiftCode, contactPerson, contactEmail, contactPhone, credentialsRef sql.NullString
	var capabilities []byte

	err := s.db.QueryRowContext(ctx, query, code).Scan(
		&sponsor.ID,
		&sponsor.Code,
		&sponsor.Name,
		&swiftCode,
		&sponsor.Country,
		&contactPerson,
		&contactEmail,
		&contactPhone,
		&sponsor.APIBaseURL,
		&credentialsRef,
		&capabilities,
		&sponsor.IsActive,
		&sponsor.CreatedAt,
		&sponsor.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSponsorNotFound
		}
		return nil, err
	}

	if swiftCode.Valid {
		sponsor.SwiftCode = &swiftCode.String
	}
	if contactPerson.Valid {
		sponsor.ContactPerson = &contactPerson.String
	}
	if contactEmail.Valid {
		sponsor.ContactEmail = &contactEmail.String
	}
	if contactPhone.Valid {
		sponsor.ContactPhone = &contactPhone.String
	}
	if credentialsRef.Valid {
		sponsor.CredentialsRef = &credentialsRef.String
	}
	sponsor.Capabilities = capabilities

	return &sponsor, nil
}

func (s *Service) listSponsors(ctx context.Context, filter SponsorFilter) ([]Sponsor, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	if filter.Country != nil {
		conditions = append(conditions, fmt.Sprintf("country = $%d", argIndex))
		args = append(args, *filter.Country)
		argIndex++
	}
	if filter.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", argIndex))
		args = append(args, *filter.IsActive)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count query
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM sponsor %s`, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Data query
	query := fmt.Sprintf(`
		SELECT id, code, name, swift_code, country, contact_person, contact_email,
			contact_phone, api_base_url, credentials_ref, capabilities, is_active,
			created_at, updated_at
		FROM sponsor
		%s
		ORDER BY name ASC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	sponsors := []Sponsor{}
	for rows.Next() {
		var sponsor Sponsor
		var swiftCode, contactPerson, contactEmail, contactPhone, credentialsRef sql.NullString
		var capabilities []byte

		err := rows.Scan(
			&sponsor.ID,
			&sponsor.Code,
			&sponsor.Name,
			&swiftCode,
			&sponsor.Country,
			&contactPerson,
			&contactEmail,
			&contactPhone,
			&sponsor.APIBaseURL,
			&credentialsRef,
			&capabilities,
			&sponsor.IsActive,
			&sponsor.CreatedAt,
			&sponsor.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if swiftCode.Valid {
			sponsor.SwiftCode = &swiftCode.String
		}
		if contactPerson.Valid {
			sponsor.ContactPerson = &contactPerson.String
		}
		if contactEmail.Valid {
			sponsor.ContactEmail = &contactEmail.String
		}
		if contactPhone.Valid {
			sponsor.ContactPhone = &contactPhone.String
		}
		if credentialsRef.Valid {
			sponsor.CredentialsRef = &credentialsRef.String
		}
		sponsor.Capabilities = capabilities

		sponsors = append(sponsors, sponsor)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return sponsors, total, nil
}

func (s *Service) updateSponsor(ctx context.Context, id int64, params UpdateSponsorParams) (*Sponsor, error) {
	var setClauses []string
	var args []any
	argIndex := 1

	if params.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, *params.Name)
		argIndex++
	}
	if params.SwiftCode != nil {
		setClauses = append(setClauses, fmt.Sprintf("swift_code = $%d", argIndex))
		args = append(args, *params.SwiftCode)
		argIndex++
	}
	if params.ContactPerson != nil {
		setClauses = append(setClauses, fmt.Sprintf("contact_person = $%d", argIndex))
		args = append(args, *params.ContactPerson)
		argIndex++
	}
	if params.ContactEmail != nil {
		setClauses = append(setClauses, fmt.Sprintf("contact_email = $%d", argIndex))
		args = append(args, *params.ContactEmail)
		argIndex++
	}
	if params.ContactPhone != nil {
		setClauses = append(setClauses, fmt.Sprintf("contact_phone = $%d", argIndex))
		args = append(args, *params.ContactPhone)
		argIndex++
	}
	if params.APIBaseURL != nil {
		setClauses = append(setClauses, fmt.Sprintf("api_base_url = $%d", argIndex))
		args = append(args, *params.APIBaseURL)
		argIndex++
	}
	if params.CredentialsRef != nil {
		setClauses = append(setClauses, fmt.Sprintf("credentials_ref = $%d", argIndex))
		args = append(args, *params.CredentialsRef)
		argIndex++
	}
	if params.Capabilities != nil {
		capabilitiesJSON, err := json.Marshal(params.Capabilities)
		if err != nil {
			return nil, fmt.Errorf("marshal capabilities: %w", err)
		}
		setClauses = append(setClauses, fmt.Sprintf("capabilities = $%d", argIndex))
		args = append(args, capabilitiesJSON)
		argIndex++
	}

	if len(setClauses) == 0 {
		return s.getSponsor(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE sponsor
		SET %s
		WHERE id = $%d
		RETURNING id, code, name, swift_code, country, contact_person, contact_email,
			contact_phone, api_base_url, credentials_ref, capabilities, is_active,
			created_at, updated_at
	`, strings.Join(setClauses, ", "), argIndex)

	var sponsor Sponsor
	var swiftCode, contactPerson, contactEmail, contactPhone, credentialsRef sql.NullString
	var capabilities []byte

	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&sponsor.ID,
		&sponsor.Code,
		&sponsor.Name,
		&swiftCode,
		&sponsor.Country,
		&contactPerson,
		&contactEmail,
		&contactPhone,
		&sponsor.APIBaseURL,
		&credentialsRef,
		&capabilities,
		&sponsor.IsActive,
		&sponsor.CreatedAt,
		&sponsor.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSponsorNotFound
		}
		return nil, err
	}

	if swiftCode.Valid {
		sponsor.SwiftCode = &swiftCode.String
	}
	if contactPerson.Valid {
		sponsor.ContactPerson = &contactPerson.String
	}
	if contactEmail.Valid {
		sponsor.ContactEmail = &contactEmail.String
	}
	if contactPhone.Valid {
		sponsor.ContactPhone = &contactPhone.String
	}
	if credentialsRef.Valid {
		sponsor.CredentialsRef = &credentialsRef.String
	}
	sponsor.Capabilities = capabilities

	return &sponsor, nil
}

func (s *Service) setSponsorActive(ctx context.Context, id int64, active bool) error {
	query := `UPDATE sponsor SET is_active = $1, updated_at = NOW() WHERE id = $2`
	result, err := s.db.ExecContext(ctx, query, active, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrSponsorNotFound
	}

	return nil
}

// --- Nostro Account Repository Methods ---

func (s *Service) createNostroAccount(ctx context.Context, params CreateNostroAccountParams) (*NostroAccount, error) {
	query := `
		INSERT INTO sponsor_nostro_account (
			sponsor_id, sponsor_account_code, account_number, name, type,
			currency, current_balance, available_balance, reconciliation_status,
			is_primary, description, is_active
		) VALUES ($1, $2, $3, $4, $5, $6, 0, 0, 'pending', false, $7, true)
		RETURNING id, sponsor_id, sponsor_account_code, account_number, name, type,
			currency, current_balance, available_balance, last_statement_date,
			reconciliation_status, last_reconciled_at, is_primary, description,
			is_active, created_at, updated_at
	`

	var account NostroAccount
	var lastStatementDate, lastReconciledAt sql.NullTime
	var description sql.NullString

	err := s.db.QueryRowContext(ctx, query,
		params.SponsorID,
		params.SponsorAccountCode,
		params.AccountNumber,
		params.Name,
		params.Type,
		params.Currency,
		params.Description,
	).Scan(
		&account.ID,
		&account.SponsorID,
		&account.SponsorAccountCode,
		&account.AccountNumber,
		&account.Name,
		&account.Type,
		&account.Currency,
		&account.CurrentBalance,
		&account.AvailableBalance,
		&lastStatementDate,
		&account.ReconciliationStatus,
		&lastReconciledAt,
		&account.IsPrimary,
		&description,
		&account.IsActive,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateNostroAccount
		}
		return nil, err
	}

	if lastStatementDate.Valid {
		account.LastStatementDate = &lastStatementDate.Time
	}
	if lastReconciledAt.Valid {
		account.LastReconciledAt = &lastReconciledAt.Time
	}
	if description.Valid {
		account.Description = &description.String
	}

	return &account, nil
}

func (s *Service) getNostroAccount(ctx context.Context, id int64) (*NostroAccount, error) {
	query := `
		SELECT id, sponsor_id, sponsor_account_code, account_number, name, type,
			currency, current_balance, available_balance, last_statement_date,
			reconciliation_status, last_reconciled_at, is_primary, description,
			is_active, created_at, updated_at
		FROM sponsor_nostro_account
		WHERE id = $1
	`

	var account NostroAccount
	var lastStatementDate, lastReconciledAt sql.NullTime
	var description sql.NullString

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&account.ID,
		&account.SponsorID,
		&account.SponsorAccountCode,
		&account.AccountNumber,
		&account.Name,
		&account.Type,
		&account.Currency,
		&account.CurrentBalance,
		&account.AvailableBalance,
		&lastStatementDate,
		&account.ReconciliationStatus,
		&lastReconciledAt,
		&account.IsPrimary,
		&description,
		&account.IsActive,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNostroAccountNotFound
		}
		return nil, err
	}

	if lastStatementDate.Valid {
		account.LastStatementDate = &lastStatementDate.Time
	}
	if lastReconciledAt.Valid {
		account.LastReconciledAt = &lastReconciledAt.Time
	}
	if description.Valid {
		account.Description = &description.String
	}

	return &account, nil
}

func (s *Service) getPrimaryNostroAccount(ctx context.Context, sponsorID int64, currency string) (*NostroAccount, error) {
	query := `
		SELECT id, sponsor_id, sponsor_account_code, account_number, name, type,
			currency, current_balance, available_balance, last_statement_date,
			reconciliation_status, last_reconciled_at, is_primary, description,
			is_active, created_at, updated_at
		FROM sponsor_nostro_account
		WHERE sponsor_id = $1 AND currency = $2 AND is_primary = true AND is_active = true
	`

	var account NostroAccount
	var lastStatementDate, lastReconciledAt sql.NullTime
	var description sql.NullString

	err := s.db.QueryRowContext(ctx, query, sponsorID, currency).Scan(
		&account.ID,
		&account.SponsorID,
		&account.SponsorAccountCode,
		&account.AccountNumber,
		&account.Name,
		&account.Type,
		&account.Currency,
		&account.CurrentBalance,
		&account.AvailableBalance,
		&lastStatementDate,
		&account.ReconciliationStatus,
		&lastReconciledAt,
		&account.IsPrimary,
		&description,
		&account.IsActive,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNostroAccountNotFound
		}
		return nil, err
	}

	if lastStatementDate.Valid {
		account.LastStatementDate = &lastStatementDate.Time
	}
	if lastReconciledAt.Valid {
		account.LastReconciledAt = &lastReconciledAt.Time
	}
	if description.Valid {
		account.Description = &description.String
	}

	return &account, nil
}

func (s *Service) listNostroAccounts(ctx context.Context, sponsorID int64) ([]NostroAccount, error) {
	query := `
		SELECT id, sponsor_id, sponsor_account_code, account_number, name, type,
			currency, current_balance, available_balance, last_statement_date,
			reconciliation_status, last_reconciled_at, is_primary, description,
			is_active, created_at, updated_at
		FROM sponsor_nostro_account
		WHERE sponsor_id = $1
		ORDER BY is_primary DESC, currency ASC
	`

	rows, err := s.db.QueryContext(ctx, query, sponsorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	accounts := []NostroAccount{}
	for rows.Next() {
		var account NostroAccount
		var lastStatementDate, lastReconciledAt sql.NullTime
		var description sql.NullString

		err := rows.Scan(
			&account.ID,
			&account.SponsorID,
			&account.SponsorAccountCode,
			&account.AccountNumber,
			&account.Name,
			&account.Type,
			&account.Currency,
			&account.CurrentBalance,
			&account.AvailableBalance,
			&lastStatementDate,
			&account.ReconciliationStatus,
			&lastReconciledAt,
			&account.IsPrimary,
			&description,
			&account.IsActive,
			&account.CreatedAt,
			&account.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if lastStatementDate.Valid {
			account.LastStatementDate = &lastStatementDate.Time
		}
		if lastReconciledAt.Valid {
			account.LastReconciledAt = &lastReconciledAt.Time
		}
		if description.Valid {
			account.Description = &description.String
		}

		accounts = append(accounts, account)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return accounts, nil
}

func (s *Service) updateNostroAccount(ctx context.Context, id int64, params UpdateNostroAccountParams) (*NostroAccount, error) {
	var setClauses []string
	var args []any
	argIndex := 1

	if params.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, *params.Name)
		argIndex++
	}
	if params.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIndex))
		args = append(args, *params.Description)
		argIndex++
	}

	if len(setClauses) == 0 {
		return s.getNostroAccount(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE sponsor_nostro_account
		SET %s
		WHERE id = $%d
		RETURNING id, sponsor_id, sponsor_account_code, account_number, name, type,
			currency, current_balance, available_balance, last_statement_date,
			reconciliation_status, last_reconciled_at, is_primary, description,
			is_active, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIndex)

	var account NostroAccount
	var lastStatementDate, lastReconciledAt sql.NullTime
	var description sql.NullString

	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&account.ID,
		&account.SponsorID,
		&account.SponsorAccountCode,
		&account.AccountNumber,
		&account.Name,
		&account.Type,
		&account.Currency,
		&account.CurrentBalance,
		&account.AvailableBalance,
		&lastStatementDate,
		&account.ReconciliationStatus,
		&lastReconciledAt,
		&account.IsPrimary,
		&description,
		&account.IsActive,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNostroAccountNotFound
		}
		return nil, err
	}

	if lastStatementDate.Valid {
		account.LastStatementDate = &lastStatementDate.Time
	}
	if lastReconciledAt.Valid {
		account.LastReconciledAt = &lastReconciledAt.Time
	}
	if description.Valid {
		account.Description = &description.String
	}

	return &account, nil
}

func (s *Service) setPrimaryNostroAccount(ctx context.Context, sponsorID int64, currency string, id int64) error {
	// Unset current primary
	_, err := s.db.ExecContext(ctx,
		`UPDATE sponsor_nostro_account SET is_primary = false, updated_at = NOW()
		 WHERE sponsor_id = $1 AND currency = $2 AND is_primary = true`,
		sponsorID, currency,
	)
	if err != nil {
		return err
	}

	// Set new primary
	result, err := s.db.ExecContext(ctx,
		`UPDATE sponsor_nostro_account SET is_primary = true, updated_at = NOW() WHERE id = $1`,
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
		return ErrNostroAccountNotFound
	}

	return nil
}

func (s *Service) setNostroAccountActive(ctx context.Context, id int64, active bool) error {
	query := `UPDATE sponsor_nostro_account SET is_active = $1, updated_at = NOW() WHERE id = $2`
	result, err := s.db.ExecContext(ctx, query, active, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrNostroAccountNotFound
	}

	return nil
}

// --- Instruction Repository Methods ---

func (s *Service) createInstruction(ctx context.Context, params CreateInstructionParams) (*Instruction, error) {
	instructionID := idgen.New()
	instructionReference := fmt.Sprintf("INS-%s", idgen.New())

	var metadataJSON []byte
	if params.Metadata != nil {
		var err error
		metadataJSON, err = json.Marshal(params.Metadata)
		if err != nil {
			return nil, fmt.Errorf("marshal metadata: %w", err)
		}
	}

	query := `
		INSERT INTO sponsor_instruction (
			instruction_id, instruction_reference, reference, token_id,
			instruction_type, sponsor_id, sponsor_nostro_account_id, channel,
			scheme, amount, currency, beneficiary_account_number,
			beneficiary_account_name, beneficiary_bank_code, status,
			attempts, max_attempts, nibss_fee, sponsor_fee, metadata
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, 'pending', 0, $15, 0, 0, $16)
		RETURNING id, instruction_id, instruction_reference, reference, token_id,
			instruction_type, sponsor_id, sponsor_nostro_account_id, channel, scheme,
			amount, currency, beneficiary_account_number, beneficiary_account_name,
			beneficiary_bank_code, status, attempts, max_attempts, last_attempt_at,
			next_retry_at, sponsor_reference, nibss_session_id, response_code,
			response_message, created_at, sent_at, completed_at, failed_at,
			error_message, error_details, nibss_fee, sponsor_fee,
			journal_entry_id, metadata, updated_at
	`

	var instruction Instruction
	var tokenID, scheme, beneficiaryAccountName, sponsorReference sql.NullString
	var nibssSessionID, responseCode, responseMessage, errorMessage sql.NullString
	var sponsorNostroAccountID, journalEntryID sql.NullInt64
	var lastAttemptAt, nextRetryAt, sentAt, completedAt, failedAt sql.NullTime
	var amount decimal.NullDecimal
	var errorDetails, metadata []byte

	err := s.db.QueryRowContext(ctx, query,
		instructionID,
		instructionReference,
		params.TransactionID,
		params.TokenID,
		params.InstructionType,
		params.SponsorID,
		params.SponsorNostroAccountID,
		params.Channel,
		params.Scheme,
		params.Amount,
		params.Currency,
		params.BeneficiaryAccountNumber,
		params.BeneficiaryAccountName,
		params.BeneficiaryBankCode,
		params.MaxAttempts,
		metadataJSON,
	).Scan(
		&instruction.ID,
		&instruction.InstructionID,
		&instruction.InstructionReference,
		&instruction.TransactionID,
		&tokenID,
		&instruction.InstructionType,
		&instruction.SponsorID,
		&sponsorNostroAccountID,
		&instruction.Channel,
		&scheme,
		&amount,
		&instruction.Currency,
		&instruction.BeneficiaryAccountNumber,
		&beneficiaryAccountName,
		&instruction.BeneficiaryBankCode,
		&instruction.Status,
		&instruction.Attempts,
		&instruction.MaxAttempts,
		&lastAttemptAt,
		&nextRetryAt,
		&sponsorReference,
		&nibssSessionID,
		&responseCode,
		&responseMessage,
		&instruction.CreatedAt,
		&sentAt,
		&completedAt,
		&failedAt,
		&errorMessage,
		&errorDetails,
		&instruction.NIBSSFee,
		&instruction.SponsorFee,
		&journalEntryID,
		&metadata,
		&instruction.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateInstruction
		}
		return nil, err
	}

	// Set nullable fields
	if tokenID.Valid {
		instruction.TokenID = &tokenID.String
	}
	if sponsorNostroAccountID.Valid {
		instruction.SponsorNostroAccountID = &sponsorNostroAccountID.Int64
	}
	if scheme.Valid {
		instruction.Scheme = &scheme.String
	}
	if amount.Valid {
		instruction.Amount = &amount.Decimal
	}
	if beneficiaryAccountName.Valid {
		instruction.BeneficiaryAccountName = &beneficiaryAccountName.String
	}
	if lastAttemptAt.Valid {
		instruction.LastAttemptAt = &lastAttemptAt.Time
	}
	if nextRetryAt.Valid {
		instruction.NextRetryAt = &nextRetryAt.Time
	}
	if sponsorReference.Valid {
		instruction.SponsorReference = &sponsorReference.String
	}
	if nibssSessionID.Valid {
		instruction.NIBSSSessionID = &nibssSessionID.String
	}
	if responseCode.Valid {
		instruction.ResponseCode = &responseCode.String
	}
	if responseMessage.Valid {
		instruction.ResponseMessage = &responseMessage.String
	}
	if sentAt.Valid {
		instruction.SentAt = &sentAt.Time
	}
	if completedAt.Valid {
		instruction.CompletedAt = &completedAt.Time
	}
	if failedAt.Valid {
		instruction.FailedAt = &failedAt.Time
	}
	if errorMessage.Valid {
		instruction.ErrorMessage = &errorMessage.String
	}
	instruction.ErrorDetails = errorDetails
	if journalEntryID.Valid {
		instruction.JournalEntryID = &journalEntryID.Int64
	}
	instruction.Metadata = metadata

	return &instruction, nil
}

func (s *Service) getInstruction(ctx context.Context, id int64) (*Instruction, error) {
	query := `
		SELECT id, instruction_id, instruction_reference, reference, token_id,
			instruction_type, sponsor_id, sponsor_nostro_account_id, channel, scheme,
			amount, currency, beneficiary_account_number, beneficiary_account_name,
			beneficiary_bank_code, status, attempts, max_attempts, last_attempt_at,
			next_retry_at, sponsor_reference, nibss_session_id, response_code,
			response_message, created_at, sent_at, completed_at, failed_at,
			error_message, error_details, nibss_fee, sponsor_fee,
			journal_entry_id, metadata, updated_at
		FROM sponsor_instruction
		WHERE id = $1
	`

	return s.scanInstruction(s.db.QueryRowContext(ctx, query, id))
}

func (s *Service) getInstructionByReference(ctx context.Context, ref string) (*Instruction, error) {
	query := `
		SELECT id, instruction_id, instruction_reference, reference, token_id,
			instruction_type, sponsor_id, sponsor_nostro_account_id, channel, scheme,
			amount, currency, beneficiary_account_number, beneficiary_account_name,
			beneficiary_bank_code, status, attempts, max_attempts, last_attempt_at,
			next_retry_at, sponsor_reference, nibss_session_id, response_code,
			response_message, created_at, sent_at, completed_at, failed_at,
			error_message, error_details, nibss_fee, sponsor_fee,
			journal_entry_id, metadata, updated_at
		FROM sponsor_instruction
		WHERE instruction_reference = $1
	`

	return s.scanInstruction(s.db.QueryRowContext(ctx, query, ref))
}

func (s *Service) scanInstruction(row *sql.Row) (*Instruction, error) {
	var instruction Instruction
	var tokenID, scheme, beneficiaryAccountName, sponsorReference sql.NullString
	var nibssSessionID, responseCode, responseMessage, errorMessage sql.NullString
	var sponsorNostroAccountID, journalEntryID sql.NullInt64
	var lastAttemptAt, nextRetryAt, sentAt, completedAt, failedAt sql.NullTime
	var amount decimal.NullDecimal
	var errorDetails, metadata []byte

	err := row.Scan(
		&instruction.ID,
		&instruction.InstructionID,
		&instruction.InstructionReference,
		&instruction.TransactionID,
		&tokenID,
		&instruction.InstructionType,
		&instruction.SponsorID,
		&sponsorNostroAccountID,
		&instruction.Channel,
		&scheme,
		&amount,
		&instruction.Currency,
		&instruction.BeneficiaryAccountNumber,
		&beneficiaryAccountName,
		&instruction.BeneficiaryBankCode,
		&instruction.Status,
		&instruction.Attempts,
		&instruction.MaxAttempts,
		&lastAttemptAt,
		&nextRetryAt,
		&sponsorReference,
		&nibssSessionID,
		&responseCode,
		&responseMessage,
		&instruction.CreatedAt,
		&sentAt,
		&completedAt,
		&failedAt,
		&errorMessage,
		&errorDetails,
		&instruction.NIBSSFee,
		&instruction.SponsorFee,
		&journalEntryID,
		&metadata,
		&instruction.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInstructionNotFound
		}
		return nil, err
	}

	// Set nullable fields
	if tokenID.Valid {
		instruction.TokenID = &tokenID.String
	}
	if sponsorNostroAccountID.Valid {
		instruction.SponsorNostroAccountID = &sponsorNostroAccountID.Int64
	}
	if scheme.Valid {
		instruction.Scheme = &scheme.String
	}
	if amount.Valid {
		instruction.Amount = &amount.Decimal
	}
	if beneficiaryAccountName.Valid {
		instruction.BeneficiaryAccountName = &beneficiaryAccountName.String
	}
	if lastAttemptAt.Valid {
		instruction.LastAttemptAt = &lastAttemptAt.Time
	}
	if nextRetryAt.Valid {
		instruction.NextRetryAt = &nextRetryAt.Time
	}
	if sponsorReference.Valid {
		instruction.SponsorReference = &sponsorReference.String
	}
	if nibssSessionID.Valid {
		instruction.NIBSSSessionID = &nibssSessionID.String
	}
	if responseCode.Valid {
		instruction.ResponseCode = &responseCode.String
	}
	if responseMessage.Valid {
		instruction.ResponseMessage = &responseMessage.String
	}
	if sentAt.Valid {
		instruction.SentAt = &sentAt.Time
	}
	if completedAt.Valid {
		instruction.CompletedAt = &completedAt.Time
	}
	if failedAt.Valid {
		instruction.FailedAt = &failedAt.Time
	}
	if errorMessage.Valid {
		instruction.ErrorMessage = &errorMessage.String
	}
	instruction.ErrorDetails = errorDetails
	if journalEntryID.Valid {
		instruction.JournalEntryID = &journalEntryID.Int64
	}
	instruction.Metadata = metadata

	return &instruction, nil
}

func (s *Service) updateInstructionStatus(ctx context.Context, id int64, params UpdateInstructionStatusParams) error {
	var setClauses []string
	var args []any
	argIndex := 1

	setClauses = append(setClauses, fmt.Sprintf("status = $%d", argIndex))
	args = append(args, params.Status)
	argIndex++

	if params.SponsorReference != nil {
		setClauses = append(setClauses, fmt.Sprintf("sponsor_reference = $%d", argIndex))
		args = append(args, *params.SponsorReference)
		argIndex++
	}
	if params.NIBSSSessionID != nil {
		setClauses = append(setClauses, fmt.Sprintf("nibss_session_id = $%d", argIndex))
		args = append(args, *params.NIBSSSessionID)
		argIndex++
	}
	if params.ResponseCode != nil {
		setClauses = append(setClauses, fmt.Sprintf("response_code = $%d", argIndex))
		args = append(args, *params.ResponseCode)
		argIndex++
	}
	if params.ResponseMessage != nil {
		setClauses = append(setClauses, fmt.Sprintf("response_message = $%d", argIndex))
		args = append(args, *params.ResponseMessage)
		argIndex++
	}
	if params.ErrorMessage != nil {
		setClauses = append(setClauses, fmt.Sprintf("error_message = $%d", argIndex))
		args = append(args, *params.ErrorMessage)
		argIndex++
	}

	// Set timestamp based on status
	switch params.Status {
	case InstructionStatusSent:
		setClauses = append(setClauses, "sent_at = NOW()")
	case InstructionStatusCompleted:
		setClauses = append(setClauses, "completed_at = NOW()")
	case InstructionStatusFailed:
		setClauses = append(setClauses, "failed_at = NOW()")
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE sponsor_instruction
		SET %s
		WHERE id = $%d AND status NOT IN ('completed', 'failed')
	`, strings.Join(setClauses, ", "), argIndex)

	result, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrInstructionTerminal
	}

	return nil
}

func (s *Service) listPendingInstructions(ctx context.Context) ([]Instruction, error) {
	query := `
		SELECT id, instruction_id, instruction_reference, reference, token_id,
			instruction_type, sponsor_id, sponsor_nostro_account_id, channel, scheme,
			amount, currency, beneficiary_account_number, beneficiary_account_name,
			beneficiary_bank_code, status, attempts, max_attempts, last_attempt_at,
			next_retry_at, sponsor_reference, nibss_session_id, response_code,
			response_message, created_at, sent_at, completed_at, failed_at,
			error_message, error_details, nibss_fee, sponsor_fee,
			journal_entry_id, metadata, updated_at
		FROM sponsor_instruction
		WHERE status IN ('pending', 'processing')
		AND attempts < max_attempts
		AND (next_retry_at IS NULL OR next_retry_at <= NOW())
		ORDER BY created_at ASC
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.scanInstructionRows(rows)
}

func (s *Service) listInstructions(ctx context.Context, filter InstructionFilter) ([]Instruction, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	if filter.SponsorID != nil {
		conditions = append(conditions, fmt.Sprintf("sponsor_id = $%d", argIndex))
		args = append(args, *filter.SponsorID)
		argIndex++
	}
	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}
	if filter.InstructionType != nil {
		conditions = append(conditions, fmt.Sprintf("instruction_type = $%d", argIndex))
		args = append(args, *filter.InstructionType)
		argIndex++
	}
	if filter.TransactionID != nil {
		conditions = append(conditions, fmt.Sprintf("reference = $%d", argIndex))
		args = append(args, *filter.TransactionID)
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

	// Count query
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM sponsor_instruction %s`, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Data query
	query := fmt.Sprintf(`
		SELECT id, instruction_id, instruction_reference, reference, token_id,
			instruction_type, sponsor_id, sponsor_nostro_account_id, channel, scheme,
			amount, currency, beneficiary_account_number, beneficiary_account_name,
			beneficiary_bank_code, status, attempts, max_attempts, last_attempt_at,
			next_retry_at, sponsor_reference, nibss_session_id, response_code,
			response_message, created_at, sent_at, completed_at, failed_at,
			error_message, error_details, nibss_fee, sponsor_fee,
			journal_entry_id, metadata, updated_at
		FROM sponsor_instruction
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

	instructions, err := s.scanInstructionRows(rows)
	if err != nil {
		return nil, 0, err
	}

	return instructions, total, nil
}

func (s *Service) scanInstructionRows(rows *sql.Rows) ([]Instruction, error) {
	instructions := []Instruction{}

	for rows.Next() {
		var instruction Instruction
		var tokenID, scheme, beneficiaryAccountName, sponsorReference sql.NullString
		var nibssSessionID, responseCode, responseMessage, errorMessage sql.NullString
		var sponsorNostroAccountID, journalEntryID sql.NullInt64
		var lastAttemptAt, nextRetryAt, sentAt, completedAt, failedAt sql.NullTime
		var amount decimal.NullDecimal
		var errorDetails, metadata []byte

		err := rows.Scan(
			&instruction.ID,
			&instruction.InstructionID,
			&instruction.InstructionReference,
			&instruction.TransactionID,
			&tokenID,
			&instruction.InstructionType,
			&instruction.SponsorID,
			&sponsorNostroAccountID,
			&instruction.Channel,
			&scheme,
			&amount,
			&instruction.Currency,
			&instruction.BeneficiaryAccountNumber,
			&beneficiaryAccountName,
			&instruction.BeneficiaryBankCode,
			&instruction.Status,
			&instruction.Attempts,
			&instruction.MaxAttempts,
			&lastAttemptAt,
			&nextRetryAt,
			&sponsorReference,
			&nibssSessionID,
			&responseCode,
			&responseMessage,
			&instruction.CreatedAt,
			&sentAt,
			&completedAt,
			&failedAt,
			&errorMessage,
			&errorDetails,
			&instruction.NIBSSFee,
			&instruction.SponsorFee,
			&journalEntryID,
			&metadata,
			&instruction.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Set nullable fields
		if tokenID.Valid {
			instruction.TokenID = &tokenID.String
		}
		if sponsorNostroAccountID.Valid {
			instruction.SponsorNostroAccountID = &sponsorNostroAccountID.Int64
		}
		if scheme.Valid {
			instruction.Scheme = &scheme.String
		}
		if amount.Valid {
			instruction.Amount = &amount.Decimal
		}
		if beneficiaryAccountName.Valid {
			instruction.BeneficiaryAccountName = &beneficiaryAccountName.String
		}
		if lastAttemptAt.Valid {
			instruction.LastAttemptAt = &lastAttemptAt.Time
		}
		if nextRetryAt.Valid {
			instruction.NextRetryAt = &nextRetryAt.Time
		}
		if sponsorReference.Valid {
			instruction.SponsorReference = &sponsorReference.String
		}
		if nibssSessionID.Valid {
			instruction.NIBSSSessionID = &nibssSessionID.String
		}
		if responseCode.Valid {
			instruction.ResponseCode = &responseCode.String
		}
		if responseMessage.Valid {
			instruction.ResponseMessage = &responseMessage.String
		}
		if sentAt.Valid {
			instruction.SentAt = &sentAt.Time
		}
		if completedAt.Valid {
			instruction.CompletedAt = &completedAt.Time
		}
		if failedAt.Valid {
			instruction.FailedAt = &failedAt.Time
		}
		if errorMessage.Valid {
			instruction.ErrorMessage = &errorMessage.String
		}
		instruction.ErrorDetails = errorDetails
		if journalEntryID.Valid {
			instruction.JournalEntryID = &journalEntryID.Int64
		}
		instruction.Metadata = metadata

		instructions = append(instructions, instruction)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return instructions, nil
}

func (s *Service) incrementInstructionAttempt(ctx context.Context, id int64) error {
	query := `
		UPDATE sponsor_instruction
		SET attempts = attempts + 1,
			last_attempt_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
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
		return ErrInstructionNotFound
	}

	return nil
}
