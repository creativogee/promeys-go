package token

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// buildTokenInsertMetadata merges client metadata with optional narration (same shape as legacy API: metadata.narration).
func buildTokenInsertMetadata(params GenerateParams) ([]byte, error) {
	var m map[string]any
	if len(params.Metadata) > 0 && string(params.Metadata) != "null" {
		if err := json.Unmarshal(params.Metadata, &m); err != nil {
			return nil, fmt.Errorf("token metadata json: %w", err)
		}
	}
	if m == nil {
		m = make(map[string]any)
	}
	if params.Narration != nil {
		n := strings.TrimSpace(*params.Narration)
		if n != "" {
			m["narration"] = n
		} else {
			delete(m, "narration")
		}
	}
	out, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("token metadata marshal: %w", err)
	}
	return out, nil
}

// create inserts a new token into the database.
func (s *Service) create(ctx context.Context, tx *postgres.Tx, params GenerateParams, code string, senderWalletID int64) (*Token, error) {
	tokenID := idgen.New()

	expiresAt := time.Now().Add(time.Hour * DefaultExpiryHours)
	if params.ExpiresAt != nil {
		expiresAt = *params.ExpiresAt
	}

	metadataJSON, err := buildTokenInsertMetadata(params)
	if err != nil {
		return nil, err
	}

	query := `
		INSERT INTO token (
			id, code, amount, sender_id, sender_wallet_id, sender_type,
			recipient_id, country, currency, conditional, directed,
			status, expires_at, reference, consumer_reference, metadata
		) VALUES (
			$1, $2, $3, $4, $5, 'individual',
			$6, $7, $8, $9, $10,
			'pending', $11, $12, $13, COALESCE($14, '{}'::jsonb)
		)
		RETURNING id, code, amount, sender_id, sender_wallet_id, sender_type,
			recipient_id, recipient_wallet_id, country, currency, conditional, directed,
			status, approved_at, transaction_reference, qr_image_url, expires_at,
			reference, consumer_reference, lien_reference, lien_status, lien_released_at,
			metadata, created_at, updated_at
	`

	var t Token
	err = tx.QueryRowContext(ctx, query,
		tokenID,
		code,
		params.Amount,
		params.SenderID,
		senderWalletID,
		params.RecipientID,
		params.Country,
		params.Currency,
		params.Conditional,
		params.Directed,
		expiresAt,
		params.Reference,
		params.ConsumerReference,
		metadataJSON,
	).Scan(
		&t.ID,
		&t.Code,
		&t.Amount,
		&t.SenderID,
		&t.SenderWalletID,
		&t.SenderType,
		&t.RecipientID,
		&t.RecipientWalletID,
		&t.Country,
		&t.Currency,
		&t.Conditional,
		&t.Directed,
		&t.Status,
		&t.ApprovedAt,
		&t.TransactionID,
		&t.QRImageURL,
		&t.ExpiresAt,
		&t.Reference,
		&t.ConsumerReference,
		&t.LienReference,
		&t.LienStatus,
		&t.LienReleasedAt,
		&t.Metadata,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &t, nil
}

// get retrieves a token by ID.
func (s *Service) get(ctx context.Context, id string) (*Token, error) {
	query := `
		SELECT id, code, amount, sender_id, sender_wallet_id, sender_type,
			recipient_id, recipient_wallet_id, country, currency, conditional, directed,
			status, approved_at, transaction_reference, qr_image_url, expires_at,
			reference, consumer_reference, lien_reference, lien_status, lien_released_at,
			metadata, created_at, updated_at
		FROM token
		WHERE id = $1
	`

	var t Token
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&t.ID,
		&t.Code,
		&t.Amount,
		&t.SenderID,
		&t.SenderWalletID,
		&t.SenderType,
		&t.RecipientID,
		&t.RecipientWalletID,
		&t.Country,
		&t.Currency,
		&t.Conditional,
		&t.Directed,
		&t.Status,
		&t.ApprovedAt,
		&t.TransactionID,
		&t.QRImageURL,
		&t.ExpiresAt,
		&t.Reference,
		&t.ConsumerReference,
		&t.LienReference,
		&t.LienStatus,
		&t.LienReleasedAt,
		&t.Metadata,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTokenNotFound
		}
		return nil, err
	}

	return &t, nil
}

