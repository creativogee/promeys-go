package plan

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/promeys/promeys-go/internal/platform/redis"
)

const (
	planCacheTTL = 1 * time.Hour
)

// Service provides plan management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
	redis  *redis.Client
}

// NewService creates a new plan service.
func NewService(db *postgres.DB, logger *zap.Logger, redis *redis.Client) *Service {
	return &Service{
		db:     db,
		logger: logger,
		redis:  redis,
	}
}

const (
	planCacheKeyPrefix        = "plan:"
	activePlansCacheKeyPrefix = "plans:active:"
)

// Create creates a new plan.
func (s *Service) Create(ctx context.Context, params CreatePlanParams) (*Plan, error) {
	plan, err := s.create(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create plan: %w", err)
	}

	// Invalidate cache
	s.invalidateCache(ctx, plan.Code, plan.Type)

	s.logger.Info("plan created",
		zap.String("plan_id", plan.ID),
		zap.String("code", string(plan.Code)),
	)

	return plan, nil
}

// Get retrieves a plan by ID.
func (s *Service) Get(ctx context.Context, id string) (*Plan, error) {
	plan, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get plan: %w", err)
	}
	return plan, nil
}

// GetByCode retrieves a plan by code with caching.
func (s *Service) GetByCode(ctx context.Context, code PlanCode) (*Plan, error) {
	// Try cache first
	cacheKey := planCacheKeyPrefix + string(code)
	cached, err := s.redis.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		var plan Plan
		if err := json.Unmarshal([]byte(cached), &plan); err == nil {
			return &plan, nil
		}
	}

	// Get from database
	plan, err := s.getByCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("get plan by code: %w", err)
	}

	// Cache the result
	if data, err := json.Marshal(plan); err == nil {
		s.redis.Set(ctx, cacheKey, string(data), planCacheTTL)
	}

	return plan, nil
}

// List retrieves a paginated list of plans.
func (s *Service) List(ctx context.Context, filter Filter) ([]Plan, int64, error) {
	plans, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list plans: %w", err)
	}
	return plans, total, nil
}

// ListActive retrieves active plans by type with caching.
func (s *Service) ListActive(ctx context.Context, planType PlanType) ([]Plan, error) {
	// Try cache first
	cacheKey := activePlansCacheKeyPrefix + string(planType)
	cached, err := s.redis.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		var plans []Plan
		if err := json.Unmarshal([]byte(cached), &plans); err == nil {
			return plans, nil
		}
	}

	// Get from database
	plans, err := s.listActive(ctx, planType)
	if err != nil {
		return nil, fmt.Errorf("list active plans: %w", err)
	}

	// Cache the result
	if data, err := json.Marshal(plans); err == nil {
		s.redis.Set(ctx, cacheKey, string(data), planCacheTTL)
	}

	return plans, nil
}

// Update updates a plan.
func (s *Service) Update(ctx context.Context, id string, params UpdatePlanParams) (*Plan, error) {
	// Get the plan first to know the code and type for cache invalidation
	existing, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get plan for update: %w", err)
	}

	plan, err := s.update(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update plan: %w", err)
	}

	// Invalidate cache
	s.invalidateCache(ctx, existing.Code, existing.Type)

	s.logger.Info("plan updated",
		zap.String("plan_id", plan.ID),
		zap.String("code", string(plan.Code)),
	)

	return plan, nil
}

// Delete soft deletes a plan.
func (s *Service) Delete(ctx context.Context, id string) error {
	// Get the plan first to know the code and type for cache invalidation
	existing, err := s.get(ctx, id)
	if err != nil {
		return fmt.Errorf("get plan for delete: %w", err)
	}

	if err := s.delete(ctx, id); err != nil {
		return fmt.Errorf("delete plan: %w", err)
	}

	// Invalidate cache
	s.invalidateCache(ctx, existing.Code, existing.Type)

	s.logger.Info("plan deleted",
		zap.String("plan_id", id),
		zap.String("code", string(existing.Code)),
	)

	return nil
}

// invalidateCache invalidates plan-related caches.
func (s *Service) invalidateCache(ctx context.Context, code PlanCode, planType PlanType) {
	// Invalidate individual plan cache
	s.redis.Del(ctx, planCacheKeyPrefix+string(code))

	// Invalidate active plans cache for this type
	s.redis.Del(ctx, activePlansCacheKeyPrefix+string(planType))
}
