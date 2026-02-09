package risk

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides risk management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new risk service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// CreateLimit creates a new risk limit.
func (s *Service) CreateLimit(ctx context.Context, params CreateLimitParams) (*RiskLimit, error) {
	id := idgen.New()
	limit, err := s.createLimit(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("create risk limit: %w", err)
	}

	s.logger.Info("risk limit created",
		zap.String("limit_id", limit.ID),
		zap.String("limit_type", string(limit.LimitType)),
		zap.String("entity_type", limit.EntityType),
	)

	return limit, nil
}

// GetLimit retrieves a risk limit by ID.
func (s *Service) GetLimit(ctx context.Context, id string) (*RiskLimit, error) {
	limit, err := s.getLimit(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get risk limit: %w", err)
	}
	return limit, nil
}

// ListLimits retrieves risk limits with filtering.
func (s *Service) ListLimits(ctx context.Context, filter LimitFilter) ([]RiskLimit, int64, error) {
	limits, total, err := s.listLimits(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list risk limits: %w", err)
	}
	return limits, total, nil
}

// UpdateLimit updates a risk limit.
func (s *Service) UpdateLimit(ctx context.Context, id string, params UpdateLimitParams) (*RiskLimit, error) {
	limit, err := s.updateLimit(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update risk limit: %w", err)
	}

	s.logger.Info("risk limit updated",
		zap.String("limit_id", limit.ID),
	)

	return limit, nil
}

// DeleteLimit deletes a risk limit.
func (s *Service) DeleteLimit(ctx context.Context, id string) error {
	if err := s.deleteLimit(ctx, id); err != nil {
		return fmt.Errorf("delete risk limit: %w", err)
	}

	s.logger.Info("risk limit deleted",
		zap.String("limit_id", id),
	)

	return nil
}

// GetCustomerAssessment retrieves the risk assessment for a customer.
func (s *Service) GetCustomerAssessment(ctx context.Context, customerID string) (*CustomerRiskAssessment, error) {
	assessment, err := s.getCustomerAssessment(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("get customer risk assessment: %w", err)
	}
	return assessment, nil
}
