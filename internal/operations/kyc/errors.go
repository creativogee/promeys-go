package kyc

import "errors"

var (
	// ErrBVNAlreadyExists is returned when a BVN hash already exists for another customer.
	ErrBVNAlreadyExists = errors.New("BVN already registered")

	// ErrNINAlreadyExists is returned when a NIN hash already exists for another customer.
	ErrNINAlreadyExists = errors.New("NIN already registered")

	// ErrInvalidTier is returned when an invalid KYC tier number is provided.
	ErrInvalidTier = errors.New("invalid KYC tier")

	// ErrTransactionLimitExceeded is returned when a transaction would exceed daily or cumulative limits.
	ErrTransactionLimitExceeded = errors.New("transaction limit exceeded")

	// ErrKYCDataRequired is returned when no KYC data is provided in a submission.
	ErrKYCDataRequired = errors.New("at least one KYC field must be provided")

	// ErrCustomerNotFound is returned when the customer is not found.
	ErrCustomerNotFound = errors.New("customer not found")

	// ErrBusinessNotFound is returned when the business is not found.
	ErrBusinessNotFound = errors.New("business not found")
)
