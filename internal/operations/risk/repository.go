package risk

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
)

// createLimit creates a new risk limit in the database.
func (s *Service) createLimit(ctx context.Context, id string, params CreateLimitParams) (*RiskLimit, error) {
	query := `
		INSERT INTO risk_limit (
			id, limit_type, entity_type, entity_id, currency, max_amount, max_count,
			time_window, is_active, description, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, true, $9, NOW(), NOW())
		RETURNING id, limit_type, entity_type, entity_id, currency, max_amount, max_count,
			time_window, is_active, description, created_at, updated_at
	`

	var limit RiskLimit
	var maxAmount sql.NullString
	var entityID sql.NullString
	var description sql.NullString

	err := s.db.QueryRowContext(ctx, query,
		id, params.LimitType, params.EntityType, params.EntityID, params.Currency,
		params.MaxAmount, params.MaxCount, params.TimeWindow, params.Description,
	).Scan(
		&limit.ID, &limit.LimitType, &limit.EntityType, &entityID, &limit.Currency,
		&maxAmount, &limit.MaxCount, &limit.TimeWindow, &limit.IsActive, &description,
		&limit.CreatedAt, &limit.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	if entityID.Valid {
		limit.EntityID = &entityID.String
	}
	if maxAmount.Valid {
		amt, _ := decimal.NewFromString(maxAmount.String)
		limit.MaxAmount = &amt
	}
	if description.Valid {
		limit.Description = &description.String
	}

	return &limit, nil
}

// getLimit retrieves a risk limit by ID.
func (s *Service) getLimit(ctx context.Context, id string) (*RiskLimit, error) {
	query := `
		SELECT id, limit_type, entity_type, entity_id, currency, max_amount, max_count,
			time_window, is_active, description, created_at, updated_at
		FROM risk_limit
		WHERE id = $1
	`

	var limit RiskLimit
	var maxAmount sql.NullString
	var entityID sql.NullString
	var description sql.NullString

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&limit.ID, &limit.LimitType, &limit.EntityType, &entityID, &limit.Currency,
		&maxAmount, &limit.MaxCount, &limit.TimeWindow, &limit.IsActive, &description,
		&limit.CreatedAt, &limit.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRiskLimitNotFound
		}
		return nil, err
	}

	if entityID.Valid {
		limit.EntityID = &entityID.String
	}
	if maxAmount.Valid {
		amt, _ := decimal.NewFromString(maxAmount.String)
		limit.MaxAmount = &amt
	}
	if description.Valid {
		limit.Description = &description.String
	}

	return &limit, nil
}

