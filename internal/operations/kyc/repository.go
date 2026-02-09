package kyc

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/shopspring/decimal"
)

// checkTransactionLimit calls the check_transaction_limit database function.
// This is a read-only check that does NOT modify state.
func (s *Service) checkTransactionLimit(ctx context.Context, params CheckLimitParams) (*LimitResult, error) {
	query := `
		SELECT allowed, reason, current_deposit_total, current_withdrawal_total,
			daily_deposit_limit, daily_withdrawal_limit, cumulative_balance_limit
		FROM check_transaction_limit($1, $2, $3, $4, $5, $6, CURRENT_DATE)
	`

	var result LimitResult
	var reason sql.NullString

	err := s.db.QueryRowContext(ctx, query,
		params.CustomerID,
		params.BusinessID,
		params.KYCLevel,
		params.Type,
		params.Amount,
		params.CurrentBalance,
	).Scan(
		&result.Allowed,
		&reason,
		&result.CurrentDepositTotal,
		&result.CurrentWithdrawalTotal,
		&result.DailyDepositLimit,
		&result.DailyWithdrawalLimit,
		&result.CumulativeBalanceLimit,
	)
	if err != nil {
		return nil, err
	}

	if reason.Valid {
		result.Reason = &reason.String
	}

	return &result, nil
}

// enforceTransactionLimit calls the enforce_transaction_limit database function.
// This atomically enforces and tracks limits. Must be called within a transaction.
func (s *Service) enforceTransactionLimit(ctx context.Context, tx *sql.Tx, params CheckLimitParams) (*LimitResult, error) {
	query := `
		SELECT allowed, reason, current_deposit_total, current_withdrawal_total,
			daily_deposit_limit, daily_withdrawal_limit, cumulative_balance_limit
		FROM enforce_transaction_limit($1, $2, $3, $4, $5, $6, CURRENT_DATE)
	`

	var result LimitResult
	var reason sql.NullString

	err := tx.QueryRowContext(ctx, query,
		params.CustomerID,
		params.BusinessID,
		params.KYCLevel,
		params.Type,
		params.Amount,
		params.CurrentBalance,
	).Scan(
		&result.Allowed,
		&reason,
		&result.CurrentDepositTotal,
		&result.CurrentWithdrawalTotal,
		&result.DailyDepositLimit,
		&result.DailyWithdrawalLimit,
		&result.CumulativeBalanceLimit,
	)
	if err != nil {
		return nil, err
	}

	if reason.Valid {
		result.Reason = &reason.String
	}

	return &result, nil
}

// reverseTransactionLimit calls the reverse_transaction_limit database function.
func (s *Service) reverseTransactionLimit(ctx context.Context, tx *sql.Tx, customerID, businessID *string, limitType string, amount decimal.Decimal) (bool, error) {
	query := `SELECT reverse_transaction_limit($1, $2, $3, $4, CURRENT_DATE)`

	var success bool
	err := tx.QueryRowContext(ctx, query, customerID, businessID, limitType, amount).Scan(&success)
	if err != nil {
		return false, err
	}

	return success, nil
}

// getTierRequirements calls the get_kyc_tier_requirements database function.
func (s *Service) getTierRequirements(ctx context.Context, tier int) (*TierRequirements, error) {
	query := `SELECT get_kyc_tier_requirements($1)`

	var jsonData []byte
	err := s.db.QueryRowContext(ctx, query, tier).Scan(&jsonData)
	if err != nil {
		return nil, err
	}

	// Parse the JSONB response
	var rawData struct {
		Tier                   int      `json:"tier"`
		Requirements           []string `json:"requirements"`
		DailyDepositLimit      *float64 `json:"daily_deposit_limit"`
		DailyWithdrawalLimit   *float64 `json:"daily_withdrawal_limit"`
		CumulativeBalanceLimit *float64 `json:"cumulative_balance_limit"`
		TokenRedemptionLimit   *float64 `json:"token_redemption_limit"`
	}

	if err := json.Unmarshal(jsonData, &rawData); err != nil {
		return nil, err
	}

	result := &TierRequirements{
		Tier:         rawData.Tier,
		Requirements: rawData.Requirements,
	}

	// Convert float64 to decimal.Decimal (nil means unlimited for Tier 3)
	if rawData.DailyDepositLimit != nil {
		result.DailyDepositLimit = decimal.NewFromFloat(*rawData.DailyDepositLimit)
	}
	if rawData.DailyWithdrawalLimit != nil {
		result.DailyWithdrawalLimit = decimal.NewFromFloat(*rawData.DailyWithdrawalLimit)
	}
	if rawData.CumulativeBalanceLimit != nil {
		bal := decimal.NewFromFloat(*rawData.CumulativeBalanceLimit)
		result.CumulativeBalanceLimit = &bal
	}
	if rawData.TokenRedemptionLimit != nil {
		result.TokenRedemptionLimit = decimal.NewFromFloat(*rawData.TokenRedemptionLimit)
	}

	// Set description based on tier
	switch tier {
	case Tier1:
		result.Description = "Basic tier - minimal KYC required, NIN mandatory"
	case Tier2:
		result.Description = "Standard tier - BVN and address verification required"
	case Tier3:
		result.Description = "Premium tier - enhanced due diligence required, unlimited limits"
	}

	return result, nil
}