// getByCode retrieves a token by code.
func (s *Service) getByCode(ctx context.Context, code string) (*Token, error) {
	query := `
		SELECT id, code, amount, sender_id, sender_wallet_id, sender_type,
			recipient_id, recipient_wallet_id, country, currency, conditional, directed,
			status, approved_at, transaction_reference, qr_image_url, expires_at,
			reference, consumer_reference, lien_reference, lien_status, lien_released_at,
			metadata, created_at, updated_at
		FROM token
		WHERE code = $1
	`

	var t Token
	err := s.db.QueryRowContext(ctx, query, code).Scan(
		&t.ID,
		&t.Code,
		&t.Amount,
		&t.SenderID,
		&t.SenderWalletID,
		&t.SenderType,
		&t.RecipientID,
		&t.RecipientWalletID,
		&t.Country,
		&t.Currency,
		&t.Conditional,
		&t.Directed,
		&t.Status,
		&t.ApprovedAt,
		&t.TransactionID,
		&t.QRImageURL,
		&t.ExpiresAt,
		&t.Reference,
		&t.ConsumerReference,
		&t.LienReference,
		&t.LienStatus,
		&t.LienReleasedAt,
		&t.Metadata,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTokenNotFound
		}
		return nil, err
	}

	return &t, nil
}

// list retrieves a paginated list of tokens.
func (s *Service) list(ctx context.Context, filter Filter) ([]Token, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.SenderID != nil {
		conditions = append(conditions, fmt.Sprintf("sender_id = $%d", argIdx))
		args = append(args, *filter.SenderID)
		argIdx++
	}

	if filter.RecipientID != nil {
		conditions = append(conditions, fmt.Sprintf("recipient_id = $%d", argIdx))
		args = append(args, *filter.RecipientID)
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

	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIdx))
		args = append(args, *filter.FromDate)
		argIdx++
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIdx))
		args = append(args, *filter.ToDate)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM token " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, code, amount, sender_id, sender_wallet_id, sender_type,
			recipient_id, recipient_wallet_id, country, currency, conditional, directed,
			status, approved_at, transaction_reference, qr_image_url, expires_at,
			reference, consumer_reference, lien_reference, lien_status, lien_released_at,
			metadata, created_at, updated_at
		FROM token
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

	var tokens []Token
	for rows.Next() {
		var t Token
		if err := rows.Scan(
			&t.ID,
			&t.Code,
			&t.Amount,
			&t.SenderID,
			&t.SenderWalletID,
			&t.SenderType,
			&t.RecipientID,
			&t.RecipientWalletID,
			&t.Country,
			&t.Currency,
			&t.Conditional,
			&t.Directed,
			&t.Status,
			&t.ApprovedAt,
			&t.TransactionID,
			&t.QRImageURL,
			&t.ExpiresAt,
			&t.Reference,
			&t.ConsumerReference,
			&t.LienReference,
			&t.LienStatus,
			&t.LienReleasedAt,
			&t.Metadata,
			&t.CreatedAt,
			&t.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		tokens = append(tokens, t)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return tokens, total, nil
}

// update updates a token.
func (s *Service) update(ctx context.Context, tx *postgres.Tx, id string, params UpdateTokenParams) (*Token, error) {
	var setClauses []string
	var args []any
	argIdx := 1

	if params.RecipientID != nil {
		setClauses = append(setClauses, fmt.Sprintf("recipient_id = $%d", argIdx))
		args = append(args, *params.RecipientID)
		argIdx++
	}

	if params.RecipientWalletID != nil {
		setClauses = append(setClauses, fmt.Sprintf("recipient_wallet_id = $%d", argIdx))
		args = append(args, *params.RecipientWalletID)
		argIdx++
	}

	if params.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *params.Status)
		argIdx++

		// Set approved_at when status becomes approved
		if *params.Status == StatusApproved {
			setClauses = append(setClauses, fmt.Sprintf("approved_at = $%d", argIdx))
			args = append(args, time.Now())
			argIdx++
		}
	}

	if params.TransactionID != nil {
		setClauses = append(setClauses, fmt.Sprintf("transaction_reference = $%d", argIdx))
		args = append(args, *params.TransactionID)
		argIdx++
	}

	if params.LienReference != nil {
		setClauses = append(setClauses, fmt.Sprintf("lien_reference = $%d", argIdx))
		args = append(args, *params.LienReference)
		argIdx++
	}

	if params.LienStatus != nil {
		setClauses = append(setClauses, fmt.Sprintf("lien_status = $%d", argIdx))
		args = append(args, *params.LienStatus)
		argIdx++
	}

	if params.LienReleasedAt != nil {
		setClauses = append(setClauses, fmt.Sprintf("lien_released_at = $%d", argIdx))
		args = append(args, *params.LienReleasedAt)
		argIdx++
	}

	if len(setClauses) == 0 {
		return s.get(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE token
		SET %s
		WHERE id = $%d
		RETURNING id, code, amount, sender_id, sender_wallet_id, sender_type,
			recipient_id, recipient_wallet_id, country, currency, conditional, directed,
			status, approved_at, transaction_reference, qr_image_url, expires_at,
			reference, consumer_reference, lien_reference, lien_status, lien_released_at,
			metadata, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIdx)

	var t Token
	err := tx.QueryRowContext(ctx, query, args...).Scan(
		&t.ID,
		&t.Code,
		&t.Amount,
		&t.SenderID,
		&t.SenderWalletID,
		&t.SenderType,
		&t.RecipientID,
		&t.RecipientWalletID,
		&t.Country,
		&t.Currency,
		&t.Conditional,
		&t.Directed,
		&t.Status,
		&t.ApprovedAt,
		&t.TransactionID,
		&t.QRImageURL,
		&t.ExpiresAt,
		&t.Reference,
		&t.ConsumerReference,
		&t.LienReference,
		&t.LienStatus,
		&t.LienReleasedAt,
		&t.Metadata,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTokenNotFound
		}
		return nil, err
	}

	return &t, nil
}

