package polygon

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
)

// Default SLA deadline for approvals (48 hours).
const defaultSLAHours = 48

// create inserts a new polygon into the database.
func (s *Service) create(ctx context.Context, params CreateParams, areaSquareMeters float64) (*Polygon, error) {
	id := idgen.New()

	query := `
		INSERT INTO polygon (
			id, business_id, geometry, name, country, area_square_meters,
			parent_id, allow_overlaps, is_active
		) VALUES (
			$1, $2, ST_GeomFromGeoJSON($3), $4, $5, $6, $7, FALSE, TRUE
		)
		RETURNING id, business_id, ST_AsGeoJSON(geometry)::text, name, country, area_square_meters,
			max_area_square_meters, parent_id, last_approved_edit_at, allow_overlaps,
			physically_verified, verified_at, verified_by, verification_notes, is_active, created_at, updated_at
	`

	var p Polygon
	err := s.db.QueryRowContext(ctx, query,
		id, params.BusinessID, params.Geometry.String(), params.Name, params.Country, areaSquareMeters, params.ParentID,
	).Scan(
		&p.ID, &p.BusinessID, &p.Geometry, &p.Name, &p.Country, &p.AreaSquareMeters,
		&p.MaxAreaSquareMeters, &p.ParentID, &p.LastApprovedEditAt, &p.AllowOverlaps,
		&p.PhysicallyVerified, &p.VerifiedAt, &p.VerifiedBy, &p.VerificationNotes, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "uq_polygon_business") {
			return nil, ErrPolygonAlreadyExists
		}
		if strings.Contains(err.Error(), "Polygon area cannot exceed 100,000 square meters") {
			return nil, ErrAreaExceedsMax
		}
		if strings.Contains(err.Error(), "Polygon cannot have more than 1000 vertices") {
			return nil, ErrInvalidGeometry
		}
		return nil, err
	}

	return &p, nil
}

// get retrieves a polygon by ID.
func (s *Service) get(ctx context.Context, id string) (*Polygon, error) {
	query := `
		SELECT id, business_id, ST_AsGeoJSON(geometry)::text, name, country, area_square_meters,
			max_area_square_meters, parent_id, last_approved_edit_at, allow_overlaps,
			physically_verified, verified_at, verified_by, verification_notes, is_active, created_at, updated_at
		FROM polygon
		WHERE id = $1
	`

	var p Polygon
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID, &p.BusinessID, &p.Geometry, &p.Name, &p.Country, &p.AreaSquareMeters,
		&p.MaxAreaSquareMeters, &p.ParentID, &p.LastApprovedEditAt, &p.AllowOverlaps,
		&p.PhysicallyVerified, &p.VerifiedAt, &p.VerifiedBy, &p.VerificationNotes, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPolygonNotFound
		}
		return nil, err
	}

	return &p, nil
}

// getByBusiness retrieves a polygon by business ID.
func (s *Service) getByBusiness(ctx context.Context, businessID string) (*Polygon, error) {
	query := `
		SELECT id, business_id, ST_AsGeoJSON(geometry)::text, name, country, area_square_meters,
			max_area_square_meters, parent_id, last_approved_edit_at, allow_overlaps,
			physically_verified, verified_at, verified_by, verification_notes, is_active, created_at, updated_at
		FROM polygon
		WHERE business_id = $1 AND is_active = TRUE
	`

	var p Polygon
	err := s.db.QueryRowContext(ctx, query, businessID).Scan(
		&p.ID, &p.BusinessID, &p.Geometry, &p.Name, &p.Country, &p.AreaSquareMeters,
		&p.MaxAreaSquareMeters, &p.ParentID, &p.LastApprovedEditAt, &p.AllowOverlaps,
		&p.PhysicallyVerified, &p.VerifiedAt, &p.VerifiedBy, &p.VerificationNotes, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPolygonNotFound
		}
		return nil, err
	}

	return &p, nil
}