// getEffectiveBalance calls the get_effective_balance_for_limits database function.
func (s *Service) getEffectiveBalance(ctx context.Context, customerID, currency string) (decimal.Decimal, error) {
	query := `SELECT get_effective_balance_for_limits($1, $2)`

	var balance decimal.Decimal
	err := s.db.QueryRowContext(ctx, query, customerID, currency).Scan(&balance)
	if err != nil {
		return decimal.Zero, err
	}

	return balance, nil
}

// getDailyUsage retrieves the daily transaction usage from transaction_limit table.
func (s *Service) getDailyUsage(ctx context.Context, customerID, businessID *string, date time.Time) (*DailyUsage, error) {
	query := `
		SELECT deposit_total, withdrawal_total, transaction_count
		FROM transaction_limit
		WHERE (customer_id = $1 OR ($1 IS NULL AND customer_id IS NULL))
		  AND (business_id = $2 OR ($2 IS NULL AND business_id IS NULL))
		  AND date = $3
	`

	var usage DailyUsage
	err := s.db.QueryRowContext(ctx, query, customerID, businessID, date).Scan(
		&usage.DepositTotal,
		&usage.WithdrawalTotal,
		&usage.TransactionCount,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// No usage yet today
			return &DailyUsage{
				DepositTotal:     decimal.Zero,
				WithdrawalTotal:  decimal.Zero,
				TransactionCount: 0,
			}, nil
		}
		return nil, err
	}

	return &usage, nil
}

// DailyUsage represents daily transaction usage from the database.
type DailyUsage struct {
	DepositTotal     decimal.Decimal
	WithdrawalTotal  decimal.Decimal
	TransactionCount int
}