// createRequest creates a new token request.
func (s *Service) createRequest(ctx context.Context, tx *postgres.Tx, params CreateRequestParams) (*Request, error) {
	requestID := idgen.New()

	query := `
		INSERT INTO token_request (
			id, token_id, recipient_id, sender_id, status, requested_at, metadata
		) VALUES (
			$1, $2, $3, $4, 'pending', NOW(), COALESCE($5, '{}'::jsonb)
		)
		RETURNING id, token_id, recipient_id, sender_id, status, requested_at,
			approved_at, rejected_at, rejection_reason, metadata, created_at, updated_at
	`

	var r Request
	err := tx.QueryRowContext(ctx, query,
		requestID,
		params.TokenID,
		params.RecipientID,
		params.SenderID,
		params.Metadata,
	).Scan(
		&r.ID,
		&r.TokenID,
		&r.RecipientID,
		&r.SenderID,
		&r.Status,
		&r.RequestedAt,
		&r.ApprovedAt,
		&r.RejectedAt,
		&r.RejectionReason,
		&r.Metadata,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &r, nil
}

// getRequest retrieves a token request by ID.
func (s *Service) getRequest(ctx context.Context, id string) (*Request, error) {
	query := `
		SELECT id, token_id, recipient_id, sender_id, status, requested_at,
			approved_at, rejected_at, rejection_reason, metadata, created_at, updated_at
		FROM token_request
		WHERE id = $1
	`

	var r Request
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&r.ID,
		&r.TokenID,
		&r.RecipientID,
		&r.SenderID,
		&r.Status,
		&r.RequestedAt,
		&r.ApprovedAt,
		&r.RejectedAt,
		&r.RejectionReason,
		&r.Metadata,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRequestNotFound
		}
		return nil, err
	}

	return &r, nil
}

