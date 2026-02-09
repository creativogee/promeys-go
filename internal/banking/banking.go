// Package banking provides the Core Banking Services (CBS) domain.
// This package contains all CBN-regulated financial operations including:
// - Wallet management (customer and business)
// - General ledger and wallet ledgers
// - Double-entry journal bookkeeping
// - Transaction processing
// - Pockets (savings sub-accounts)
// - Funding and withdrawals
// - Reconciliation
// - Financial reporting
//
// IMPORTANT: Do not import internal/operations except internal/operations/notification
// (transactional outbox enqueue for user notifications). No other operations/* imports.
// Cross-domain communication otherwise uses interfaces defined here.
package banking

import (
	"context"

	"github.com/shopspring/decimal"
)

// WalletService defines operations that other domains can use to interact with wallets.
// This interface is implemented by the wallet module and can be used by operations.
type WalletService interface {
	// GetCustomerBalance returns the available balance for a customer's wallet.
	GetCustomerBalance(ctx context.Context, customerID string, currency string) (decimal.Decimal, error)

	// GetBusinessBalance returns the available balance for a business's wallet.
	GetBusinessBalance(ctx context.Context, businessID string, currency string) (decimal.Decimal, error)

	// CreateCustomerWallet creates a new wallet for a customer.
	CreateCustomerWallet(ctx context.Context, params CreateWalletParams) (*Wallet, error)

	// CreateBusinessWallet creates a new wallet for a business.
	CreateBusinessWallet(ctx context.Context, params CreateWalletParams) (*Wallet, error)
}

// CreateWalletParams contains parameters for creating a wallet.
type CreateWalletParams struct {
	OwnerID  string
	Currency string
	Country  string
}

// Wallet represents a wallet entity (customer or business).
type Wallet struct {
	ID       int64
	OwnerID  string
	Currency string
	Status   string
}

// TransactionService defines operations for transaction processing.
type TransactionService interface {
	// GetTransaction retrieves a transaction by reference.
	GetTransaction(ctx context.Context, reference string) (*Transaction, error)

	// GetTransactionsByOwner retrieves transactions for an owner.
	GetTransactionsByOwner(ctx context.Context, ownerID string, ownerType string, filter TransactionFilter) ([]Transaction, int64, error)
}

// Transaction represents a transaction entity.
type Transaction struct {
	ID              int64
	Reference       string
	TransactionType string
	Amount          decimal.Decimal
	Currency        string
	Status          string
	SenderID        string
	SenderType      string
	RecipientID     string
	RecipientType   string
}

// TransactionFilter contains filters for listing transactions.
type TransactionFilter struct {
	Status   string
	FromDate string
	ToDate   string
	Page     int
	PerPage  int
}

// LedgerService defines operations for ledger access.
type LedgerService interface {
	// GetCustomerWalletLedger retrieves ledger entries for a customer wallet.
	GetCustomerWalletLedger(ctx context.Context, customerID string, currency string, filter LedgerFilter) ([]LedgerEntry, int64, error)

	// GetBusinessWalletLedger retrieves ledger entries for a business wallet.
	GetBusinessWalletLedger(ctx context.Context, businessID string, currency string, filter LedgerFilter) ([]LedgerEntry, int64, error)
}

// LedgerEntry represents a ledger entry.
type LedgerEntry struct {
	ID              int64
	TransactionType string
	DebitAmount     decimal.Decimal
	CreditAmount    decimal.Decimal
	BalanceBefore   decimal.Decimal
	BalanceAfter    decimal.Decimal
	Reference       string
	Narration       string
}

// LedgerFilter contains filters for listing ledger entries.
type LedgerFilter struct {
	FromDate string
	ToDate   string
	Page     int
	PerPage  int
}

// AccountService defines operations for CBS account management.
type AccountService interface {
	// CreateCustomerAccount creates a CBS account for a customer.
	CreateCustomerAccount(ctx context.Context, params CreateAccountParams) error

	// CreateBusinessAccount creates a CBS account for a business.
	CreateBusinessAccount(ctx context.Context, params CreateAccountParams) error

	// GetCustomerAccount retrieves a customer's CBS account.
	GetCustomerAccount(ctx context.Context, customerID string) (*Account, error)

	// GetBusinessAccount retrieves a business's CBS account.
	GetBusinessAccount(ctx context.Context, businessID string) (*Account, error)
}

// CreateAccountParams contains parameters for creating a CBS account.
type CreateAccountParams struct {
	OwnerID       string
	Email         string
	PhoneNumber   string
	Country       string
	AccountNumber string
	FirstName     string
	LastName      string
	Name          string // For business accounts
}

// Account represents a CBS account entity.
type Account struct {
	ID            int64
	OwnerID       string
	AccountNumber string
	Country       string
	KYCLevel      int
}

// TokenService defines token operations for cross-domain use.
type TokenService interface {
	// GetOutstandingExposure returns total pending/approved token amounts for a customer.
	GetOutstandingExposure(ctx context.Context, customerID, currency string) (decimal.Decimal, error)
}

// FundingMethodService defines funding method operations for cross-domain use.
type FundingMethodService interface {
	// GetDefault retrieves the default funding method for an owner.
	GetDefault(ctx context.Context, ownerID string, ownerType string) (*FundingMethod, error)

	// RecordUsage records usage of a funding method.
	RecordUsage(ctx context.Context, id string) error
}

// FundingMethod represents a funding method entity.
type FundingMethod struct {
	ID        string
	OwnerID   string
	OwnerType string
	Type      string
	Provider  string
	Status    string
	IsDefault bool
	Last4     *string
	Currency  string
}

// MandateService defines mandate (direct debit authorization) operations for cross-domain use.
type MandateService interface {
	// GetByOwner retrieves the mandate for an owner.
	GetByOwner(ctx context.Context, ownerID string, ownerType string) (*MandateInfo, error)

	// GetAuthorizationCode retrieves the authorization code for processing.
	GetAuthorizationCode(ctx context.Context, id string) (string, error)

	// ValidateActive validates that a mandate is active and not expired.
	ValidateActive(ctx context.Context, id string) error
}

// MandateInfo represents mandate authorization info for cross-domain use.
type MandateInfo struct {
	ID       string
	BankCode string
	Status   string
	Country  string
}
