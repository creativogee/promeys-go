package fundingmethod

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides funding method management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new funding method service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// Create creates a new funding method.
func (s *Service) Create(ctx context.Context, params CreateFundingMethodParams) (*FundingMethod, error) {
	// Validate expiry date for cards
	if params.Type == MethodTypeCard && params.ExpiryMonth != nil && params.ExpiryYear != nil {
		now := time.Now()
		if *params.ExpiryYear < now.Year() ||
			(*params.ExpiryYear == now.Year() && *params.ExpiryMonth < int(now.Month())) {
			return nil, ErrInvalidExpiryDate
		}
	}

	fm, err := s.create(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create funding method: %w", err)
	}

	s.logger.Info("funding method created",
		zap.String("id", fm.ID),
		zap.String("owner_id", fm.OwnerID),
		zap.String("type", string(fm.Type)),
	)

	return fm, nil
}

// Get retrieves a funding method by ID.
func (s *Service) Get(ctx context.Context, id string) (*FundingMethod, error) {
	fm, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get funding method: %w", err)
	}
	return fm, nil
}

// GetDefault retrieves the default funding method for an owner.
func (s *Service) GetDefault(ctx context.Context, ownerID string, ownerType OwnerType) (*FundingMethod, error) {
	fm, err := s.getDefault(ctx, ownerID, ownerType)
	if err != nil {
		return nil, fmt.Errorf("get default funding method: %w", err)
	}
	return fm, nil
}

// List retrieves a paginated list of funding methods.
func (s *Service) List(ctx context.Context, filter Filter) ([]FundingMethod, int64, error) {
	methods, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list funding methods: %w", err)
	}
	return methods, total, nil
}

// Update updates a funding method.
func (s *Service) Update(ctx context.Context, id string, params UpdateFundingMethodParams) (*FundingMethod, error) {
	// If setting as default, unset other defaults first
	if params.IsDefault != nil && *params.IsDefault {
		existing, err := s.get(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("get funding method for update: %w", err)
		}

		if err := s.unsetDefaultsForOwner(ctx, existing.OwnerID, existing.OwnerType); err != nil {
			return nil, fmt.Errorf("unset defaults: %w", err)
		}
	}

	fm, err := s.update(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update funding method: %w", err)
	}

	s.logger.Info("funding method updated",
		zap.String("id", fm.ID),
	)

	return fm, nil
}

// Delete soft deletes a funding method.
func (s *Service) Delete(ctx context.Context, id string) error {
	// Check if it's the default
	fm, err := s.get(ctx, id)
	if err != nil {
		return fmt.Errorf("get funding method for delete: %w", err)
	}

	if fm.IsDefault {
		return ErrCannotDeleteDefault
	}

	if err := s.delete(ctx, id); err != nil {
		return fmt.Errorf("delete funding method: %w", err)
	}

	s.logger.Info("funding method deleted",
		zap.String("id", id),
	)

	return nil
}

// SetDefault sets a funding method as the default.
func (s *Service) SetDefault(ctx context.Context, id, ownerID string) (*FundingMethod, error) {
	// Get the funding method first to validate ownership
	fm, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get funding method: %w", err)
	}

	if fm.OwnerID != ownerID {
		return nil, ErrUnauthorized
	}

	// Unset other defaults
	if err := s.unsetDefaultsForOwner(ctx, fm.OwnerID, fm.OwnerType); err != nil {
		return nil, fmt.Errorf("unset defaults: %w", err)
	}

	// Set this as default
	isDefault := true
	fm, err = s.update(ctx, id, UpdateFundingMethodParams{IsDefault: &isDefault})
	if err != nil {
		return nil, fmt.Errorf("set default: %w", err)
	}

	s.logger.Info("funding method set as default",
		zap.String("id", fm.ID),
	)

	return fm, nil
}

// RecordUsage records usage of a funding method.
func (s *Service) RecordUsage(ctx context.Context, id string) error {
	if err := s.recordUsage(ctx, id); err != nil {
		return fmt.Errorf("record usage: %w", err)
	}
	return nil
}

// ValidateOwnership validates that the user owns the funding method.
func (s *Service) ValidateOwnership(ctx context.Context, id, ownerID string, ownerType OwnerType) error {
	fm, err := s.get(ctx, id)
	if err != nil {
		return fmt.Errorf("validate funding method ownership: %w", err)
	}

	if fm.OwnerID != ownerID || fm.OwnerType != ownerType {
		return ErrUnauthorized
	}

	return nil
}

// MarkExpired marks expired cards.
func (s *Service) MarkExpired(ctx context.Context) (int, error) {
	count, err := s.markExpired(ctx)
	if err != nil {
		return 0, fmt.Errorf("mark expired: %w", err)
	}

	if count > 0 {
		s.logger.Info("expired funding methods marked", zap.Int("count", count))
	}

	return count, nil
}
