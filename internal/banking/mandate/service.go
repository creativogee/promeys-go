package mandate

import (
	"context"
	"errors"
	"fmt"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/banking/fundingmethod"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides mandate functionality.
type Service struct {
	db            *postgres.DB
	logger        *zap.Logger
	fundingMethod *fundingmethod.Service
}

// NewService creates a new mandate service.
func NewService(db *postgres.DB, logger *zap.Logger, fundingMethodService *fundingmethod.Service) *Service {
	return &Service{
		db:            db,
		logger:        logger,
		fundingMethod: fundingMethodService,
	}
}

// Create creates a new mandate authorization for any funding method type.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Mandate, error) {
	fm, err := s.fundingMethod.Get(ctx, params.FundingMethodID)
	if err != nil {
		if errors.Is(err, fundingmethod.ErrFundingMethodNotFound) {
			return nil, ErrFundingMethodNotFound
		}
		return nil, fmt.Errorf("get funding method: %w", err)
	}

	// Validate ownership
	if fm.OwnerID != params.OwnerID || string(fm.OwnerType) != string(params.OwnerType) {
		return nil, ErrUnauthorized
	}

	// For bank_account/direct_debit: copy bank details for display/audit
	if fm.Type == fundingmethod.MethodTypeBankAccount || fm.Type == fundingmethod.MethodTypeDirectDebit {
		if fm.AccountNumber != nil {
			params.BankAccountNumber = fm.AccountNumber
		}

		if fm.BankCode != nil {
			params.BankCode = fm.BankCode
		}
	}

	m, err := s.create(ctx, params)
	if err != nil {
		if errors.Is(err, ErrAlreadyExists) {
			return nil, err
		}
		return nil, fmt.Errorf("create mandate: %w", err)
	}

	// Activate the funding method now that mandate exists
	active := fundingmethod.MethodStatusActive
	if _, err := s.fundingMethod.Update(ctx, params.FundingMethodID, fundingmethod.UpdateFundingMethodParams{Status: &active}); err != nil {
		s.logger.Warn("failed to activate funding method after mandate creation",
			zap.String("funding_method_id", params.FundingMethodID),
			zap.Error(err),
		)
		// Non-fatal: mandate was created; funding method can be activated later
	}

	s.logger.Info("mandate created",
		zap.String("id", m.ID),
		zap.String("funding_method_id", m.FundingMethodID),
		zap.String("owner_type", string(params.OwnerType)),
		zap.String("owner_id", params.OwnerID),
	)

	return m, nil
}

// Get retrieves a mandate by ID.
func (s *Service) Get(ctx context.Context, id string) (*Mandate, error) {
	m, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get mandate: %w", err)
	}
	return m, nil
}

// GetByOwner retrieves the active mandate for an owner.
func (s *Service) GetByOwner(ctx context.Context, ownerID string, ownerType OwnerType) (*Mandate, error) {
	m, err := s.getByOwner(ctx, ownerID, ownerType)
	if err != nil {
		return nil, fmt.Errorf("get mandate by owner: %w", err)
	}
	return m, nil
}

// GetActiveByFundingMethodID retrieves the active mandate for a funding method.
func (s *Service) GetActiveByFundingMethodID(ctx context.Context, fundingMethodID string) (*Mandate, error) {
	m, err := s.getActiveByFundingMethodID(ctx, fundingMethodID)
	if err != nil {
		return nil, fmt.Errorf("get mandate by funding method: %w", err)
	}
	return m, nil
}

// List retrieves a paginated list of mandates.
func (s *Service) List(ctx context.Context, filter Filter) ([]Mandate, int64, error) {
	mandates, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list mandates: %w", err)
	}
	return mandates, total, nil
}

// Cancel cancels a mandate authorization.
func (s *Service) Cancel(ctx context.Context, id string) error {
	m, err := s.get(ctx, id)
	if err != nil {
		return fmt.Errorf("cancel mandate: %w", err)
	}

	if m.Status == StatusCancelled {
		return ErrCancelled
	}

	if err := s.updateStatus(ctx, id, StatusCancelled); err != nil {
		if errors.Is(err, ErrTerminalStatus) {
			return ErrCancelled
		}
		return fmt.Errorf("cancel mandate: %w", err)
	}

	s.logger.Info("mandate cancelled",
		zap.String("id", id),
	)

	return nil
}

// ValidateOwnership validates that the owner has access to the mandate.
func (s *Service) ValidateOwnership(ctx context.Context, id, ownerID string, ownerType OwnerType) error {
	m, err := s.get(ctx, id)
	if err != nil {
		return fmt.Errorf("validate ownership: %w", err)
	}

	switch ownerType {
	case OwnerTypeCustomer:
		if m.CustomerID == nil || *m.CustomerID != ownerID {
			return ErrUnauthorized
		}
	case OwnerTypeBusiness:
		if m.BusinessID == nil || *m.BusinessID != ownerID {
			return ErrUnauthorized
		}
	default:
		return ErrUnauthorized
	}

	return nil
}

// MarkExpired marks all expired mandates.
func (s *Service) MarkExpired(ctx context.Context) (int, error) {
	count, err := s.markExpired(ctx)
	if err != nil {
		return 0, fmt.Errorf("mark expired: %w", err)
	}

	if count > 0 {
		s.logger.Info("marked mandates as expired",
			zap.Int("count", count),
		)
	}

	return count, nil
}

// GetAuthorizationCode retrieves the authorization code for processing (internal only).
func (s *Service) GetAuthorizationCode(ctx context.Context, id string) (string, error) {
	code, err := s.getAuthorizationCode(ctx, id)
	if err != nil {
		return "", fmt.Errorf("get authorization code: %w", err)
	}
	return code, nil
}

// ValidateActive validates that a mandate is active and not expired.
func (s *Service) ValidateActive(ctx context.Context, id string) error {
	m, err := s.get(ctx, id)
	if err != nil {
		return fmt.Errorf("validate active: %w", err)
	}

	switch m.Status {
	case StatusCancelled:
		return ErrCancelled
	case StatusExpired:
		return ErrExpired
	case StatusInactive:
		return ErrInactive
	case StatusActive:
		return nil
	default:
		return ErrInactive
	}
}
