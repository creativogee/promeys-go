package polygon

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// MaxPolygonAreaSquareMeters matches the database trigger limit (100,000 sq m = 10 hectares).
const MaxPolygonAreaSquareMeters = 100_000

// Service provides polygon functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new polygon service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// Create creates a new polygon.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Polygon, error) {
	// Validate geometry
	if err := s.validateGeometry(ctx, params.Geometry); err != nil {
		return nil, fmt.Errorf("create polygon: %w", err)
	}

	// Calculate area
	area, err := s.calculateArea(ctx, params.Geometry)
	if err != nil {
		return nil, fmt.Errorf("calculate area: %w", err)
	}
	if area > MaxPolygonAreaSquareMeters {
		return nil, ErrAreaExceedsMax
	}

	// Check for overlaps
	overlaps, err := s.checkOverlap(ctx, params.Geometry, nil)
	if err != nil {
		return nil, fmt.Errorf("check overlap: %w", err)
	}
	if overlaps {
		return nil, ErrPolygonOverlap
	}

	polygon, err := s.create(ctx, params, area)
	if err != nil {
		return nil, fmt.Errorf("create polygon: %w", err)
	}

	// Record initial history
	if err := s.createHistory(ctx, polygon.ID, area); err != nil {
		s.logger.Warn("failed to create polygon history", zap.Error(err))
	}

	s.logger.Info("polygon created",
		zap.String("id", polygon.ID),
		zap.String("business_id", polygon.BusinessID),
		zap.Float64("area_sqm", area),
	)

	return polygon, nil
}

// Get retrieves a polygon by ID.
func (s *Service) Get(ctx context.Context, id string) (*Polygon, error) {
	polygon, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get polygon: %w", err)
	}
	return polygon, nil
}

// GetByBusiness retrieves a polygon for a business.
func (s *Service) GetByBusiness(ctx context.Context, businessID string) (*Polygon, error) {
	polygon, err := s.getByBusiness(ctx, businessID)
	if err != nil {
		return nil, fmt.Errorf("get polygon by business: %w", err)
	}
	return polygon, nil
}

// List retrieves a paginated list of polygons.
func (s *Service) List(ctx context.Context, filter Filter) ([]Polygon, int64, error) {
	polygons, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list polygons: %w", err)
	}
	return polygons, total, nil
}

// Update requests a polygon geometry update (creates an approval request).
func (s *Service) Update(ctx context.Context, id string, params UpdateParams) (*Approval, error) {
	// Get existing polygon
	polygon, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("update polygon: %w", err)
	}

	// Update name if provided (no approval needed)
	if params.Name != nil {
		if err := s.updateName(ctx, id, *params.Name); err != nil {
			return nil, fmt.Errorf("update name: %w", err)
		}
	}

	// Validate new geometry
	if err := s.validateGeometry(ctx, params.Geometry); err != nil {
		return nil, fmt.Errorf("update polygon: %w", err)
	}

	// Check for pending approval
	hasPending, err := s.hasPendingApproval(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("check pending approval: %w", err)
	}
	if hasPending {
		return nil, ErrPendingApprovalExists
	}

	// Check for overlaps (excluding this polygon)
	overlaps, err := s.checkOverlap(ctx, params.Geometry, &id)
	if err != nil {
		return nil, fmt.Errorf("check overlap: %w", err)
	}
	if overlaps {
		return nil, ErrPolygonOverlap
	}

	// Create approval request
	approval, err := s.createApproval(ctx, CreateApprovalParams{
		PolygonID:         id,
		BusinessID:        polygon.BusinessID,
		RequestedGeometry: params.Geometry,
		Country:           &polygon.Country,
	})
	if err != nil {
		return nil, fmt.Errorf("create approval: %w", err)
	}

	s.logger.Info("polygon update requested",
		zap.String("polygon_id", id),
		zap.String("approval_id", approval.ID),
	)

	return approval, nil
}

// Delete soft-deletes a polygon.
func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.softDelete(ctx, id); err != nil {
		return fmt.Errorf("delete polygon: %w", err)
	}

	s.logger.Info("polygon deleted",
		zap.String("id", id),
	)

	return nil
}

// GetApproval retrieves an approval by ID.
func (s *Service) GetApproval(ctx context.Context, id string) (*Approval, error) {
	approval, err := s.getApproval(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get approval: %w", err)
	}
	return approval, nil
}