// list retrieves a paginated list of polygons.
func (s *Service) list(ctx context.Context, filter Filter) ([]Polygon, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.BusinessID != nil {
		conditions = append(conditions, fmt.Sprintf("business_id = $%d", argIdx))
		args = append(args, *filter.BusinessID)
		argIdx++
	}

	if filter.Country != nil {
		conditions = append(conditions, fmt.Sprintf("country = $%d", argIdx))
		args = append(args, *filter.Country)
		argIdx++
	}

	if filter.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *filter.IsActive)
		argIdx++
	}

	if filter.ParentID != nil {
		conditions = append(conditions, fmt.Sprintf("parent_id = $%d", argIdx))
		args = append(args, *filter.ParentID)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM polygon " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, business_id, ST_AsGeoJSON(geometry)::text, name, country, area_square_meters,
			max_area_square_meters, parent_id, last_approved_edit_at, allow_overlaps,
			physically_verified, verified_at, verified_by, verification_notes, is_active, created_at, updated_at
		FROM polygon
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

	var polygons []Polygon
	for rows.Next() {
		var p Polygon
		if err := rows.Scan(
			&p.ID, &p.BusinessID, &p.Geometry, &p.Name, &p.Country, &p.AreaSquareMeters,
			&p.MaxAreaSquareMeters, &p.ParentID, &p.LastApprovedEditAt, &p.AllowOverlaps,
			&p.PhysicallyVerified, &p.VerifiedAt, &p.VerifiedBy, &p.VerificationNotes, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		polygons = append(polygons, p)
	}

	return polygons, total, nil
}

// updateName updates only the polygon name.
func (s *Service) updateName(ctx context.Context, id string, name string) error {
	query := `UPDATE polygon SET name = $2, updated_at = NOW() WHERE id = $1`
	_, err := s.db.ExecContext(ctx, query, id, name)
	return err
}

// applyApprovedGeometry applies an approved geometry change.
func (s *Service) applyApprovedGeometry(ctx context.Context, polygonID, geometry string, areaSquareMeters float64) error {
	query := `
		UPDATE polygon
		SET geometry = ST_GeomFromGeoJSON($2),
			area_square_meters = $3,
			last_approved_edit_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
	`
	_, err := s.db.ExecContext(ctx, query, polygonID, geometry, areaSquareMeters)
	return err
}

// softDelete sets is_active to false.
func (s *Service) softDelete(ctx context.Context, id string) error {
	query := `UPDATE polygon SET is_active = FALSE, updated_at = NOW() WHERE id = $1`
	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrPolygonNotFound
	}

	return nil
}

// calculateArea calculates the area of a geometry in square meters using PostGIS.
func (s *Service) calculateArea(ctx context.Context, geometry GeoJSONString) (float64, error) {
	query := `SELECT ST_Area(ST_GeomFromGeoJSON($1)::geography)`
	var area float64
	err := s.db.QueryRowContext(ctx, query, geometry.String()).Scan(&area)
	return area, err
}

// validateGeometry validates that a GeoJSON string is a valid polygon.
func (s *Service) validateGeometry(ctx context.Context, geometry GeoJSONString) error {
	query := `SELECT ST_IsValid(ST_GeomFromGeoJSON($1))`
	var isValid bool
	err := s.db.QueryRowContext(ctx, query, geometry.String()).Scan(&isValid)
	if err != nil {
		return ErrInvalidGeometry
	}
	if !isValid {
		return ErrInvalidGeometry
	}
	return nil
}

// checkOverlap checks if a geometry overlaps with existing polygons.
func (s *Service) checkOverlap(ctx context.Context, geometry GeoJSONString, excludePolygonID *string) (bool, error) {
	var query string
	var args []any

	if excludePolygonID != nil {
		query = `
			SELECT EXISTS(
				SELECT 1 FROM polygon
				WHERE is_active = TRUE
					AND id != $2
					AND allow_overlaps = FALSE
					AND ST_Intersects(geometry, ST_GeomFromGeoJSON($1))
			)
		`
		args = []any{geometry.String(), *excludePolygonID}
	} else {
		query = `
			SELECT EXISTS(
				SELECT 1 FROM polygon
				WHERE is_active = TRUE
					AND allow_overlaps = FALSE
					AND ST_Intersects(geometry, ST_GeomFromGeoJSON($1))
			)
		`
		args = []any{geometry.String()}
	}

	var overlaps bool
	err := s.db.QueryRowContext(ctx, query, args...).Scan(&overlaps)
	return overlaps, err
}

