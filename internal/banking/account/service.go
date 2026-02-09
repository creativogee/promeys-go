package account

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides chart of accounts management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new account service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// Create creates a new chart of accounts entry.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Account, error) {
	// Validate parent account if provided
	if params.ParentAccountCode != nil {
		_, err := s.getByCode(ctx, *params.ParentAccountCode)
		if err != nil {
			return nil, ErrParentNotFound
		}
	}

	account, err := s.create(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create account: %w", err)
	}

	s.logger.Info("account created",
		zap.String("account_code", account.AccountCode),
		zap.String("account_name", account.AccountName),
	)

	return account, nil
}

// GetByCode retrieves an account by code.
func (s *Service) GetByCode(ctx context.Context, code string) (*Account, error) {
	account, err := s.getByCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("get account by code: %w", err)
	}
	return account, nil
}

// GetByID retrieves an account by ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*Account, error) {
	account, err := s.getByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get account by id: %w", err)
	}
	return account, nil
}

// Update updates an account.
func (s *Service) Update(ctx context.Context, code string, params UpdateParams) (*Account, error) {
	// Check if account exists
	existing, err := s.getByCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("update account: %w", err)
	}

	// Don't allow modification of system accounts
	if existing.IsSystemAccount {
		return nil, ErrSystemAccount
	}

	account, err := s.update(ctx, code, params)
	if err != nil {
		return nil, fmt.Errorf("update account: %w", err)
	}

	s.logger.Info("account updated",
		zap.String("account_code", account.AccountCode),
	)

	return account, nil
}

// List retrieves a paginated list of accounts.
func (s *Service) List(ctx context.Context, filter Filter) ([]Account, int64, error) {
	accounts, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list accounts: %w", err)
	}
	return accounts, total, nil
}

// GetChildren retrieves all child accounts for a given parent code.
func (s *Service) GetChildren(ctx context.Context, parentCode string) ([]Account, error) {
	accounts, err := s.getChildren(ctx, parentCode)
	if err != nil {
		return nil, fmt.Errorf("get children: %w", err)
	}
	return accounts, nil
}

// GetHierarchy retrieves the full hierarchy starting from a parent code.
func (s *Service) GetHierarchy(ctx context.Context, parentCode *string) ([]Account, error) {
	accounts, err := s.getHierarchy(ctx, parentCode)
	if err != nil {
		return nil, fmt.Errorf("get hierarchy: %w", err)
	}
	return accounts, nil
}

// Deactivate deactivates an account.
func (s *Service) Deactivate(ctx context.Context, code string) error {
	// Check if account exists
	existing, err := s.getByCode(ctx, code)
	if err != nil {
		return fmt.Errorf("deactivate account: %w", err)
	}

	// Don't allow deactivation of system accounts
	if existing.IsSystemAccount {
		return ErrSystemAccount
	}

	// Check for child accounts
	children, err := s.getChildren(ctx, code)
	if err != nil {
		return fmt.Errorf("check children: %w", err)
	}
	if len(children) > 0 {
		return ErrHasChildren
	}

	isActive := false
	_, err = s.update(ctx, code, UpdateParams{IsActive: &isActive})
	if err != nil {
		return fmt.Errorf("deactivate account: %w", err)
	}

	s.logger.Info("account deactivated",
		zap.String("account_code", code),
	)

	return nil
}

// GetByType retrieves all accounts of a specific type.
func (s *Service) GetByType(ctx context.Context, accountType AccountType) ([]Account, error) {
	active := true
	filter := Filter{
		AccountType: &accountType,
		IsActive:    &active,
		Page:        1,
		PerPage:     200,
	}
	accounts, _, err := s.list(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("get accounts by type: %w", err)
	}
	return accounts, nil
}

// GetActiveAccounts retrieves all active accounts.
func (s *Service) GetActiveAccounts(ctx context.Context) ([]Account, error) {
	active := true
	filter := Filter{
		IsActive: &active,
		Page:     1,
		PerPage:  200,
	}
	accounts, _, err := s.list(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("get active accounts: %w", err)
	}
	return accounts, nil
}
