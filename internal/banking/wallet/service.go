package wallet

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides wallet management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new wallet service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// CreateCustomerWallet creates a new wallet for a customer.
func (s *Service) CreateCustomerWallet(ctx context.Context, params CreateParams) (*Wallet, error) {
	wallet, err := s.createCustomerWallet(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create customer wallet: %w", err)
	}

	s.logger.Info("customer wallet created",
		zap.String("customer_id", params.OwnerID),
		zap.String("currency", params.Currency),
	)

	return wallet, nil
}

// CreateBusinessWallet creates a new wallet for a business.
func (s *Service) CreateBusinessWallet(ctx context.Context, params CreateParams) (*Wallet, error) {
	wallet, err := s.createBusinessWallet(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create business wallet: %w", err)
	}

	s.logger.Info("business wallet created",
		zap.String("business_id", params.OwnerID),
		zap.String("currency", params.Currency),
	)

	return wallet, nil
}

// GetCustomerWallet retrieves a customer's wallet by currency.
func (s *Service) GetCustomerWallet(ctx context.Context, customerID, currency string) (*Wallet, error) {
	wallet, err := s.getCustomerWallet(ctx, customerID, currency)
	if err != nil {
		return nil, fmt.Errorf("get customer wallet: %w", err)
	}
	return wallet, nil
}

// GetBusinessWallet retrieves a business's wallet by currency.
func (s *Service) GetBusinessWallet(ctx context.Context, businessID, currency string) (*Wallet, error) {
	wallet, err := s.getBusinessWallet(ctx, businessID, currency)
	if err != nil {
		return nil, fmt.Errorf("get business wallet: %w", err)
	}
	return wallet, nil
}

// GetCustomerWallets retrieves all wallets for a customer.
func (s *Service) GetCustomerWallets(ctx context.Context, customerID string) ([]Wallet, error) {
	wallets, err := s.getCustomerWallets(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("get customer wallets: %w", err)
	}
	return wallets, nil
}

// GetBusinessWallets retrieves all wallets for a business.
func (s *Service) GetBusinessWallets(ctx context.Context, businessID string) ([]Wallet, error) {
	wallets, err := s.getBusinessWallets(ctx, businessID)
	if err != nil {
		return nil, fmt.Errorf("get business wallets: %w", err)
	}
	return wallets, nil
}

// GetCustomerBalance returns the available balance for a customer's wallet.
// This uses the get_customer_balance() database function.
func (s *Service) GetCustomerBalance(ctx context.Context, customerID, currency string) (decimal.Decimal, error) {
	balance, err := s.getCustomerBalance(ctx, customerID, currency)
	if err != nil {
		return decimal.Zero, fmt.Errorf("get customer balance: %w", err)
	}
	return balance, nil
}

// GetBusinessBalance returns the available balance for a business's wallet.
// This uses the get_business_balance() database function.
func (s *Service) GetBusinessBalance(ctx context.Context, businessID, currency string) (decimal.Decimal, error) {
	balance, err := s.getBusinessBalance(ctx, businessID, currency)
	if err != nil {
		return decimal.Zero, fmt.Errorf("get business balance: %w", err)
	}
	return balance, nil
}

// GetCustomerWalletBalances retrieves comprehensive balance info for a customer's wallet.
// This uses the get_customer_wallet_balances() database function.
func (s *Service) GetCustomerWalletBalances(ctx context.Context, customerID, currency string) (*WalletBalance, error) {
	balance, err := s.getCustomerWalletBalances(ctx, customerID, currency)
	if err != nil {
		return nil, fmt.Errorf("get customer wallet balances: %w", err)
	}
	return balance, nil
}

// GetBusinessWalletBalances retrieves comprehensive balance info for a business's wallet.
// This uses the get_business_wallet_balances() database function.
func (s *Service) GetBusinessWalletBalances(ctx context.Context, businessID, currency string) (*WalletBalance, error) {
	balance, err := s.getBusinessWalletBalances(ctx, businessID, currency)
	if err != nil {
		return nil, fmt.Errorf("get business wallet balances: %w", err)
	}
	return balance, nil
}

