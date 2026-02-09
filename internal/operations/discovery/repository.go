package discovery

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

// createFeatured inserts a new featured business into the database.
func (s *Service) createFeatured(ctx context.Context, params CreateFeaturedParams) (*FeaturedBusiness, error) {
	id := idgen.New()

	// Default confidence score if not provided
	confidenceScore := params.ConfidenceScore
	if confidenceScore.IsZero() {
		confidenceScore = decimal.NewFromFloat(0.90)
	}

	query := `
		INSERT INTO featured_business (
			id, business_id, business_name, business_category, confidence_score,
			thumbnail, display_order, is_active, metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, TRUE, $8
		)
		RETURNING id, business_id, business_name, business_category, confidence_score,
			thumbnail, display_order, is_active, metadata, created_at, updated_at
	`

	var fb FeaturedBusiness
	err := s.db.QueryRowContext(ctx, query,
		id, params.BusinessID, params.BusinessName, params.BusinessCategory, confidenceScore,
		params.Thumbnail, params.DisplayOrder, params.Metadata,
	).Scan(
		&fb.ID,
		&fb.BusinessID,
		&fb.BusinessName,
		&fb.BusinessCategory,
		&fb.ConfidenceScore,
		&fb.Thumbnail,
		&fb.DisplayOrder,
		&fb.IsActive,
		&fb.Metadata,
		&fb.CreatedAt,
		&fb.UpdatedAt,
	)
	if err != nil {
		// Check for unique constraint violation
		if strings.Contains(err.Error(), "uq_featured_business") {
			return nil, ErrFeaturedAlreadyExists
		}
		return nil, err
	}

	return &fb, nil
}

// getFeatured retrieves a featured business by ID.
func (s *Service) getFeatured(ctx context.Context, id string) (*FeaturedBusiness, error) {
	query := `
		SELECT id, business_id, business_name, business_category, confidence_score,
			thumbnail, display_order, is_active, metadata, created_at, updated_at
		FROM featured_business
		WHERE id = $1
	`

	var fb FeaturedBusiness
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&fb.ID,
		&fb.BusinessID,
		&fb.BusinessName,
		&fb.BusinessCategory,
		&fb.ConfidenceScore,
		&fb.Thumbnail,
		&fb.DisplayOrder,
		&fb.IsActive,
		&fb.Metadata,
		&fb.CreatedAt,
		&fb.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrFeaturedNotFound
		}
		return nil, err
	}

	return &fb, nil
}

