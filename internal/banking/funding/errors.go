package funding

import "errors"

var (
	// ErrMethodNotFound is returned when a funding method is not found.
	ErrMethodNotFound = errors.New("funding method not found")

	// ErrFundingMethodRequired is returned when funding_method_id is not provided.
	ErrFundingMethodRequired = errors.New("funding_method_id is required")

	// ErrMethodInactive is returned when trying to use an inactive funding method.
	ErrMethodInactive = errors.New("funding method is inactive")

	// ErrMethodExpired is returned when trying to use an expired funding method.
	ErrMethodExpired = errors.New("funding method has expired")

	// ErrDuplicateMethod is returned when a duplicate funding method exists.
	ErrDuplicateMethod = errors.New("duplicate funding method")

	// ErrInvalidAmount is returned when an invalid amount is provided.
	ErrInvalidAmount = errors.New("invalid funding amount")

	// ErrInvalidChannel is returned when an unsupported channel is specified.
	ErrInvalidChannel = errors.New("invalid or unsupported funding channel")

	// ErrInvalidCurrency is returned when an invalid currency is specified.
	ErrInvalidCurrency = errors.New("invalid currency")

	// ErrWalletNotFound is returned when the target wallet is not found.
	ErrWalletNotFound = errors.New("wallet not found")

	// ErrFundingNotFound is returned when a funding request is not found.
	ErrFundingNotFound = errors.New("funding request not found")

	// ErrFundingAlreadyCompleted is returned when trying to modify a completed funding.
	ErrFundingAlreadyCompleted = errors.New("funding request already completed")

	// ErrFundingAlreadyFailed is returned when trying to modify a failed funding.
	ErrFundingAlreadyFailed = errors.New("funding request already failed")

	// ErrOwnerMismatch is returned when the owner doesn't match the funding request.
	ErrOwnerMismatch = errors.New("funding request owner mismatch")

	// ErrMandateRequired is returned when a bank_account funding method has no mandate.
	ErrMandateRequired = errors.New("mandate required for bank account funding")

	// ErrDuplicateTransaction is returned when a transaction with the same consumer_reference or reference already exists.
	ErrDuplicateTransaction = errors.New("transaction with same reference already exists")

	// ErrProviderUnavailable is returned when the payment provider is unavailable.
	ErrProviderUnavailable = errors.New("payment provider unavailable")

	// ErrVerificationFailed is returned when funding verification fails.
	ErrVerificationFailed = errors.New("funding verification failed")

	// ErrKYCLimitExceeded is returned when the funding amount would exceed the customer's KYC limits.
	ErrKYCLimitExceeded = errors.New("limits exceeded. Please complete KYC.")
)
