package customeraccount

import (
	"context"
	"errors"
	"fmt"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides CBS customer account management.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new customer account service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// GetByCustomerID retrieves a CBS customer account by customer ID.
func (s *Service) GetByCustomerID(ctx context.Context, customerID string) (*CustomerAccount, error) {
	ca, err := s.getByCustomerID(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("get customer account: %w", err)
	}
	return ca, nil
}

// CheckDepositLimit checks whether a deposit would exceed the customer's KYC tier limits.
// Returns allowed=true if the deposit is within limits, false with a reason if not.
func (s *Service) CheckDepositLimit(ctx context.Context, customerID string, amount decimal.Decimal, currency string) (allowed bool, reason string, err error) {
	ca, err := s.getByCustomerID(ctx, customerID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			// No CBS account yet — allow the deposit (account may be in onboarding)
			return true, "", nil
		}
		return false, "", fmt.Errorf("get customer account: %w", err)
	}

	balance, err := s.getEffectiveBalance(ctx, customerID, currency)
	if err != nil {
		return false, "", fmt.Errorf("get effective balance: %w", err)
	}

	result, err := s.checkDepositLimit(ctx, customerID, ca.KYCLevel, amount, balance)
	if err != nil {
		return false, "", fmt.Errorf("check deposit limit: %w", err)
	}

	r := ""
	if result.Reason != nil {
		r = *result.Reason
	}
	return result.Allowed, r, nil
}

// UpdateKYCLevel updates the kyc_level on the CBS customer account.
func (s *Service) UpdateKYCLevel(ctx context.Context, customerID string, kycLevel int) error {
	if err := s.updateKYCLevel(ctx, customerID, kycLevel); err != nil {
		return fmt.Errorf("update kyc level: %w", err)
	}
	s.logger.Info("customer account kyc level updated",
		zap.String("customer_id", customerID),
		zap.Int("kyc_level", kycLevel),
	)
	return nil
}

// Create creates a CBS customer account (idempotent: returns nil if already exists).
func (s *Service) Create(ctx context.Context, params CreateParams) error {
	if params.AccountNumber == "" {
		params.AccountNumber = "CA" + params.CustomerID
	}
	if params.KYCLevel == 0 {
		params.KYCLevel = 1
	}
	err := s.createCustomerAccount(ctx, params)
	if err != nil {
		if errors.Is(err, ErrAlreadyExists) {
			s.logger.Debug("customer account already exists",
				zap.String("customer_id", params.CustomerID),
			)
			return nil
		}
		return fmt.Errorf("create customer account: %w", err)
	}
	s.logger.Info("customer account created",
		zap.String("customer_id", params.CustomerID),
		zap.String("account_number", params.AccountNumber),
	)
	return nil
}