// GetAllCustomerBalances retrieves balances for all of a customer's wallets.
func (s *Service) GetAllCustomerBalances(ctx context.Context, customerID string) ([]WalletBalance, error) {
	wallets, err := s.getCustomerWallets(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("get customer wallets: %w", err)
	}

	var balances []WalletBalance
	for _, w := range wallets {
		balance, err := s.getCustomerWalletBalances(ctx, customerID, w.Currency)
		if err != nil {
			return nil, fmt.Errorf("get balance for %s: %w", w.Currency, err)
		}
		balances = append(balances, *balance)
	}

	return balances, nil
}

// GetAllBusinessBalances retrieves balances for all of a business's wallets.
func (s *Service) GetAllBusinessBalances(ctx context.Context, businessID string) ([]WalletBalance, error) {
	wallets, err := s.getBusinessWallets(ctx, businessID)
	if err != nil {
		return nil, fmt.Errorf("get business wallets: %w", err)
	}

	var balances []WalletBalance
	for _, w := range wallets {
		balance, err := s.getBusinessWalletBalances(ctx, businessID, w.Currency)
		if err != nil {
			return nil, fmt.Errorf("get balance for %s: %w", w.Currency, err)
		}
		balances = append(balances, *balance)
	}

	return balances, nil
}

// PlaceCustomerLien places a lien on a customer's wallet.
// This uses the place_customer_wallet_lien() database function.
func (s *Service) PlaceCustomerLien(ctx context.Context, customerID string, params PlaceLienParams) (*Lien, error) {
	lien, err := s.placeCustomerLien(ctx, customerID, params)
	if err != nil {
		return nil, fmt.Errorf("place customer lien: %w", err)
	}

	s.logger.Info("customer lien placed",
		zap.String("customer_id", customerID),
		zap.String("lien_reference", lien.LienReference),
		zap.String("amount", params.Amount.String()),
	)

	return lien, nil
}

// ReleaseCustomerLien releases a customer wallet lien.
// This uses the release_customer_wallet_lien() database function.
func (s *Service) ReleaseCustomerLien(ctx context.Context, lienReference, releasedBy string) error {
	err := s.releaseCustomerLien(ctx, lienReference, releasedBy)
	if err != nil {
		return fmt.Errorf("release customer lien: %w", err)
	}

	s.logger.Info("customer lien released",
		zap.String("lien_reference", lienReference),
		zap.String("released_by", releasedBy),
	)

	return nil
}

// PlaceBusinessLien places a lien on a business's wallet.
// This uses the place_business_wallet_lien() database function.
func (s *Service) PlaceBusinessLien(ctx context.Context, businessID string, params PlaceLienParams) (*Lien, error) {
	lien, err := s.placeBusinessLien(ctx, businessID, params)
	if err != nil {
		return nil, fmt.Errorf("place business lien: %w", err)
	}

	s.logger.Info("business lien placed",
		zap.String("business_id", businessID),
		zap.String("lien_reference", lien.LienReference),
		zap.String("amount", params.Amount.String()),
	)

	return lien, nil
}

// ReleaseBusinessLien releases a business wallet lien.
// This uses the release_business_wallet_lien() database function.
func (s *Service) ReleaseBusinessLien(ctx context.Context, lienReference, releasedBy string) error {
	err := s.releaseBusinessLien(ctx, lienReference, releasedBy)
	if err != nil {
		return fmt.Errorf("release business lien: %w", err)
	}

	s.logger.Info("business lien released",
		zap.String("lien_reference", lienReference),
		zap.String("released_by", releasedBy),
	)

	return nil
}

// GetCustomerLedger retrieves ledger entries for a customer's wallet.
func (s *Service) GetCustomerLedger(ctx context.Context, customerID, currency string, filter LedgerFilter) ([]LedgerEntry, int64, error) {
	entries, total, err := s.getCustomerLedger(ctx, customerID, currency, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("get customer ledger: %w", err)
	}
	return entries, total, nil
}

// GetBusinessLedger retrieves ledger entries for a business's wallet.
func (s *Service) GetBusinessLedger(ctx context.Context, businessID, currency string, filter LedgerFilter) ([]LedgerEntry, int64, error) {
	entries, total, err := s.getBusinessLedger(ctx, businessID, currency, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("get business ledger: %w", err)
	}
	return entries, total, nil
}

