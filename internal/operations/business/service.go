package business

import (
	"context"
	"fmt"
	"strings"

	"github.com/nyaruka/phonenumbers"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/operations"
	"github.com/promeys/promeys-go/internal/platform/crypto"
	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides business management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
	outbox operations.EventOutbox
}

// NewService creates a new business service.
// outbox may be nil; if set, Create will write a business.created event in the same transaction.
func NewService(db *postgres.DB, logger *zap.Logger, outbox operations.EventOutbox) *Service {
	return &Service{
		db:     db,
		logger: logger,
		outbox: outbox,
	}
}

// Create creates a new business.
// Password is hashed automatically by the database trigger.
// If outbox is set, also writes business.created to the outbox in the same transaction.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Business, error) {
	businessID := idgen.New()

	if params.Category == "" {
		params.Category = CategoryGeneral
	}

	if s.outbox != nil {
		var business *Business
		err := s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
			var err error
			business, err = s.createWithTx(ctx, tx, businessID, params)
			if err != nil {
				return err
			}
			payload := BusinessCreatedPayload{
				BusinessID:  business.ID,
				PhoneNumber: business.PhoneNumber,
				Country:     business.Country,
				Email:       business.Email,
				Name:        business.Name,
				Address:     business.Address,
				Location:    business.Location,
				Category:    string(business.Category),
				KYBLevel:    int(business.KYBLevel),
			}
			return s.outbox.Append(ctx, tx, TopicBusinessCreated, "business", business.ID, payload, nil)
		})
		if err != nil {
			return nil, fmt.Errorf("create business: %w", err)
		}

		s.logger.Info("business created",
			zap.String("business_id", business.ID),
			zap.String("name", business.Name),
		)

		return business, nil
	}

	business, err := s.create(ctx, businessID, params)
	if err != nil {
		return nil, fmt.Errorf("create business: %w", err)
	}

	s.logger.Info("business created",
		zap.String("business_id", business.ID),
		zap.String("name", business.Name),
	)

	return business, nil
}

// GetByID retrieves a business by ID.
func (s *Service) GetByID(ctx context.Context, id string) (*Business, error) {
	business, err := s.getByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get business by id: %w", err)
	}
	return business, nil
}

// GetByEmail retrieves a business by email.
func (s *Service) GetByEmail(ctx context.Context, email string) (*Business, error) {
	business, err := s.getByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("get business by email: %w", err)
	}
	return business, nil
}

// GetByPhone retrieves a business by phone number.
func (s *Service) GetByPhone(ctx context.Context, phoneNumber string) (*Business, error) {
	business, err := s.getByPhone(ctx, phoneNumber)
	if err != nil {
		return nil, fmt.Errorf("get business by phone: %w", err)
	}
	return business, nil
}

// Update updates a business's profile.
func (s *Service) Update(ctx context.Context, id string, params UpdateParams) (*Business, error) {
	business, err := s.update(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update business: %w", err)
	}

	s.logger.Info("business updated",
		zap.String("business_id", business.ID),
	)

	return business, nil
}

// UpdateKYB updates a business's KYB data.
func (s *Service) UpdateKYB(ctx context.Context, id string, params UpdateKYBParams) (*Business, error) {
	// Hash RC number if provided using Argon2id
	var rcNumberHash *string
	if params.RCNumber != nil && *params.RCNumber != "" {
		hash, err := crypto.HashIdentity(*params.RCNumber)
		if err != nil {
			return nil, fmt.Errorf("hash rc number: %w", err)
		}
		rcNumberHash = &hash
	}

	business, err := s.updateKYB(ctx, id, rcNumberHash, params.RegistrationNumber, params.KYBLevel)
	if err != nil {
		return nil, fmt.Errorf("update business kyb: %w", err)
	}

	s.logger.Info("business kyb updated",
		zap.String("business_id", business.ID),
		zap.Int("kyb_level", int(business.KYBLevel)),
	)

	return business, nil
}

// UpdateKYBLevel updates only the KYB level for a business.
// This implements the operations.BusinessService interface.
func (s *Service) UpdateKYBLevel(ctx context.Context, id string, level int) error {
	_, err := s.updateKYB(ctx, id, nil, nil, KYBLevel(level))
	if err != nil {
		return fmt.Errorf("update kyb level: %w", err)
	}
	return nil
}