// listFeatured retrieves a paginated list of featured businesses.
func (s *Service) listFeatured(ctx context.Context, filter FeaturedFilter) ([]FeaturedBusiness, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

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
	countQuery := "SELECT COUNT(*) FROM featured_business " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, business_id, business_name, business_category, confidence_score,
			thumbnail, display_order, is_active, metadata, created_at, updated_at
		FROM featured_business
		%s
		ORDER BY display_order ASC, updated_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var featured []FeaturedBusiness
	for rows.Next() {
		var fb FeaturedBusiness
		if err := rows.Scan(
			&fb.ID,
			&fb.BusinessID,
			&fb.BusinessName,
			&fb.BusinessCategory,
			&fb.ConfidenceScore,
			&fb.Thumbnail,
			&fb.DisplayOrder,
			&fb.IsActive,
			&fb.Metadata,
			&fb.CreatedAt,
			&fb.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		featured = append(featured, fb)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return featured, total, nil
}

// listActiveFeatured retrieves active featured businesses ordered by display order.
func (s *Service) listActiveFeatured(ctx context.Context) ([]FeaturedBusiness, error) {
	query := `
		SELECT id, business_id, business_name, business_category, confidence_score,
			thumbnail, display_order, is_active, metadata, created_at, updated_at
		FROM featured_business
		WHERE is_active = TRUE
		ORDER BY display_order ASC, updated_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var featured []FeaturedBusiness
	for rows.Next() {
		var fb FeaturedBusiness
		if err := rows.Scan(
			&fb.ID,
			&fb.BusinessID,
			&fb.BusinessName,
			&fb.BusinessCategory,
			&fb.ConfidenceScore,
			&fb.Thumbnail,
			&fb.DisplayOrder,
			&fb.IsActive,
			&fb.Metadata,
			&fb.CreatedAt,
			&fb.UpdatedAt,
		); err != nil {
			return nil, err
		}
		featured = append(featured, fb)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return featured, nil
}

// listBusinessesAtLocation returns businesses whose active polygon contains the given coordinates.
func (s *Service) listBusinessesAtLocation(ctx context.Context, latitude, longitude float64) ([]BusinessAtLocation, error) {
	const q = `
		SELECT business_id, business_name, polygon_id, polygon_name, business_category, confidence_score
		FROM find_businesses_at_location($1, $2)
	`
	rows, err := s.db.QueryContext(ctx, q, latitude, longitude)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []BusinessAtLocation
	for rows.Next() {
		var (
			b   BusinessAtLocation
			cat sql.NullString
		)
		if err := rows.Scan(
			&b.BusinessID,
			&b.BusinessName,
			&b.PolygonID,
			&b.PolygonName,
			&cat,
			&b.ConfidenceScore,
		); err != nil {
			return nil, err
		}
		if cat.Valid {
			b.BusinessCategory = cat.String
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// updateFeatured updates a featured business.
func (s *Service) updateFeatured(ctx context.Context, id string, params UpdateFeaturedParams) (*FeaturedBusiness, error) {
	var setClauses []string
	var args []any
	argIdx := 1

	if params.BusinessName != nil {
		setClauses = append(setClauses, fmt.Sprintf("business_name = $%d", argIdx))
		args = append(args, *params.BusinessName)
		argIdx++
	}

	if params.BusinessCategory != nil {
		setClauses = append(setClauses, fmt.Sprintf("business_category = $%d", argIdx))
		args = append(args, *params.BusinessCategory)
		argIdx++
	}

	if params.ConfidenceScore != nil {
		setClauses = append(setClauses, fmt.Sprintf("confidence_score = $%d", argIdx))
		args = append(args, *params.ConfidenceScore)
		argIdx++
	}

	if params.Thumbnail != nil {
		setClauses = append(setClauses, fmt.Sprintf("thumbnail = $%d", argIdx))
		args = append(args, *params.Thumbnail)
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

	if params.Metadata != nil {
		setClauses = append(setClauses, fmt.Sprintf("metadata = $%d", argIdx))
		args = append(args, params.Metadata)
		argIdx++
	}

	if len(setClauses) == 0 {
		return s.getFeatured(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE featured_business
		SET %s
		WHERE id = $%d
		RETURNING id, business_id, business_name, business_category, confidence_score,
			thumbnail, display_order, is_active, metadata, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIdx)

	var fb FeaturedBusiness
	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&fb.ID,
		&fb.BusinessID,
		&fb.BusinessName,
		&fb.BusinessCategory,
		&fb.ConfidenceScore,
		&fb.Thumbnail,
		&fb.DisplayOrder,
		&fb.IsActive,
		&fb.Metadata,
		&fb.CreatedAt,
		&fb.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrFeaturedNotFound
		}
		return nil, err
	}

	return &fb, nil
}

// deleteFeatured deletes a featured business.
func (s *Service) deleteFeatured(ctx context.Context, id string) error {
	query := `DELETE FROM featured_business WHERE id = $1`
	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrFeaturedNotFound
	}

	return nil
}

// logPopularity inserts a popularity log entry.
func (s *Service) logPopularity(ctx context.Context, params LogPopularityParams) error {
	id := idgen.New()

	// Default score if not provided
	score := params.Score
	if score.IsZero() {
		score = decimal.NewFromInt(1)
	}

	metadata := params.Metadata
	if len(metadata) == 0 {
		metadata = json.RawMessage(`{}`)
	}

	query := `
		INSERT INTO popularity_log (id, business_id, customer_id, score, source, metadata)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := s.db.ExecContext(ctx, query,
		id, params.BusinessID, params.CustomerID, score, params.Source, metadata,
	)
	return err
}

// getBusinessPopularity gets the total popularity score for a business within a time range.
func (s *Service) getBusinessPopularity(ctx context.Context, businessID string, from, to time.Time) (decimal.Decimal, error) {
	query := `
		SELECT COALESCE(SUM(score), 0)
		FROM popularity_log
		WHERE business_id = $1 AND created_at >= $2 AND created_at <= $3
	`

	var total decimal.Decimal
	if err := s.db.QueryRowContext(ctx, query, businessID, from, to).Scan(&total); err != nil {
		return decimal.Zero, err
	}

	return total, nil
}

// getTopBusinesses retrieves top businesses for a specific date.
func (s *Service) getTopBusinesses(ctx context.Context, filter TopBusinessFilter) ([]TopBusiness, error) {
	date := filter.GetDate()

	query := `
		SELECT id, business_id, business_name, business_category, confidence_score,
			popularity_score, rank, calculated_for, metadata, created_at, updated_at
		FROM top_business
		WHERE calculated_for = $1
		ORDER BY rank ASC
		LIMIT $2
	`

	rows, err := s.db.QueryContext(ctx, query, date.Format("2006-01-02"), filter.GetLimit())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var businesses []TopBusiness
	for rows.Next() {
		var tb TopBusiness
		if err := rows.Scan(
			&tb.ID,
			&tb.BusinessID,
			&tb.BusinessName,
			&tb.BusinessCategory,
			&tb.ConfidenceScore,
			&tb.PopularityScore,
			&tb.Rank,
			&tb.CalculatedFor,
			&tb.Metadata,
			&tb.CreatedAt,
			&tb.UpdatedAt,
		); err != nil {
			return nil, err
		}
		businesses = append(businesses, tb)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return businesses, nil
}

// getBusinessRank retrieves the rank for a specific business on a date.
func (s *Service) getBusinessRank(ctx context.Context, businessID string, date time.Time) (*TopBusiness, error) {
	query := `
		SELECT id, business_id, business_name, business_category, confidence_score,
			popularity_score, rank, calculated_for, metadata, created_at, updated_at
		FROM top_business
		WHERE business_id = $1 AND calculated_for = $2
	`

	var tb TopBusiness
	err := s.db.QueryRowContext(ctx, query, businessID, date.Format("2006-01-02")).Scan(
		&tb.ID,
		&tb.BusinessID,
		&tb.BusinessName,
		&tb.BusinessCategory,
		&tb.ConfidenceScore,
		&tb.PopularityScore,
		&tb.Rank,
		&tb.CalculatedFor,
		&tb.Metadata,
		&tb.CreatedAt,
		&tb.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTopBusinessNotFound
		}
		return nil, err
	}

	return &tb, nil
}

// calculateAndStoreTopBusinesses calculates and stores top business rankings for a date.
func (s *Service) calculateAndStoreTopBusinesses(ctx context.Context, date time.Time, limit int) error {
	// Calculate scores from last 30 days of popularity logs
	from := date.AddDate(0, 0, -30)

	// Get top businesses by popularity score
	query := `
		WITH business_scores AS (
			SELECT
				pl.business_id,
				b.name as business_name,
				b.category as business_category,
				COALESCE(SUM(pl.score), 0) as total_score
			FROM popularity_log pl
			JOIN business b ON b.id = pl.business_id
			WHERE pl.created_at >= $1 AND pl.created_at <= $2
				AND b.status = 'active'
			GROUP BY pl.business_id, b.name, b.category
			ORDER BY total_score DESC
			LIMIT $3
		)
		INSERT INTO top_business (
			id, business_id, business_name, business_category, confidence_score,
			popularity_score, rank, calculated_for, metadata
		)
		SELECT
			generate_ulid(),
			business_id,
			business_name,
			business_category,
			0.90,
			total_score,
			ROW_NUMBER() OVER (ORDER BY total_score DESC),
			$4,
			'{}'::jsonb
		FROM business_scores
		ON CONFLICT (calculated_for, business_id)
		DO UPDATE SET
			popularity_score = EXCLUDED.popularity_score,
			rank = EXCLUDED.rank,
			updated_at = NOW()
	`

	_, err := s.db.ExecContext(ctx, query, from, date, limit, date.Format("2006-01-02"))
	return err
}