// GetCustomerLiens retrieves active liens for a customer's wallet.
func (s *Service) GetCustomerLiens(ctx context.Context, customerID, currency string) ([]Lien, error) {
	liens, err := s.getCustomerLiens(ctx, customerID, currency)
	if err != nil {
		return nil, fmt.Errorf("get customer liens: %w", err)
	}
	return liens, nil
}

// GetBusinessLiens retrieves active liens for a business's wallet.
func (s *Service) GetBusinessLiens(ctx context.Context, businessID, currency string) ([]Lien, error) {
	liens, err := s.getBusinessLiens(ctx, businessID, currency)
	if err != nil {
		return nil, fmt.Errorf("get business liens: %w", err)
	}
	return liens, nil
}

// FreezeCustomerWallet freezes a customer's wallet.
func (s *Service) FreezeCustomerWallet(ctx context.Context, customerID, currency string) error {
	err := s.updateCustomerWalletStatus(ctx, customerID, currency, WalletStatusFrozen)
	if err != nil {
		return fmt.Errorf("freeze customer wallet: %w", err)
	}

	s.logger.Info("customer wallet frozen",
		zap.String("customer_id", customerID),
		zap.String("currency", currency),
	)

	return nil
}

// UnfreezeCustomerWallet unfreezes a customer's wallet.
func (s *Service) UnfreezeCustomerWallet(ctx context.Context, customerID, currency string) error {
	err := s.updateCustomerWalletStatus(ctx, customerID, currency, WalletStatusActive)
	if err != nil {
		return fmt.Errorf("unfreeze customer wallet: %w", err)
	}

	s.logger.Info("customer wallet unfrozen",
		zap.String("customer_id", customerID),
		zap.String("currency", currency),
	)

	return nil
}

// FreezeBusinessWallet freezes a business's wallet.
func (s *Service) FreezeBusinessWallet(ctx context.Context, businessID, currency string) error {
	err := s.updateBusinessWalletStatus(ctx, businessID, currency, WalletStatusFrozen)
	if err != nil {
		return fmt.Errorf("freeze business wallet: %w", err)
	}

	s.logger.Info("business wallet frozen",
		zap.String("business_id", businessID),
		zap.String("currency", currency),
	)

	return nil
}

// UnfreezeBusinessWallet unfreezes a business's wallet.
func (s *Service) UnfreezeBusinessWallet(ctx context.Context, businessID, currency string) error {
	err := s.updateBusinessWalletStatus(ctx, businessID, currency, WalletStatusActive)
	if err != nil {
		return fmt.Errorf("unfreeze business wallet: %w", err)
	}

	s.logger.Info("business wallet unfrozen",
		zap.String("business_id", businessID),
		zap.String("currency", currency),
	)

	return nil
}

// ListAllLedgerEntries retrieves all wallet ledger entries across customers and businesses (admin).
func (s *Service) ListAllLedgerEntries(ctx context.Context, filter GlobalLedgerFilter) ([]LedgerEntry, int64, error) {
	entries, total, err := s.listAllLedgerEntries(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list all ledger entries: %w", err)
	}
	return entries, total, nil
}

// ListAllWallets lists all wallets across customers and businesses (admin).
func (s *Service) ListAllWallets(ctx context.Context, filter WalletFilter) ([]WalletDetail, int64, error) {
	wallets, total, err := s.listAllWallets(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list all wallets: %w", err)
	}
	return wallets, total, nil
}

// GetWalletByID retrieves a wallet by ID with full details (admin).
func (s *Service) GetWalletByID(ctx context.Context, id int64) (*WalletDetail, error) {
	wallet, err := s.getWalletByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get wallet by ID: %w", err)
	}
	return wallet, nil
}

// GetWalletTransactions retrieves transactions for a wallet by wallet ID (admin).
func (s *Service) GetWalletTransactions(ctx context.Context, walletID int64, ownerType WalletType, filter TransactionFilter) ([]LedgerEntry, int64, error) {
	entries, total, err := s.getWalletTransactionsByID(ctx, walletID, ownerType, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("get wallet transactions: %w", err)
	}
	return entries, total, nil
}
