package lien

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides lien management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new lien service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// PlaceLien places a new lien on a wallet.
// Uses the place_customer_wallet_lien or place_business_wallet_lien stored procedure.
func (s *Service) PlaceLien(ctx context.Context, params CreateParams) (*Lien, error) {
	var lien *Lien
	var err error

	switch params.OwnerType {
	case OwnerTypeCustomer:
		lien, err = s.placeCustomerLien(ctx, params)
	case OwnerTypeBusiness:
		lien, err = s.placeBusinessLien(ctx, params)
	default:
		return nil, ErrInvalidOwnerType
	}

	if err != nil {
		return nil, fmt.Errorf("place lien: %w", err)
	}

	s.logger.Info("lien placed",
		zap.String("lien_reference", lien.LienReference),
		zap.String("owner_id", params.OwnerID),
		zap.String("owner_type", string(params.OwnerType)),
		zap.String("amount", params.Amount.String()),
		zap.String("currency", params.Currency),
	)

	return lien, nil
}

// PlaceLienTx places a lien using the caller's transaction so lien rows and app updates commit or roll back together.
func (s *Service) PlaceLienTx(ctx context.Context, tx *postgres.Tx, params CreateParams) (*Lien, error) {
	var l *Lien
	var err error

	switch params.OwnerType {
	case OwnerTypeCustomer:
		l, err = s.placeCustomerLienWith(ctx, tx, params)
	case OwnerTypeBusiness:
		l, err = s.placeBusinessLienWith(ctx, tx, params)
	default:
		return nil, ErrInvalidOwnerType
	}

	if err != nil {
		return nil, fmt.Errorf("place lien: %w", err)
	}

	s.logger.Info("lien placed",
		zap.String("lien_reference", l.LienReference),
		zap.String("owner_id", params.OwnerID),
		zap.String("owner_type", string(params.OwnerType)),
		zap.String("amount", params.Amount.String()),
		zap.String("currency", params.Currency),
	)

	return l, nil
}

// GetLien retrieves a lien by ID.
func (s *Service) GetLien(ctx context.Context, id int64, ownerType OwnerType) (*Lien, error) {
	lien, err := s.getLienByID(ctx, id, ownerType)
	if err != nil {
		return nil, fmt.Errorf("get lien: %w", err)
	}
	return lien, nil
}

// GetLienByReference retrieves a lien by its reference.
func (s *Service) GetLienByReference(ctx context.Context, reference string, ownerType OwnerType) (*Lien, error) {
	lien, err := s.getLienByReference(ctx, reference, ownerType)
	if err != nil {
		return nil, fmt.Errorf("get lien by reference: %w", err)
	}
	return lien, nil
}

// GetLienByReferenceTx loads a lien by reference within the caller's transaction.
func (s *Service) GetLienByReferenceTx(ctx context.Context, tx *postgres.Tx, reference string, ownerType OwnerType) (*Lien, error) {
	l, err := s.getLienByReferenceWith(ctx, tx, reference, ownerType)
	if err != nil {
		return nil, fmt.Errorf("get lien by reference: %w", err)
	}
	return l, nil
}

// ReleaseLien releases an active lien.
// Uses the release_customer_wallet_lien or release_business_wallet_lien stored procedure.
func (s *Service) ReleaseLien(ctx context.Context, reference string, ownerType OwnerType, params ReleaseParams) error {
	var err error

	switch ownerType {
	case OwnerTypeCustomer:
		err = s.releaseCustomerLien(ctx, reference, params.ReleasedBy)
	case OwnerTypeBusiness:
		err = s.releaseBusinessLien(ctx, reference, params.ReleasedBy)
	default:
		return ErrInvalidOwnerType
	}

	if err != nil {
		return fmt.Errorf("release lien: %w", err)
	}

	s.logger.Info("lien released",
		zap.String("lien_reference", reference),
		zap.String("owner_type", string(ownerType)),
		zap.String("released_by", params.ReleasedBy),
	)

	return nil
}

