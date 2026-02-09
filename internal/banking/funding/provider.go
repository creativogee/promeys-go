package funding

import (
	"context"
	"fmt"

	"github.com/promeys/promeys-go/internal/banking/virtualaccount"
)

// CreateDVAParams contains parameters for creating a dedicated virtual account.
type CreateDVAParams struct {
	WalletID    int64
	OwnerID     string
	OwnerType   string // "customer" or "business"
	Currency    string
	Country     string
	AccountName string
	Provider    string
}

// DVAResult contains the result of creating a dedicated virtual account.
type DVAResult struct {
	AccountNumber     string
	AccountName       string
	BankName          string
	BankCode          string
	ProviderReference string
}

// Provider creates dedicated virtual accounts via a payment provider (e.g. Paystack).
type Provider interface {
	CreateDedicatedAccount(ctx context.Context, params CreateDVAParams) (*DVAResult, error)
	virtualaccount.Provider
}

// MockProvider generates deterministic account numbers for local/dev.
type MockProvider struct{}

// NewMockProvider returns a new MockProvider.
func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

// CreateDedicatedAccount returns a mock DVA with deterministic account number.
func (m *MockProvider) CreateDedicatedAccount(ctx context.Context, params CreateDVAParams) (*DVAResult, error) {
	// Deterministic: 99 + wallet_id zero-padded to 8 digits (NUBAN-like)
	accountNumber := fmt.Sprintf("99%08d", params.WalletID%100000000)
	return &DVAResult{
		AccountNumber:     accountNumber,
		AccountName:       params.AccountName,
		BankName:          "Wema Bank",
		BankCode:          "035",
		ProviderReference: fmt.Sprintf("mock-dva-%d", params.WalletID),
	}, nil
}

// CreateForFundingMethod implements virtualaccount.Provider.
func (m *MockProvider) CreateForFundingMethod(ctx context.Context, params virtualaccount.CreateForFundingMethodParams) (*virtualaccount.CreateForFundingMethodResult, error) {
	// Deterministic: hash funding_method_id to get NUBAN-like number
	h := uint64(0)
	for _, c := range params.FundingMethodID {
		h = h*31 + uint64(c)
	}
	accountNumber := fmt.Sprintf("99%08d", h%100000000)
	return &virtualaccount.CreateForFundingMethodResult{
		AccountNumber:     accountNumber,
		AccountName:       params.AccountName,
		BankName:          "Wema Bank",
		BankCode:          "035",
		ProviderReference: fmt.Sprintf("mock-dva-%s", params.FundingMethodID),
	}, nil
}
