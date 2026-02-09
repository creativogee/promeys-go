package plan

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
)

// create inserts a new plan into the database.
func (s *Service) create(ctx context.Context, params CreatePlanParams) (*Plan, error) {
	planID := idgen.New()

	query := `
		INSERT INTO plan (
			id, category, code, name, description, monthly_fee, yearly_fee,
			currency, features, metadata, cta_text, cta_link, display_order,
			is_active
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13,
			true
		)
		RETURNING id, category, code, name, description, monthly_fee, yearly_fee,
			currency, features, metadata, cta_text, cta_link, display_order,
			is_active, created_at, updated_at
	`

	var p Plan
	err := s.db.QueryRowContext(ctx, query,
		planID,
		params.Type,
		params.Code,
		params.Name,
		params.Description,
		params.MonthlyPrice,
		params.YearlyPrice,
		params.Currency,
		params.Features,
		params.Metadata,
		params.CTAText,
		params.CTALink,
		params.DisplayOrder,
	).Scan(
		&p.ID,
		&p.Type,
		&p.Code,
		&p.Name,
		&p.Description,
		&p.MonthlyPrice,
		&p.YearlyPrice,
		&p.Currency,
		&p.Features,
		&p.Metadata,
		&p.CTAText,
		&p.CTALink,
		&p.DisplayOrder,
		&p.IsActive,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			return nil, ErrPlanAlreadyExists
		}
		return nil, err
	}

	return &p, nil
}

// get retrieves a plan by ID.
func (s *Service) get(ctx context.Context, id string) (*Plan, error) {
	query := `
		SELECT id, category, code, name, description, monthly_fee, yearly_fee,
			currency, features, metadata, cta_text, cta_link, display_order,
			is_active, created_at, updated_at
		FROM plan
		WHERE id = $1
	`

	var p Plan
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID,
		&p.Type,
		&p.Code,
		&p.Name,
		&p.Description,
		&p.MonthlyPrice,
		&p.YearlyPrice,
		&p.Currency,
		&p.Features,
		&p.Metadata,
		&p.CTAText,
		&p.CTALink,
		&p.DisplayOrder,
		&p.IsActive,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPlanNotFound
		}
		return nil, err
	}

	return &p, nil
}

// getByCode retrieves a plan by code.
func (s *Service) getByCode(ctx context.Context, code PlanCode) (*Plan, error) {
	query := `
		SELECT id, category, code, name, description, monthly_fee, yearly_fee,
			currency, features, metadata, cta_text, cta_link, display_order,
			is_active, created_at, updated_at
		FROM plan
		WHERE code = $1
	`

	var p Plan
	err := s.db.QueryRowContext(ctx, query, code).Scan(
		&p.ID,
		&p.Type,
		&p.Code,
		&p.Name,
		&p.Description,
		&p.MonthlyPrice,
		&p.YearlyPrice,
		&p.Currency,
		&p.Features,
		&p.Metadata,
		&p.CTAText,
		&p.CTALink,
		&p.DisplayOrder,
		&p.IsActive,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPlanNotFound
		}
		return nil, err
	}

	return &p, nil
}