// createHistory records a polygon area change.
func (s *Service) createHistory(ctx context.Context, polygonID string, areaSquareMeters float64) error {
	id := idgen.New()
	query := `INSERT INTO polygon_history (id, polygon_id, area_square_meters) VALUES ($1, $2, $3)`
	_, err := s.db.ExecContext(ctx, query, id, polygonID, areaSquareMeters)
	return err
}

// getHistory retrieves the history for a polygon.
func (s *Service) getHistory(ctx context.Context, polygonID string) ([]History, error) {
	query := `
		SELECT id, polygon_id, area_square_meters, created_at
		FROM polygon_history
		WHERE polygon_id = $1
		ORDER BY created_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query, polygonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []History
	for rows.Next() {
		var h History
		if err := rows.Scan(&h.ID, &h.PolygonID, &h.AreaSquareMeters, &h.CreatedAt); err != nil {
			return nil, err
		}
		history = append(history, h)
	}

	return history, nil
}

// createApproval creates an approval request.
func (s *Service) createApproval(ctx context.Context, params CreateApprovalParams) (*Approval, error) {
	id := idgen.New()
	slaDeadline := time.Now().Add(defaultSLAHours * time.Hour)

	query := `
		INSERT INTO polygon_approval (
			id, polygon_id, business_id, requested_geometry, country, status, sla_deadline
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		)
		RETURNING id, polygon_id, business_id, ST_AsGeoJSON(requested_geometry)::text, country, status, sla_deadline,
			approved_at, approved_by, rejection_reason, created_at, updated_at
	`

	var a Approval
	err := s.db.QueryRowContext(ctx, query,
		id, params.PolygonID, params.BusinessID, params.RequestedGeometry.String(), params.Country, ApprovalStatusPending, slaDeadline,
	).Scan(
		&a.ID, &a.PolygonID, &a.BusinessID, &a.RequestedGeometry, &a.Country, &a.Status, &a.SLADeadline,
		&a.ApprovedAt, &a.ApprovedBy, &a.RejectionReason, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &a, nil
}

// getApproval retrieves an approval by ID.
func (s *Service) getApproval(ctx context.Context, id string) (*Approval, error) {
	query := `
		SELECT id, polygon_id, business_id, ST_AsGeoJSON(requested_geometry)::text, country, status, sla_deadline,
			approved_at, approved_by, rejection_reason, created_at, updated_at
		FROM polygon_approval
		WHERE id = $1
	`

	var a Approval
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&a.ID, &a.PolygonID, &a.BusinessID, &a.RequestedGeometry, &a.Country, &a.Status, &a.SLADeadline,
		&a.ApprovedAt, &a.ApprovedBy, &a.RejectionReason, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrApprovalNotFound
		}
		return nil, err
	}

	return &a, nil
}

// hasPendingApproval checks if a polygon has a pending approval.
func (s *Service) hasPendingApproval(ctx context.Context, polygonID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM polygon_approval WHERE polygon_id = $1 AND status = 'pending')`
	var exists bool
	err := s.db.QueryRowContext(ctx, query, polygonID).Scan(&exists)
	return exists, err
}