// listRequests retrieves all requests for a token.
func (s *Service) listRequests(ctx context.Context, tokenID string) ([]Request, error) {
	query := `
		SELECT id, token_id, recipient_id, sender_id, status, requested_at,
			approved_at, rejected_at, rejection_reason, metadata, created_at, updated_at
		FROM token_request
		WHERE token_id = $1
		ORDER BY created_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query, tokenID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []Request
	for rows.Next() {
		var r Request
		if err := rows.Scan(
			&r.ID,
			&r.TokenID,
			&r.RecipientID,
			&r.SenderID,
			&r.Status,
			&r.RequestedAt,
			&r.ApprovedAt,
			&r.RejectedAt,
			&r.RejectionReason,
			&r.Metadata,
			&r.CreatedAt,
			&r.UpdatedAt,
		); err != nil {
			return nil, err
		}
		requests = append(requests, r)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return requests, nil
}

// updateRequest updates a token request.
func (s *Service) updateRequest(ctx context.Context, tx *postgres.Tx, id string, params UpdateRequestParams) (*Request, error) {
	var setClauses []string
	var args []any
	argIdx := 1

	if params.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *params.Status)
		argIdx++

		// Set timestamps based on status
		if *params.Status == RequestStatusApproved {
			setClauses = append(setClauses, fmt.Sprintf("approved_at = $%d", argIdx))
			args = append(args, time.Now())
			argIdx++
		} else if *params.Status == RequestStatusRejected {
			setClauses = append(setClauses, fmt.Sprintf("rejected_at = $%d", argIdx))
			args = append(args, time.Now())
			argIdx++
		}
	}

	if params.RejectionReason != nil {
		setClauses = append(setClauses, fmt.Sprintf("rejection_reason = $%d", argIdx))
		args = append(args, *params.RejectionReason)
		argIdx++
	}

	if len(setClauses) == 0 {
		return s.getRequest(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE token_request
		SET %s
		WHERE id = $%d
		RETURNING id, token_id, recipient_id, sender_id, status, requested_at,
			approved_at, rejected_at, rejection_reason, metadata, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIdx)

	var r Request
	err := tx.QueryRowContext(ctx, query, args...).Scan(
		&r.ID,
		&r.TokenID,
		&r.RecipientID,
		&r.SenderID,
		&r.Status,
		&r.RequestedAt,
		&r.ApprovedAt,
		&r.RejectedAt,
		&r.RejectionReason,
		&r.Metadata,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRequestNotFound
		}
		return nil, err
	}

	return &r, nil
}

// createHistory creates a token history entry.
func (s *Service) createHistory(ctx context.Context, tx *postgres.Tx, params CreateHistoryParams) (*History, error) {
	historyID := idgen.New()

	methodForDB := params.Method
	if methodForDB != nil && *methodForDB == "" {
		methodForDB = nil
	}

	query := `
		INSERT INTO token_history (
			id, token_id, from_status, to_status, country, actor_id,
			actor_type, method, reason, ip_address, device_info,
			metadata, changed_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, COALESCE($11, '{}'::jsonb),
			COALESCE($12, '{}'::jsonb), NOW()
		)
		RETURNING id, token_id, from_status, to_status, country, actor_id,
			actor_type, method, reason, ip_address, device_info,
			metadata, changed_at, created_at
	`

	var h History
	err := tx.QueryRowContext(ctx, query,
		historyID,
		params.TokenID,
		params.FromStatus,
		params.ToStatus,
		params.Country,
		params.ActorID,
		params.ActorType,
		methodForDB,
		params.Reason,
		params.IPAddress,
		params.DeviceInfo,
		params.Metadata,
	).Scan(
		&h.ID,
		&h.TokenID,
		&h.FromStatus,
		&h.ToStatus,
		&h.Country,
		&h.ActorID,
		&h.ActorType,
		&h.Method,
		&h.Reason,
		&h.IPAddress,
		&h.DeviceInfo,
		&h.Metadata,
		&h.ChangedAt,
		&h.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &h, nil
}

// listHistory retrieves the history for a token.
func (s *Service) listHistory(ctx context.Context, tokenID string) ([]History, error) {
	query := `
		SELECT id, token_id, from_status, to_status, country, actor_id,
			actor_type, method, reason, ip_address, device_info,
			metadata, changed_at, created_at
		FROM token_history
		WHERE token_id = $1
		ORDER BY changed_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query, tokenID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []History
	for rows.Next() {
		var h History
		if err := rows.Scan(
			&h.ID,
			&h.TokenID,
			&h.FromStatus,
			&h.ToStatus,
			&h.Country,
			&h.ActorID,
			&h.ActorType,
			&h.Method,
			&h.Reason,
			&h.IPAddress,
			&h.DeviceInfo,
			&h.Metadata,
			&h.ChangedAt,
			&h.CreatedAt,
		); err != nil {
			return nil, err
		}
		history = append(history, h)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return history, nil
}

// countRejections counts rejections for a recipient on a token.
func (s *Service) countRejections(ctx context.Context, tokenID, recipientID string) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM token_request
		WHERE token_id = $1 AND recipient_id = $2 AND status = 'rejected'
	`

	var count int
	err := s.db.QueryRowContext(ctx, query, tokenID, recipientID).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// getLastRequest gets the most recent request from a recipient for a token.
func (s *Service) getLastRequest(ctx context.Context, tokenID, recipientID string) (*Request, error) {
	query := `
		SELECT id, token_id, recipient_id, sender_id, status, requested_at,
			approved_at, rejected_at, rejection_reason, metadata, created_at, updated_at
		FROM token_request
		WHERE token_id = $1 AND recipient_id = $2
		ORDER BY created_at DESC
		LIMIT 1
	`

	var r Request
	err := s.db.QueryRowContext(ctx, query, tokenID, recipientID).Scan(
		&r.ID,
		&r.TokenID,
		&r.RecipientID,
		&r.SenderID,
		&r.Status,
		&r.RequestedAt,
		&r.ApprovedAt,
		&r.RejectedAt,
		&r.RejectionReason,
		&r.Metadata,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &r, nil
}

// cleanupExpired marks expired tokens using the database function.
func (s *Service) cleanupExpired(ctx context.Context) (int, error) {
	query := `SELECT cleanup_expired_tokens()`

	var count int
	err := s.db.QueryRowContext(ctx, query).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// validateTokenCode validates the token code format using the database function.
func (s *Service) validateTokenCode(ctx context.Context, code string) (bool, error) {
	query := `SELECT validate_token_security($1)`

	var valid bool
	err := s.db.QueryRowContext(ctx, query, code).Scan(&valid)
	if err != nil {
		return false, err
	}

	return valid, nil
}

// getOutstandingExposure gets the total pending/approved token exposure for a customer.
func (s *Service) getOutstandingExposure(ctx context.Context, customerID, currency string) (decimal.Decimal, error) {
	query := `SELECT get_outstanding_token_exposure($1, $2)`

	var exposure decimal.Decimal
	err := s.db.QueryRowContext(ctx, query, customerID, currency).Scan(&exposure)
	if err != nil {
		return decimal.Zero, err
	}

	return exposure, nil
}

// getExpiredPendingTokens retrieves pending tokens that have passed their expiry time.
func (s *Service) getExpiredPendingTokens(ctx context.Context, limit int) ([]Token, error) {
	query := `
		SELECT id, code, amount, sender_id, sender_wallet_id, sender_type,
			recipient_id, recipient_wallet_id, country, currency, conditional, directed,
			status, approved_at, transaction_reference, qr_image_url, expires_at,
			reference, consumer_reference, lien_reference, lien_status, lien_released_at,
			metadata, created_at, updated_at
		FROM token
		WHERE status = 'pending'
			AND expires_at < NOW()
		ORDER BY expires_at ASC
		LIMIT $1
	`

	rows, err := s.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []Token
	for rows.Next() {
		var t Token
		if err := rows.Scan(
			&t.ID,
			&t.Code,
			&t.Amount,
			&t.SenderID,
			&t.SenderWalletID,
			&t.SenderType,
			&t.RecipientID,
			&t.RecipientWalletID,
			&t.Country,
			&t.Currency,
			&t.Conditional,
			&t.Directed,
			&t.Status,
			&t.ApprovedAt,
			&t.TransactionID,
			&t.QRImageURL,
			&t.ExpiresAt,
			&t.Reference,
			&t.ConsumerReference,
			&t.LienReference,
			&t.LienStatus,
			&t.LienReleasedAt,
			&t.Metadata,
			&t.CreatedAt,
			&t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		tokens = append(tokens, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tokens, nil
}