// ListApprovals retrieves a paginated list of approvals.
func (s *Service) ListApprovals(ctx context.Context, filter ApprovalFilter) ([]Approval, int64, error) {
	approvals, total, err := s.listApprovals(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list approvals: %w", err)
	}
	return approvals, total, nil
}

// ProcessApproval processes an approval request (approve or reject).
func (s *Service) ProcessApproval(ctx context.Context, params ProcessApprovalParams) (*Approval, error) {
	approval, err := s.processApproval(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("process approval: %w", err)
	}

	// If approved, apply the geometry change
	if params.Approved {
		area, err := s.calculateArea(ctx, GeoJSONString(approval.RequestedGeometry))
		if err != nil {
			return nil, fmt.Errorf("calculate area: %w", err)
		}

		if err := s.applyApprovedGeometry(ctx, approval.PolygonID, string(approval.RequestedGeometry), area); err != nil {
			return nil, fmt.Errorf("apply geometry: %w", err)
		}

		// Record history
		if err := s.createHistory(ctx, approval.PolygonID, area); err != nil {
			s.logger.Warn("failed to create polygon history", zap.Error(err))
		}

		s.logger.Info("polygon approval processed",
			zap.String("approval_id", approval.ID),
			zap.Bool("approved", true),
			zap.Float64("new_area_sqm", area),
		)
	} else {
		s.logger.Info("polygon approval processed",
			zap.String("approval_id", approval.ID),
			zap.Bool("approved", false),
		)
	}

	return approval, nil
}

// RequestVerification requests physical verification for a polygon.
func (s *Service) RequestVerification(ctx context.Context, params RequestVerificationParams) (*VerificationRequest, error) {
	// Verify polygon exists
	if _, err := s.get(ctx, params.PolygonID); err != nil {
		return nil, fmt.Errorf("request verification: %w", err)
	}

	request, err := s.createVerificationRequest(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create verification request: %w", err)
	}

	s.logger.Info("verification requested",
		zap.String("polygon_id", params.PolygonID),
		zap.String("request_id", request.ID),
	)

	return request, nil
}

// GetVerificationRequest retrieves a verification request.
func (s *Service) GetVerificationRequest(ctx context.Context, id string) (*VerificationRequest, error) {
	request, err := s.getVerificationRequest(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get verification request: %w", err)
	}
	return request, nil
}

// ListVerificationRequests retrieves verification requests.
func (s *Service) ListVerificationRequests(ctx context.Context, filter VerificationRequestFilter) ([]VerificationRequest, int64, error) {
	requests, total, err := s.listVerificationRequests(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list verification requests: %w", err)
	}
	return requests, total, nil
}

// AssignVerificationAgent assigns an agent to a verification request.
func (s *Service) AssignVerificationAgent(ctx context.Context, params AssignAgentParams) error {
	if err := s.assignVerificationAgent(ctx, params); err != nil {
		return fmt.Errorf("assign agent: %w", err)
	}

	s.logger.Info("verification agent assigned",
		zap.String("request_id", params.RequestID),
		zap.String("agent_id", params.AgentID),
	)

	return nil
}

// SubmitVerification submits verification results.
func (s *Service) SubmitVerification(ctx context.Context, params SubmitVerificationParams) (*Verification, error) {
	// Get the request to get polygon ID
	request, err := s.getVerificationRequest(ctx, params.RequestID)
	if err != nil {
		return nil, fmt.Errorf("submit verification: %w", err)
	}

	if request.Status == VerificationRequestStatusCompleted {
		return nil, ErrVerificationAlreadyCompleted
	}

	// Create verification record
	verification, err := s.createVerification(ctx, params, request.PolygonID)
	if err != nil {
		return nil, fmt.Errorf("create verification: %w", err)
	}

	// Update polygon verification status
	if err := s.updatePolygonVerification(ctx, request.PolygonID, params.VerifiedBy, params.VerificationNotes, params.PropertyMatchesPolygon); err != nil {
		return nil, fmt.Errorf("update polygon verification: %w", err)
	}

	// Complete the request
	if err := s.completeVerificationRequest(ctx, params.RequestID); err != nil {
		return nil, fmt.Errorf("complete verification request: %w", err)
	}

	s.logger.Info("verification submitted",
		zap.String("request_id", params.RequestID),
		zap.String("polygon_id", request.PolygonID),
		zap.Bool("matches", params.PropertyMatchesPolygon),
	)

	return verification, nil
}