// UpdateStatus updates a business's status.
func (s *Service) UpdateStatus(ctx context.Context, id string, status Status) (*Business, error) {
	business, err := s.updateStatus(ctx, id, status)
	if err != nil {
		return nil, fmt.Errorf("update business status: %w", err)
	}

	s.logger.Info("business status updated",
		zap.String("business_id", business.ID),
		zap.String("status", string(business.Status)),
	)

	return business, nil
}

// List retrieves a paginated list of businesses.
func (s *Service) List(ctx context.Context, filter Filter) ([]Business, int64, error) {
	businesses, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list businesses: %w", err)
	}
	return businesses, total, nil
}

// VerifyPassword verifies a business's password.
// Returns the business if credentials are valid.
func (s *Service) VerifyPassword(ctx context.Context, email, password string) (*Business, error) {
	business, err := s.getByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Check account status
	if business.Status == StatusInactive {
		return nil, ErrAccountSuspended
	}
	if business.Status == StatusDeleted {
		return nil, ErrAccountDeleted
	}

	// Use database function to compare password
	valid, err := s.comparePassword(ctx, business.ID, password)
	if err != nil {
		return nil, fmt.Errorf("compare password: %w", err)
	}

	if !valid {
		return nil, ErrInvalidCredentials
	}

	return business, nil
}

// VerifyPasswordByIdentity verifies a business's password using email or phone number.
// Identity can be an email address or a phone number (e.g. +2348012345678). Default region NG for phone parsing.
func (s *Service) VerifyPasswordByIdentity(ctx context.Context, identity, password string) (*Business, error) {
	identity = strings.TrimSpace(identity)
	if identity == "" {
		return nil, ErrInvalidCredentials
	}

	// Try email first
	if strings.Contains(identity, "@") {
		return s.VerifyPassword(ctx, identity, password)
	}

	// Try phone
	num, err := phonenumbers.Parse(identity, "NG")
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	if !phonenumbers.IsValidNumber(num) {
		return nil, ErrInvalidCredentials
	}
	e164 := phonenumbers.Format(num, phonenumbers.E164)
	business, err := s.getByPhone(ctx, e164)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Check account status
	if business.Status == StatusInactive {
		return nil, ErrAccountSuspended
	}
	if business.Status == StatusDeleted {
		return nil, ErrAccountDeleted
	}

	valid, err := s.comparePassword(ctx, business.ID, password)
	if err != nil {
		return nil, fmt.Errorf("compare password: %w", err)
	}
	if !valid {
		return nil, ErrInvalidCredentials
	}

	return business, nil
}

// Delete soft-deletes a business by setting status to deleted.
func (s *Service) Delete(ctx context.Context, id string) error {
	_, err := s.updateStatus(ctx, id, StatusDeleted)
	if err != nil {
		return fmt.Errorf("delete business: %w", err)
	}

	s.logger.Info("business deleted",
		zap.String("business_id", id),
	)

	return nil
}

// GetBusinessWallets returns open business wallets with CBS available balance (admin).
func (s *Service) GetBusinessWallets(ctx context.Context, businessID string) ([]BusinessWalletInfo, error) {
	wallets, err := s.getBusinessWallets(ctx, businessID)
	if err != nil {
		return nil, fmt.Errorf("get business wallets: %w", err)
	}
	return wallets, nil
}

// GetBusinessTransactions lists CBS transactions where the business is sender or recipient (admin).
func (s *Service) GetBusinessTransactions(ctx context.Context, businessID string, filter TransactionFilter) ([]BusinessTransaction, int64, error) {
	txs, total, err := s.getBusinessTransactions(ctx, businessID, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("get business transactions: %w", err)
	}
	return txs, total, nil
}

// GetBusiness360 returns lifetime settled-transaction aggregates for GET .../admin/businesses/{id}/360.
func (s *Service) GetBusiness360(ctx context.Context, businessID string) (*BusinessTransactionStats, error) {
	stats, err := s.getBusiness360Stats(ctx, businessID)
	if err != nil {
		return nil, fmt.Errorf("get business 360 stats: %w", err)
	}
	return stats, nil
}

// GetBusinessKYBStatus returns KYB tier and CBS tier limits JSON (admin).
func (s *Service) GetBusinessKYBStatus(ctx context.Context, businessID string) (*BusinessKYBStatus, error) {
	st, err := s.getBusinessKYBStatus(ctx, businessID)
	if err != nil {
		return nil, fmt.Errorf("get business kyb status: %w", err)
	}
	return st, nil
}