// listLimits retrieves risk limits with filtering.
func (s *Service) listLimits(ctx context.Context, filter LimitFilter) ([]RiskLimit, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.LimitType != nil {
		conditions = append(conditions, fmt.Sprintf("limit_type = $%d", argIdx))
		args = append(args, string(*filter.LimitType))
		argIdx++
	}
	if filter.EntityType != nil {
		conditions = append(conditions, fmt.Sprintf("entity_type = $%d", argIdx))
		args = append(args, *filter.EntityType)
		argIdx++
	}
	if filter.EntityID != nil {
		conditions = append(conditions, fmt.Sprintf("entity_id = $%d", argIdx))
		args = append(args, *filter.EntityID)
		argIdx++
	}
	if filter.Currency != nil {
		conditions = append(conditions, fmt.Sprintf("currency = $%d", argIdx))
		args = append(args, *filter.Currency)
		argIdx++
	}
	if filter.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *filter.IsActive)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM risk_limit " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, limit_type, entity_type, entity_id, currency, max_amount, max_count,
			time_window, is_active, description, created_at, updated_at
		FROM risk_limit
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

	limits := []RiskLimit{}
	for rows.Next() {
		var limit RiskLimit
		var maxAmount sql.NullString
		var entityID sql.NullString
		var description sql.NullString

		err := rows.Scan(
			&limit.ID, &limit.LimitType, &limit.EntityType, &entityID, &limit.Currency,
			&maxAmount, &limit.MaxCount, &limit.TimeWindow, &limit.IsActive, &description,
			&limit.CreatedAt, &limit.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if entityID.Valid {
			limit.EntityID = &entityID.String
		}
		if maxAmount.Valid {
			amt, _ := decimal.NewFromString(maxAmount.String)
			limit.MaxAmount = &amt
		}
		if description.Valid {
			limit.Description = &description.String
		}

		limits = append(limits, limit)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return limits, total, nil
}

// updateLimit updates a risk limit.
func (s *Service) updateLimit(ctx context.Context, id string, params UpdateLimitParams) (*RiskLimit, error) {
	var setParts []string
	var args []any
	argIdx := 1

	if params.MaxAmount != nil {
		setParts = append(setParts, fmt.Sprintf("max_amount = $%d", argIdx))
		args = append(args, params.MaxAmount)
		argIdx++
	}
	if params.MaxCount != nil {
		setParts = append(setParts, fmt.Sprintf("max_count = $%d", argIdx))
		args = append(args, *params.MaxCount)
		argIdx++
	}
	if params.IsActive != nil {
		setParts = append(setParts, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *params.IsActive)
		argIdx++
	}
	if params.Description != nil {
		setParts = append(setParts, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *params.Description)
		argIdx++
	}

	if len(setParts) == 0 {
		return s.getLimit(ctx, id)
	}

	setParts = append(setParts, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE risk_limit
		SET %s
		WHERE id = $%d
		RETURNING id, limit_type, entity_type, entity_id, currency, max_amount, max_count,
			time_window, is_active, description, created_at, updated_at
	`, strings.Join(setParts, ", "), argIdx)

	var limit RiskLimit
	var maxAmount sql.NullString
	var entityID sql.NullString
	var description sql.NullString

	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&limit.ID, &limit.LimitType, &limit.EntityType, &entityID, &limit.Currency,
		&maxAmount, &limit.MaxCount, &limit.TimeWindow, &limit.IsActive, &description,
		&limit.CreatedAt, &limit.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRiskLimitNotFound
		}
		return nil, err
	}

	if entityID.Valid {
		limit.EntityID = &entityID.String
	}
	if maxAmount.Valid {
		amt, _ := decimal.NewFromString(maxAmount.String)
		limit.MaxAmount = &amt
	}
	if description.Valid {
		limit.Description = &description.String
	}

	return &limit, nil
}

// deleteLimit deletes a risk limit.
func (s *Service) deleteLimit(ctx context.Context, id string) error {
	query := "DELETE FROM risk_limit WHERE id = $1"
	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	affected, _ := result.RowsAffected()
	if affected == 0 {
		return ErrRiskLimitNotFound
	}

	return nil
}

// getCustomerAssessment retrieves or generates a customer's risk assessment.
func (s *Service) getCustomerAssessment(ctx context.Context, customerID string) (*CustomerRiskAssessment, error) {
	// First, get customer basic info
	var customerName string
	err := s.db.QueryRowContext(ctx, 
		"SELECT COALESCE(first_name || ' ' || last_name, first_name, 'Unknown') FROM customer WHERE id = $1", 
		customerID).Scan(&customerName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCustomerRiskNotFound
		}
		return nil, err
	}

	// Get transaction statistics for risk calculation
	var totalTransactions int64
	var totalVolume sql.NullString
	var highRiskTransactions int64
	
	statsQuery := `
		SELECT 
			COUNT(*),
			COALESCE(SUM(amount), 0),
			COUNT(CASE WHEN amount > 1000000 THEN 1 END)
		FROM transaction
		WHERE sender_id = $1 
			AND created_at >= NOW() - INTERVAL '90 days'
			AND status IN ('completed', 'confirmed')
	`
	
	err = s.db.QueryRowContext(ctx, statsQuery, customerID).Scan(
		&totalTransactions, &totalVolume, &highRiskTransactions,
	)
	if err != nil {
		totalTransactions = 0
		totalVolume = sql.NullString{String: "0", Valid: true}
		highRiskTransactions = 0
	}

	// Get KYC status
	var kycStatus string
	var kycLevel int
	s.db.QueryRowContext(ctx,
		"SELECT status, level FROM kyc WHERE customer_id = $1 ORDER BY created_at DESC LIMIT 1",
		customerID).Scan(&kycStatus, &kycLevel)

	// Calculate risk score and factors
	factors := []RiskFactor{}
	riskScore := 0.0
	riskLevel := RiskLevelLow

	// Factor 1: Transaction volume
	volume, _ := decimal.NewFromString(totalVolume.String)
	if volume.GreaterThan(decimal.NewFromInt(10000000)) { // > 10M
		factors = append(factors, RiskFactor{
			Factor:      "high_volume",
			Category:    "transactional",
			Severity:    RiskLevelMedium,
			Score:       20.0,
			Description: "Customer has high transaction volume in last 90 days",
		})
		riskScore += 20.0
	}

	// Factor 2: High value transactions
	if highRiskTransactions > 5 {
		factors = append(factors, RiskFactor{
			Factor:      "high_value_transactions",
			Category:    "transactional",
			Severity:    RiskLevelHigh,
			Score:       30.0,
			Description: "Multiple high-value transactions detected",
		})
		riskScore += 30.0
	}

	// Factor 3: KYC level
	if kycLevel < 2 {
		factors = append(factors, RiskFactor{
			Factor:      "low_kyc_level",
			Category:    "profile",
			Severity:    RiskLevelMedium,
			Score:       15.0,
			Description: "Customer has basic KYC level only",
		})
		riskScore += 15.0
	}

	// Factor 4: KYC status
	if kycStatus == "rejected" || kycStatus == "suspended" {
		factors = append(factors, RiskFactor{
			Factor:      "kyc_issues",
			Category:    "profile",
			Severity:    RiskLevelCritical,
			Score:       50.0,
			Description: "Customer has KYC verification issues",
		})
		riskScore += 50.0
	}

	// Determine overall risk level
	if riskScore >= 60 {
		riskLevel = RiskLevelCritical
	} else if riskScore >= 40 {
		riskLevel = RiskLevelHigh
	} else if riskScore >= 20 {
		riskLevel = RiskLevelMedium
	}

	nextAssessment := time.Now().AddDate(0, 3, 0) // 3 months from now

	assessment := &CustomerRiskAssessment{
		ID:               idgen.New(),
		CustomerID:       customerID,
		CustomerName:     customerName,
		OverallRiskLevel: riskLevel,
		RiskScore:        riskScore,
		Factors:          factors,
		LastAssessedAt:   time.Now(),
		NextAssessmentAt: &nextAssessment,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	return assessment, nil
}