// CreatePricingConfig creates a pricing configuration.
func (s *Service) CreatePricingConfig(ctx context.Context, params CreatePricingConfigParams) (*PricingConfig, error) {
	config, err := s.createPricingConfig(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create pricing config: %w", err)
	}

	s.logger.Info("pricing config created",
		zap.String("id", config.ID),
		zap.String("tier", config.TierName),
		zap.String("country", config.Country),
	)

	return config, nil
}

// GetPricingConfig retrieves a pricing config by ID.
func (s *Service) GetPricingConfig(ctx context.Context, id string) (*PricingConfig, error) {
	config, err := s.getPricingConfig(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get pricing config: %w", err)
	}
	return config, nil
}

// GetActivePricingForArea retrieves the active pricing config for an area.
func (s *Service) GetActivePricingForArea(ctx context.Context, country string, areaSquareMeters float64) (*PricingConfig, error) {
	config, err := s.getActivePricingForArea(ctx, country, areaSquareMeters)
	if err != nil {
		return nil, fmt.Errorf("get active pricing: %w", err)
	}
	return config, nil
}

// ListPricingConfigs retrieves a paginated list of pricing configs.
func (s *Service) ListPricingConfigs(ctx context.Context, filter PricingConfigFilter) ([]PricingConfig, int64, error) {
	configs, total, err := s.listPricingConfigs(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list pricing configs: %w", err)
	}
	return configs, total, nil
}

// UpdatePricingConfig updates a pricing config.
func (s *Service) UpdatePricingConfig(ctx context.Context, id string, params UpdatePricingConfigParams) (*PricingConfig, error) {
	config, err := s.updatePricingConfig(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update pricing config: %w", err)
	}

	s.logger.Info("pricing config updated",
		zap.String("id", config.ID),
	)

	return config, nil
}

// DeactivatePricingConfig deactivates a pricing config.
func (s *Service) DeactivatePricingConfig(ctx context.Context, id string) error {
	if err := s.deactivatePricingConfig(ctx, id); err != nil {
		return fmt.Errorf("deactivate pricing config: %w", err)
	}

	s.logger.Info("pricing config deactivated",
		zap.String("id", id),
	)

	return nil
}

// CalculateArea calculates the area of a geometry.
func (s *Service) CalculateArea(ctx context.Context, geometry string) (float64, error) {
	area, err := s.calculateArea(ctx, GeoJSONString(geometry))
	if err != nil {
		return 0, fmt.Errorf("calculate area: %w", err)
	}
	return area, nil
}

// ValidateGeometry validates that a geometry is a valid polygon.
func (s *Service) ValidateGeometry(ctx context.Context, geometry string) error {
	return s.validateGeometry(ctx, GeoJSONString(geometry))
}

// CheckOverlap checks if a geometry overlaps with existing polygons.
func (s *Service) CheckOverlap(ctx context.Context, geometry string, excludePolygonID *string) (bool, error) {
	return s.checkOverlap(ctx, GeoJSONString(geometry), excludePolygonID)
}

// GetHistory retrieves the history for a polygon.
func (s *Service) GetHistory(ctx context.Context, polygonID string) ([]History, error) {
	history, err := s.getHistory(ctx, polygonID)
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}
	return history, nil
}

// ValidateOwnership validates that a business owns a polygon.
func (s *Service) ValidateOwnership(ctx context.Context, polygonID, businessID string) error {
	polygon, err := s.get(ctx, polygonID)
	if err != nil {
		return fmt.Errorf("validate polygon ownership: %w", err)
	}

	if polygon.BusinessID != businessID {
		return ErrUnauthorized
	}

	return nil
}

// CalculateMonthlyFee calculates the monthly fee for a polygon area.
func (s *Service) CalculateMonthlyFee(ctx context.Context, country string, areaSquareMeters float64) (decimal.Decimal, error) {
	config, err := s.getActivePricingForArea(ctx, country, areaSquareMeters)
	if err != nil {
		return decimal.Zero, err
	}

	fee := config.PricePerSquareMeter.Mul(decimal.NewFromFloat(areaSquareMeters))

	// Apply minimum
	if config.MinimumMonthlyFee != nil && fee.LessThan(*config.MinimumMonthlyFee) {
		fee = *config.MinimumMonthlyFee
	}

	// Apply maximum
	if config.MaximumMonthlyFee != nil && fee.GreaterThan(*config.MaximumMonthlyFee) {
		fee = *config.MaximumMonthlyFee
	}

	return fee, nil
}