// ReleaseLienTx releases a lien within the caller's transaction.
func (s *Service) ReleaseLienTx(ctx context.Context, tx *postgres.Tx, reference string, ownerType OwnerType, params ReleaseParams) error {
	var err error

	switch ownerType {
	case OwnerTypeCustomer:
		err = s.releaseCustomerLienWith(ctx, tx, reference, params.ReleasedBy)
	case OwnerTypeBusiness:
		err = s.releaseBusinessLienWith(ctx, tx, reference, params.ReleasedBy)
	default:
		return ErrInvalidOwnerType
	}

	if err != nil {
		return fmt.Errorf("release lien: %w", err)
	}

	s.logger.Info("lien released",
		zap.String("lien_reference", reference),
		zap.String("owner_type", string(ownerType)),
		zap.String("released_by", params.ReleasedBy),
	)

	return nil
}

// ExtendLien extends the expiration date of an active lien.
func (s *Service) ExtendLien(ctx context.Context, id int64, ownerType OwnerType, params ExtendParams) error {
	if params.ExpiresAt.Before(time.Now()) {
		return ErrInvalidExpiresAt
	}

	err := s.extendLien(ctx, id, ownerType, params)
	if err != nil {
		return fmt.Errorf("extend lien: %w", err)
	}

	s.logger.Info("lien extended",
		zap.Int64("lien_id", id),
		zap.String("owner_type", string(ownerType)),
		zap.Time("new_expires_at", params.ExpiresAt),
		zap.String("extended_by", params.ExtendedBy),
	)

	return nil
}

// ListLiens lists liens with filters.
func (s *Service) ListLiens(ctx context.Context, filter Filter) ([]Lien, int64, error) {
	liens, total, err := s.listLiens(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list liens: %w", err)
	}
	return liens, total, nil
}

// ListActiveLiensByWallet retrieves all active liens for a wallet.
func (s *Service) ListActiveLiensByWallet(ctx context.Context, walletID int64, ownerType OwnerType) ([]Lien, error) {
	liens, err := s.listActiveLiensByWallet(ctx, walletID, ownerType)
	if err != nil {
		return nil, fmt.Errorf("list active liens by wallet: %w", err)
	}
	return liens, nil
}

// GetTotalLienAmount returns the sum of active liens for a wallet.
func (s *Service) GetTotalLienAmount(ctx context.Context, walletID int64, ownerType OwnerType) (decimal.Decimal, error) {
	amount, err := s.getTotalLienAmount(ctx, walletID, ownerType)
	if err != nil {
		return decimal.Zero, fmt.Errorf("get total lien amount: %w", err)
	}
	return amount, nil
}

// GetLienSummary returns aggregate lien information for a wallet.
func (s *Service) GetLienSummary(ctx context.Context, walletID int64, ownerType OwnerType) (*LienSummary, error) {
	summary, err := s.getLienSummary(ctx, walletID, ownerType)
	if err != nil {
		return nil, fmt.Errorf("get lien summary: %w", err)
	}
	return summary, nil
}

// ExpireOverdueLiens expires all liens that have passed their expiration date.
// Returns the number of liens that were expired.
func (s *Service) ExpireOverdueLiens(ctx context.Context) (int64, error) {
	count, err := s.expireOverdueLiens(ctx)
	if err != nil {
		return 0, fmt.Errorf("expire overdue liens: %w", err)
	}

	if count > 0 {
		s.logger.Info("expired overdue liens",
			zap.Int64("count", count),
		)
	}

	return count, nil
}

// ListCustomerLiens lists all liens for a customer.
func (s *Service) ListCustomerLiens(ctx context.Context, customerID, currency string) ([]Lien, error) {
	liens, err := s.listCustomerLiens(ctx, customerID, currency)
	if err != nil {
		return nil, fmt.Errorf("list customer liens: %w", err)
	}
	return liens, nil
}

// ListBusinessLiens lists all liens for a business.
func (s *Service) ListBusinessLiens(ctx context.Context, businessID, currency string) ([]Lien, error) {
	liens, err := s.listBusinessLiens(ctx, businessID, currency)
	if err != nil {
		return nil, fmt.Errorf("list business liens: %w", err)
	}
	return liens, nil
}

// GetGlobalSummary returns cross-wallet lien summary statistics (admin).
func (s *Service) GetGlobalSummary(ctx context.Context) (*GlobalSummary, error) {
	summary, err := s.getGlobalSummary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get global lien summary: %w", err)
	}
	return summary, nil
}

// ListGlobalLiens lists all liens across wallets with filters (admin).
func (s *Service) ListGlobalLiens(ctx context.Context, filter GlobalFilter) ([]Lien, int64, error) {
	liens, total, err := s.listGlobalLiens(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list global liens: %w", err)
	}
	return liens, total, nil
}