// listApprovals retrieves a paginated list of approvals.
func (s *Service) listApprovals(ctx context.Context, filter ApprovalFilter) ([]Approval, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.BusinessID != nil {
		conditions = append(conditions, fmt.Sprintf("business_id = $%d", argIdx))
		args = append(args, *filter.BusinessID)
		argIdx++
	}

	if filter.PolygonID != nil {
		conditions = append(conditions, fmt.Sprintf("polygon_id = $%d", argIdx))
		args = append(args, *filter.PolygonID)
		argIdx++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM polygon_approval " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page (ST_AsGeoJSON so Scan into GeoJSONResponse matches NestJS/clients)
	query := fmt.Sprintf(`
		SELECT id, polygon_id, business_id, ST_AsGeoJSON(requested_geometry)::text, country, status, sla_deadline,
			approved_at, approved_by, rejection_reason, created_at, updated_at
		FROM polygon_approval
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

	var approvals []Approval
	for rows.Next() {
		var a Approval
		if err := rows.Scan(
			&a.ID, &a.PolygonID, &a.BusinessID, &a.RequestedGeometry, &a.Country, &a.Status, &a.SLADeadline,
			&a.ApprovedAt, &a.ApprovedBy, &a.RejectionReason, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		approvals = append(approvals, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if approvals == nil {
		approvals = []Approval{}
	}

	return approvals, total, nil
}

// processApproval updates an approval status.
func (s *Service) processApproval(ctx context.Context, params ProcessApprovalParams) (*Approval, error) {
	var status ApprovalStatus
	if params.Approved {
		status = ApprovalStatusApproved
	} else {
		status = ApprovalStatusRejected
	}

	query := `
		UPDATE polygon_approval
		SET status = $2, approved_by = $3, approved_at = NOW(), rejection_reason = $4, updated_at = NOW()
		WHERE id = $1 AND status = 'pending'
		RETURNING id, polygon_id, business_id, ST_AsGeoJSON(requested_geometry)::text, country, status, sla_deadline,
			approved_at, approved_by, rejection_reason, created_at, updated_at
	`

	var a Approval
	err := s.db.QueryRowContext(ctx, query, params.ApprovalID, status, params.ApprovedBy, params.RejectionReason).Scan(
		&a.ID, &a.PolygonID, &a.BusinessID, &a.RequestedGeometry, &a.Country, &a.Status, &a.SLADeadline,
		&a.ApprovedAt, &a.ApprovedBy, &a.RejectionReason, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrApprovalAlreadyProcessed
		}
		return nil, err
	}

	return &a, nil
}

// createVerificationRequest creates a verification request.
func (s *Service) createVerificationRequest(ctx context.Context, params RequestVerificationParams) (*VerificationRequest, error) {
	id := idgen.New()

	query := `
		INSERT INTO polygon_verification_request (
			id, polygon_id, business_id, status, preferred_date, contact_phone, additional_notes
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		)
		RETURNING id, polygon_id, business_id, status, preferred_date, contact_phone, additional_notes,
			assigned_agent_id, scheduled_at, estimated_processing_time, created_at, updated_at
	`

	var vr VerificationRequest
	err := s.db.QueryRowContext(ctx, query,
		id, params.PolygonID, params.BusinessID, VerificationRequestStatusPending,
		params.PreferredDate, params.ContactPhone, params.AdditionalNotes,
	).Scan(
		&vr.ID, &vr.PolygonID, &vr.BusinessID, &vr.Status, &vr.PreferredDate, &vr.ContactPhone, &vr.AdditionalNotes,
		&vr.AssignedAgentID, &vr.ScheduledAt, &vr.EstimatedProcessingTime, &vr.CreatedAt, &vr.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &vr, nil
}

// getVerificationRequest retrieves a verification request by ID.
func (s *Service) getVerificationRequest(ctx context.Context, id string) (*VerificationRequest, error) {
	query := `
		SELECT id, polygon_id, business_id, status, preferred_date, contact_phone, additional_notes,
			assigned_agent_id, scheduled_at, estimated_processing_time, created_at, updated_at
		FROM polygon_verification_request
		WHERE id = $1
	`

	var vr VerificationRequest
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&vr.ID, &vr.PolygonID, &vr.BusinessID, &vr.Status, &vr.PreferredDate, &vr.ContactPhone, &vr.AdditionalNotes,
		&vr.AssignedAgentID, &vr.ScheduledAt, &vr.EstimatedProcessingTime, &vr.CreatedAt, &vr.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrVerificationNotFound
		}
		return nil, err
	}

	return &vr, nil
}

// listVerificationRequests retrieves verification requests.
func (s *Service) listVerificationRequests(ctx context.Context, filter VerificationRequestFilter) ([]VerificationRequest, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.BusinessID != nil {
		conditions = append(conditions, fmt.Sprintf("business_id = $%d", argIdx))
		args = append(args, *filter.BusinessID)
		argIdx++
	}

	if filter.PolygonID != nil {
		conditions = append(conditions, fmt.Sprintf("polygon_id = $%d", argIdx))
		args = append(args, *filter.PolygonID)
		argIdx++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}

	if filter.AgentID != nil {
		conditions = append(conditions, fmt.Sprintf("assigned_agent_id = $%d", argIdx))
		args = append(args, *filter.AgentID)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM polygon_verification_request " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, polygon_id, business_id, status, preferred_date, contact_phone, additional_notes,
			assigned_agent_id, scheduled_at, estimated_processing_time, created_at, updated_at
		FROM polygon_verification_request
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

	var requests []VerificationRequest
	for rows.Next() {
		var vr VerificationRequest
		if err := rows.Scan(
			&vr.ID, &vr.PolygonID, &vr.BusinessID, &vr.Status, &vr.PreferredDate, &vr.ContactPhone, &vr.AdditionalNotes,
			&vr.AssignedAgentID, &vr.ScheduledAt, &vr.EstimatedProcessingTime, &vr.CreatedAt, &vr.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		requests = append(requests, vr)
	}

	return requests, total, nil
}

// assignVerificationAgent assigns an agent to a verification request.
func (s *Service) assignVerificationAgent(ctx context.Context, params AssignAgentParams) error {
	query := `
		UPDATE polygon_verification_request
		SET assigned_agent_id = $2, scheduled_at = $3, status = $4, updated_at = NOW()
		WHERE id = $1 AND status IN ('pending', 'scheduled')
	`
	result, err := s.db.ExecContext(ctx, query, params.RequestID, params.AgentID, params.ScheduledAt, VerificationRequestStatusScheduled)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrVerificationNotFound
	}

	return nil
}

// createVerification creates a verification record.
func (s *Service) createVerification(ctx context.Context, params SubmitVerificationParams, polygonID string) (*Verification, error) {
	id := idgen.New()

	status := VerificationStatusCompleted
	if !params.PropertyMatchesPolygon {
		status = VerificationStatusFailed
	}

	query := `
		INSERT INTO polygon_verification (
			id, polygon_id, verified_by, verification_notes, gps_coordinates, photos,
			property_matches_polygon, discrepancy_meters, verification_status
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		)
		RETURNING id, polygon_id, verified_by, verification_notes, gps_coordinates, photos,
			property_matches_polygon, discrepancy_meters, verification_status, created_at, updated_at
	`

	var v Verification
	err := s.db.QueryRowContext(ctx, query,
		id, polygonID, params.VerifiedBy, params.VerificationNotes, params.GPSCoordinates, params.Photos,
		params.PropertyMatchesPolygon, params.DiscrepancyMeters, status,
	).Scan(
		&v.ID, &v.PolygonID, &v.VerifiedBy, &v.VerificationNotes, &v.GPSCoordinates, &v.Photos,
		&v.PropertyMatchesPolygon, &v.DiscrepancyMeters, &v.VerificationStatus, &v.CreatedAt, &v.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &v, nil
}

// completeVerificationRequest marks a verification request as completed.
func (s *Service) completeVerificationRequest(ctx context.Context, requestID string) error {
	query := `UPDATE polygon_verification_request SET status = $2, updated_at = NOW() WHERE id = $1`
	_, err := s.db.ExecContext(ctx, query, requestID, VerificationRequestStatusCompleted)
	return err
}

// updatePolygonVerification updates polygon verification status.
func (s *Service) updatePolygonVerification(ctx context.Context, polygonID, verifiedBy string, notes *string, matches bool) error {
	query := `
		UPDATE polygon
		SET physically_verified = $2, verified_at = NOW(), verified_by = $3, verification_notes = $4, updated_at = NOW()
		WHERE id = $1
	`
	_, err := s.db.ExecContext(ctx, query, polygonID, matches, verifiedBy, notes)
	return err
}

// createPricingConfig creates a pricing configuration.
func (s *Service) createPricingConfig(ctx context.Context, params CreatePricingConfigParams) (*PricingConfig, error) {
	id := idgen.New()

	query := `
		INSERT INTO polygon_pricing_config (
			id, tier_name, country, price_per_square_meter, minimum_area_square_meters,
			maximum_area_square_meters, minimum_monthly_fee, maximum_monthly_fee,
			effective_from, effective_to, is_active
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, TRUE
		)
		RETURNING id, tier_name, country, price_per_square_meter, minimum_area_square_meters,
			maximum_area_square_meters, minimum_monthly_fee, maximum_monthly_fee,
			effective_from, effective_to, is_active, created_at, updated_at
	`

	var pc PricingConfig
	err := s.db.QueryRowContext(ctx, query,
		id, params.TierName, params.Country, params.PricePerSquareMeter, params.MinimumAreaSquareMeters,
		params.MaximumAreaSquareMeters, params.MinimumMonthlyFee, params.MaximumMonthlyFee,
		params.EffectiveFrom, params.EffectiveTo,
	).Scan(
		&pc.ID, &pc.TierName, &pc.Country, &pc.PricePerSquareMeter, &pc.MinimumAreaSquareMeters,
		&pc.MaximumAreaSquareMeters, &pc.MinimumMonthlyFee, &pc.MaximumMonthlyFee,
		&pc.EffectiveFrom, &pc.EffectiveTo, &pc.IsActive, &pc.CreatedAt, &pc.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &pc, nil
}

// getPricingConfig retrieves a pricing config by ID.
func (s *Service) getPricingConfig(ctx context.Context, id string) (*PricingConfig, error) {
	query := `
		SELECT id, tier_name, country, price_per_square_meter, minimum_area_square_meters,
			maximum_area_square_meters, minimum_monthly_fee, maximum_monthly_fee,
			effective_from, effective_to, is_active, created_at, updated_at
		FROM polygon_pricing_config
		WHERE id = $1
	`

	var pc PricingConfig
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&pc.ID, &pc.TierName, &pc.Country, &pc.PricePerSquareMeter, &pc.MinimumAreaSquareMeters,
		&pc.MaximumAreaSquareMeters, &pc.MinimumMonthlyFee, &pc.MaximumMonthlyFee,
		&pc.EffectiveFrom, &pc.EffectiveTo, &pc.IsActive, &pc.CreatedAt, &pc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPricingConfigNotFound
		}
		return nil, err
	}

	return &pc, nil
}

// getActivePricingForArea retrieves the active pricing config for an area.
func (s *Service) getActivePricingForArea(ctx context.Context, country string, areaSquareMeters float64) (*PricingConfig, error) {
	query := `
		SELECT id, tier_name, country, price_per_square_meter, minimum_area_square_meters,
			maximum_area_square_meters, minimum_monthly_fee, maximum_monthly_fee,
			effective_from, effective_to, is_active, created_at, updated_at
		FROM polygon_pricing_config
		WHERE country = $1
			AND is_active = TRUE
			AND effective_from <= NOW()
			AND (effective_to IS NULL OR effective_to > NOW())
			AND minimum_area_square_meters <= $2
			AND (maximum_area_square_meters IS NULL OR maximum_area_square_meters >= $2)
		ORDER BY price_per_square_meter DESC
		LIMIT 1
	`

	var pc PricingConfig
	err := s.db.QueryRowContext(ctx, query, country, areaSquareMeters).Scan(
		&pc.ID, &pc.TierName, &pc.Country, &pc.PricePerSquareMeter, &pc.MinimumAreaSquareMeters,
		&pc.MaximumAreaSquareMeters, &pc.MinimumMonthlyFee, &pc.MaximumMonthlyFee,
		&pc.EffectiveFrom, &pc.EffectiveTo, &pc.IsActive, &pc.CreatedAt, &pc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPricingConfigNotFound
		}
		return nil, err
	}

	return &pc, nil
}

// listPricingConfigs retrieves a paginated list of pricing configs.
func (s *Service) listPricingConfigs(ctx context.Context, filter PricingConfigFilter) ([]PricingConfig, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.Country != nil {
		conditions = append(conditions, fmt.Sprintf("country = $%d", argIdx))
		args = append(args, *filter.Country)
		argIdx++
	}

	if filter.TierName != nil {
		conditions = append(conditions, fmt.Sprintf("tier_name = $%d", argIdx))
		args = append(args, *filter.TierName)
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
	countQuery := "SELECT COUNT(*) FROM polygon_pricing_config " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, tier_name, country, price_per_square_meter, minimum_area_square_meters,
			maximum_area_square_meters, minimum_monthly_fee, maximum_monthly_fee,
			effective_from, effective_to, is_active, created_at, updated_at
		FROM polygon_pricing_config
		%s
		ORDER BY country, tier_name
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var configs []PricingConfig
	for rows.Next() {
		var pc PricingConfig
		if err := rows.Scan(
			&pc.ID, &pc.TierName, &pc.Country, &pc.PricePerSquareMeter, &pc.MinimumAreaSquareMeters,
			&pc.MaximumAreaSquareMeters, &pc.MinimumMonthlyFee, &pc.MaximumMonthlyFee,
			&pc.EffectiveFrom, &pc.EffectiveTo, &pc.IsActive, &pc.CreatedAt, &pc.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		configs = append(configs, pc)
	}

	return configs, total, nil
}

// updatePricingConfig updates a pricing config.
func (s *Service) updatePricingConfig(ctx context.Context, id string, params UpdatePricingConfigParams) (*PricingConfig, error) {
	var setClauses []string
	var args []any
	argIdx := 1

	if params.TierName != nil {
		setClauses = append(setClauses, fmt.Sprintf("tier_name = $%d", argIdx))
		args = append(args, *params.TierName)
		argIdx++
	}

	if params.PricePerSquareMeter != nil {
		setClauses = append(setClauses, fmt.Sprintf("price_per_square_meter = $%d", argIdx))
		args = append(args, *params.PricePerSquareMeter)
		argIdx++
	}

	if params.MinimumAreaSquareMeters != nil {
		setClauses = append(setClauses, fmt.Sprintf("minimum_area_square_meters = $%d", argIdx))
		args = append(args, *params.MinimumAreaSquareMeters)
		argIdx++
	}

	if params.MaximumAreaSquareMeters != nil {
		setClauses = append(setClauses, fmt.Sprintf("maximum_area_square_meters = $%d", argIdx))
		args = append(args, *params.MaximumAreaSquareMeters)
		argIdx++
	}

	if params.MinimumMonthlyFee != nil {
		setClauses = append(setClauses, fmt.Sprintf("minimum_monthly_fee = $%d", argIdx))
		args = append(args, *params.MinimumMonthlyFee)
		argIdx++
	}

	if params.MaximumMonthlyFee != nil {
		setClauses = append(setClauses, fmt.Sprintf("maximum_monthly_fee = $%d", argIdx))
		args = append(args, *params.MaximumMonthlyFee)
		argIdx++
	}

	if params.EffectiveFrom != nil {
		setClauses = append(setClauses, fmt.Sprintf("effective_from = $%d", argIdx))
		args = append(args, *params.EffectiveFrom)
		argIdx++
	}

	if params.EffectiveTo != nil {
		setClauses = append(setClauses, fmt.Sprintf("effective_to = $%d", argIdx))
		args = append(args, *params.EffectiveTo)
		argIdx++
	}

	if params.IsActive != nil {
		setClauses = append(setClauses, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *params.IsActive)
		argIdx++
	}

	if len(setClauses) == 0 {
		return s.getPricingConfig(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE polygon_pricing_config
		SET %s
		WHERE id = $%d
		RETURNING id, tier_name, country, price_per_square_meter, minimum_area_square_meters,
			maximum_area_square_meters, minimum_monthly_fee, maximum_monthly_fee,
			effective_from, effective_to, is_active, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIdx)

	var pc PricingConfig
	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&pc.ID, &pc.TierName, &pc.Country, &pc.PricePerSquareMeter, &pc.MinimumAreaSquareMeters,
		&pc.MaximumAreaSquareMeters, &pc.MinimumMonthlyFee, &pc.MaximumMonthlyFee,
		&pc.EffectiveFrom, &pc.EffectiveTo, &pc.IsActive, &pc.CreatedAt, &pc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPricingConfigNotFound
		}
		return nil, err
	}

	return &pc, nil
}

// deactivatePricingConfig deactivates a pricing config.
func (s *Service) deactivatePricingConfig(ctx context.Context, id string) error {
	query := `UPDATE polygon_pricing_config SET is_active = FALSE, updated_at = NOW() WHERE id = $1`
	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrPricingConfigNotFound
	}

	return nil
}