// createAuditLog inserts a new KYC audit log entry.
func (s *Service) createAuditLog(ctx context.Context, params CreateAuditLogParams) (*AuditLog, error) {
	id := idgen.New()

	query := `
		INSERT INTO kyc_audit_log (
			id, customer_id, business_id, action, field_changed,
			previous_value, new_value, changed_by, reason,
			ip_address, user_agent, metadata
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10::inet, $11, COALESCE($12, '{}'::jsonb)
		)
		RETURNING id, customer_id, business_id, action, field_changed,
			previous_value, new_value, changed_by, reason,
			ip_address::text, user_agent, metadata, created_at
	`

	var log AuditLog
	err := s.db.QueryRowContext(ctx, query,
		id,
		params.CustomerID,
		params.BusinessID,
		params.Action,
		params.FieldChanged,
		params.PreviousValue,
		params.NewValue,
		params.ChangedBy,
		params.Reason,
		params.IPAddress,
		params.UserAgent,
		params.Metadata,
	).Scan(
		&log.ID,
		&log.CustomerID,
		&log.BusinessID,
		&log.Action,
		&log.FieldChanged,
		&log.PreviousValue,
		&log.NewValue,
		&log.ChangedBy,
		&log.Reason,
		&log.IPAddress,
		&log.UserAgent,
		&log.Metadata,
		&log.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &log, nil
}

// listAuditLogs retrieves audit logs for a customer or business.
func (s *Service) listAuditLogs(ctx context.Context, customerID, businessID *string) ([]AuditLog, error) {
	query := `
		SELECT id, customer_id, business_id, action, field_changed,
			previous_value, new_value, changed_by, reason,
			ip_address::text, user_agent, metadata, created_at
		FROM kyc_audit_log
		WHERE (customer_id = $1 OR $1 IS NULL)
		  AND (business_id = $2 OR $2 IS NULL)
		ORDER BY created_at DESC
		LIMIT 100
	`

	rows, err := s.db.QueryContext(ctx, query, customerID, businessID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := []AuditLog{}
	for rows.Next() {
		var log AuditLog
		if err := rows.Scan(
			&log.ID,
			&log.CustomerID,
			&log.BusinessID,
			&log.Action,
			&log.FieldChanged,
			&log.PreviousValue,
			&log.NewValue,
			&log.ChangedBy,
			&log.Reason,
			&log.IPAddress,
			&log.UserAgent,
			&log.Metadata,
			&log.CreatedAt,
		); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return logs, nil
}

// checkBVNExists checks if a BVN hash already exists for another customer.
func (s *Service) checkBVNExists(ctx context.Context, bvnHash string, excludeCustomerID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM customer WHERE bvn = $1 AND id != $2 AND status != 'deleted')`

	var exists bool
	err := s.db.QueryRowContext(ctx, query, bvnHash, excludeCustomerID).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

// checkNINExists checks if a NIN hash already exists for another customer.
func (s *Service) checkNINExists(ctx context.Context, ninHash string, excludeCustomerID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM customer WHERE nin = $1 AND id != $2 AND status != 'deleted')`

	var exists bool
	err := s.db.QueryRowContext(ctx, query, ninHash, excludeCustomerID).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

// listKYCReviews retrieves the KYC review queue.
func (s *Service) listKYCReviews(ctx context.Context, filter ReviewFilter) ([]KYCReview, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.Priority != nil {
		conditions = append(conditions, fmt.Sprintf("priority = $%d", argIdx))
		args = append(args, *filter.Priority)
		argIdx++
	}
	if filter.AssignedTo != nil {
		conditions = append(conditions, fmt.Sprintf("assigned_to = $%d", argIdx))
		args = append(args, *filter.AssignedTo)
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
	countQuery := "SELECT COUNT(*) FROM kyc_review " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, customer_id, customer_name, customer_email, current_tier, requested_tier,
			status, priority, submitted_data, submitted_at,
			assigned_to, assigned_at, reviewed_by, reviewed_at, review_comments,
			sla_breach_at, created_at, updated_at
		FROM kyc_review
		%s
		ORDER BY 
			CASE priority WHEN 'high' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END,
			created_at ASC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	reviews := []KYCReview{}
	for rows.Next() {
		var review KYCReview
		var submittedData sql.NullString
		err := rows.Scan(
			&review.ID, &review.CustomerID, &review.CustomerName, &review.CustomerEmail,
			&review.CurrentTier, &review.RequestedTier, &review.Status, &review.Priority,
			&submittedData, &review.SubmittedAt,
			&review.AssignedTo, &review.AssignedAt, &review.ReviewedBy, &review.ReviewedAt,
			&review.ReviewComments, &review.SLABreachAt, &review.CreatedAt, &review.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		if submittedData.Valid {
			review.SubmittedData = json.RawMessage(submittedData.String)
		}
		reviews = append(reviews, review)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return reviews, total, nil
}

// getKYCReview retrieves a specific KYC review.
func (s *Service) getKYCReview(ctx context.Context, id string) (*KYCReview, error) {
	query := `
		SELECT id, customer_id, customer_name, customer_email, current_tier, requested_tier,
			status, priority, submitted_data, submitted_at,
			assigned_to, assigned_at, reviewed_by, reviewed_at, review_comments,
			sla_breach_at, created_at, updated_at
		FROM kyc_review
		WHERE id = $1
	`

	var review KYCReview
	var submittedData sql.NullString
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&review.ID, &review.CustomerID, &review.CustomerName, &review.CustomerEmail,
		&review.CurrentTier, &review.RequestedTier, &review.Status, &review.Priority,
		&submittedData, &review.SubmittedAt,
		&review.AssignedTo, &review.AssignedAt, &review.ReviewedBy, &review.ReviewedAt,
		&review.ReviewComments, &review.SLABreachAt, &review.CreatedAt, &review.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("kyc review not found")
		}
		return nil, err
	}
	if submittedData.Valid {
		review.SubmittedData = json.RawMessage(submittedData.String)
	}

	return &review, nil
}

// assignKYCReview assigns a KYC review to an admin.
func (s *Service) assignKYCReview(ctx context.Context, id string, assignedTo string) (*KYCReview, error) {
	query := `
		UPDATE kyc_review
		SET assigned_to = $1, assigned_at = NOW(), status = 'in_review', updated_at = NOW()
		WHERE id = $2
		RETURNING id, customer_id, customer_name, customer_email, current_tier, requested_tier,
			status, priority, submitted_data, submitted_at,
			assigned_to, assigned_at, reviewed_by, reviewed_at, review_comments,
			sla_breach_at, created_at, updated_at
	`

	var review KYCReview
	var submittedData sql.NullString
	err := s.db.QueryRowContext(ctx, query, assignedTo, id).Scan(
		&review.ID, &review.CustomerID, &review.CustomerName, &review.CustomerEmail,
		&review.CurrentTier, &review.RequestedTier, &review.Status, &review.Priority,
		&submittedData, &review.SubmittedAt,
		&review.AssignedTo, &review.AssignedAt, &review.ReviewedBy, &review.ReviewedAt,
		&review.ReviewComments, &review.SLABreachAt, &review.CreatedAt, &review.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("kyc review not found")
		}
		return nil, err
	}
	if submittedData.Valid {
		review.SubmittedData = json.RawMessage(submittedData.String)
	}

	return &review, nil
}

// approveKYCReview approves a KYC review.
func (s *Service) approveKYCReview(ctx context.Context, id string, adminID string, tier int, comments string) (*KYCReview, error) {
	query := `
		UPDATE kyc_review
		SET status = 'approved', reviewed_by = $1, reviewed_at = NOW(), review_comments = $2, updated_at = NOW()
		WHERE id = $3
		RETURNING id, customer_id, customer_name, customer_email, current_tier, requested_tier,
			status, priority, submitted_data, submitted_at,
			assigned_to, assigned_at, reviewed_by, reviewed_at, review_comments,
			sla_breach_at, created_at, updated_at
	`

	var review KYCReview
	var submittedData sql.NullString
	err := s.db.QueryRowContext(ctx, query, adminID, comments, id).Scan(
		&review.ID, &review.CustomerID, &review.CustomerName, &review.CustomerEmail,
		&review.CurrentTier, &review.RequestedTier, &review.Status, &review.Priority,
		&submittedData, &review.SubmittedAt,
		&review.AssignedTo, &review.AssignedAt, &review.ReviewedBy, &review.ReviewedAt,
		&review.ReviewComments, &review.SLABreachAt, &review.CreatedAt, &review.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("kyc review not found")
		}
		return nil, err
	}
	if submittedData.Valid {
		review.SubmittedData = json.RawMessage(submittedData.String)
	}

	return &review, nil
}

// rejectKYCReview rejects a KYC review.
func (s *Service) rejectKYCReview(ctx context.Context, id string, adminID string, reason string) (*KYCReview, error) {
	query := `
		UPDATE kyc_review
		SET status = 'rejected', reviewed_by = $1, reviewed_at = NOW(), review_comments = $2, updated_at = NOW()
		WHERE id = $3
		RETURNING id, customer_id, customer_name, customer_email, current_tier, requested_tier,
			status, priority, submitted_data, submitted_at,
			assigned_to, assigned_at, reviewed_by, reviewed_at, review_comments,
			sla_breach_at, created_at, updated_at
	`

	var review KYCReview
	var submittedData sql.NullString
	err := s.db.QueryRowContext(ctx, query, adminID, reason, id).Scan(
		&review.ID, &review.CustomerID, &review.CustomerName, &review.CustomerEmail,
		&review.CurrentTier, &review.RequestedTier, &review.Status, &review.Priority,
		&submittedData, &review.SubmittedAt,
		&review.AssignedTo, &review.AssignedAt, &review.ReviewedBy, &review.ReviewedAt,
		&review.ReviewComments, &review.SLABreachAt, &review.CreatedAt, &review.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("kyc review not found")
		}
		return nil, err
	}
	if submittedData.Valid {
		review.SubmittedData = json.RawMessage(submittedData.String)
	}

	return &review, nil
}
