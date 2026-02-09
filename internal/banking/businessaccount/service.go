package businessaccount

import (
	"context"
	"errors"
	"fmt"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides CBS business account management.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new business account service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// Create creates a CBS business account (idempotent: returns nil if already exists).
func (s *Service) Create(ctx context.Context, params CreateParams) error {
	if params.AccountNumber == "" {
		params.AccountNumber = "BA" + params.BusinessID
	}
	if params.KYBLevel == 0 {
		params.KYBLevel = 1
	}
	err := s.createBusinessAccount(ctx, params)
	if err != nil {
		if errors.Is(err, ErrAlreadyExists) {
			s.logger.Debug("business account already exists",
				zap.String("business_id", params.BusinessID),
			)
			return nil
		}
		return fmt.Errorf("create business account: %w", err)
	}
	s.logger.Info("business account created",
		zap.String("business_id", params.BusinessID),
		zap.String("account_number", params.AccountNumber),
	)
	return nil
}
