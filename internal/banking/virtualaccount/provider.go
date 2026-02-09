package virtualaccount

import "context"

// CreateForFundingMethodParams contains parameters for creating a VA when a funding method is added.
type CreateForFundingMethodParams struct {
	FundingMethodID string
	OwnerID         string
	OwnerType       string
	Currency        string
	Country         string
	AccountName     string
	Provider        string
}

// CreateForFundingMethodResult contains the result from the partner bank.
type CreateForFundingMethodResult struct {
	AccountNumber     string
	AccountName       string
	BankName          string
	BankCode          string
	ProviderReference string
}

// Provider creates dedicated virtual accounts via a payment provider (e.g. Paystack).
// When a permanent VA funding method is added, the partner bank issues the account_number;
// the caller updates the funding method with the result.
type Provider interface {
	CreateForFundingMethod(ctx context.Context, params CreateForFundingMethodParams) (*CreateForFundingMethodResult, error)
}