// list retrieves a paginated list of plans.
func (s *Service) list(ctx context.Context, filter Filter) ([]Plan, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.Type != nil {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argIdx))
		args = append(args, *filter.Type)
		argIdx++
	}

	if filter.Code != nil {
		conditions = append(conditions, fmt.Sprintf("code = $%d", argIdx))
		args = append(args, *filter.Code)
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
	countQuery := "SELECT COUNT(*) FROM plan " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, category, code, name, description, monthly_fee, yearly_fee,
			currency, features, metadata, cta_text, cta_link, display_order,
			is_active, created_at, updated_at
		FROM plan
		%s
		ORDER BY display_order ASC, created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var plans []Plan
	for rows.Next() {
		var p Plan
		if err := rows.Scan(
			&p.ID,
			&p.Type,
			&p.Code,
			&p.Name,
			&p.Description,
			&p.MonthlyPrice,
			&p.YearlyPrice,
			&p.Currency,
			&p.Features,
			&p.Metadata,
			&p.CTAText,
			&p.CTALink,
			&p.DisplayOrder,
			&p.IsActive,
			&p.CreatedAt,
			&p.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		plans = append(plans, p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return plans, total, nil
}

// listActive retrieves all active plans by type.
func (s *Service) listActive(ctx context.Context, planType PlanType) ([]Plan, error) {
	query := `
		SELECT id, category, code, name, description, monthly_fee, yearly_fee,
			currency, features, metadata, cta_text, cta_link, display_order,
			is_active, created_at, updated_at
		FROM plan
		WHERE category = $1 AND is_active = true
		ORDER BY display_order ASC
	`

	rows, err := s.db.QueryContext(ctx, query, planType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plans []Plan
	for rows.Next() {
		var p Plan
		if err := rows.Scan(
			&p.ID,
			&p.Type,
			&p.Code,
			&p.Name,
			&p.Description,
			&p.MonthlyPrice,
			&p.YearlyPrice,
			&p.Currency,
			&p.Features,
			&p.Metadata,
			&p.CTAText,
			&p.CTALink,
			&p.DisplayOrder,
			&p.IsActive,
			&p.CreatedAt,
			&p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		plans = append(plans, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return plans, nil
}

// update updates a plan.
func (s *Service) update(ctx context.Context, id string, params UpdatePlanParams) (*Plan, error) {
	var setClauses []string
	var args []any
	argIdx := 1

	if params.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *params.Name)
		argIdx++
	}

	if params.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *params.Description)
		argIdx++
	}

	if params.MonthlyPrice != nil {
		setClauses = append(setClauses, fmt.Sprintf("monthly_fee = $%d", argIdx))
		args = append(args, *params.MonthlyPrice)
		argIdx++
	}

	if params.YearlyPrice != nil {
		setClauses = append(setClauses, fmt.Sprintf("yearly_fee = $%d", argIdx))
		args = append(args, *params.YearlyPrice)
		argIdx++
	}

	if params.Features != nil {
		setClauses = append(setClauses, fmt.Sprintf("features = $%d", argIdx))
		args = append(args, params.Features)
		argIdx++
	}

	if params.Metadata != nil {
		setClauses = append(setClauses, fmt.Sprintf("metadata = $%d", argIdx))
		args = append(args, params.Metadata)
		argIdx++
	}

	if params.CTAText != nil {
		setClauses = append(setClauses, fmt.Sprintf("cta_text = $%d", argIdx))
		args = append(args, *params.CTAText)
		argIdx++
	}

	if params.CTALink != nil {
		setClauses = append(setClauses, fmt.Sprintf("cta_link = $%d", argIdx))
		args = append(args, *params.CTALink)
		argIdx++
	}

	if params.DisplayOrder != nil {
		setClauses = append(setClauses, fmt.Sprintf("display_order = $%d", argIdx))
		args = append(args, *params.DisplayOrder)
		argIdx++
	}

	if params.IsActive != nil {
		setClauses = append(setClauses, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *params.IsActive)
		argIdx++
	}

	if len(setClauses) == 0 {
		return s.get(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE plan
		SET %s
		WHERE id = $%d
		RETURNING id, category, code, name, description, monthly_fee, yearly_fee,
			currency, features, metadata, cta_text, cta_link, display_order,
			is_active, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIdx)

	var p Plan
	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&p.ID,
		&p.Type,
		&p.Code,
		&p.Name,
		&p.Description,
		&p.MonthlyPrice,
		&p.YearlyPrice,
		&p.Currency,
		&p.Features,
		&p.Metadata,
		&p.CTAText,
		&p.CTALink,
		&p.DisplayOrder,
		&p.IsActive,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPlanNotFound
		}
		return nil, err
	}

	return &p, nil
}

// delete soft deletes a plan by setting is_active to false.
func (s *Service) delete(ctx context.Context, id string) error {
	// Check if plan has active subscriptions
	var count int
	checkQuery := `SELECT COUNT(*) FROM subscription WHERE pricing_tier_id = $1 AND status = 'active'`
	if err := s.db.QueryRowContext(ctx, checkQuery, id).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return ErrPlanInUse
	}

	query := `UPDATE plan SET is_active = false, updated_at = NOW() WHERE id = $1`
	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrPlanNotFound
	}

	return nil
}
