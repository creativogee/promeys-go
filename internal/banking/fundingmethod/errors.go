package fundingmethod

import "errors"

var (
	// ErrFundingMethodNotFound is returned when a funding method is not found.
	ErrFundingMethodNotFound = errors.New("funding method not found")

	// ErrFundingMethodExpired is returned when a funding method has expired.
	ErrFundingMethodExpired = errors.New("funding method has expired")

	// ErrFundingMethodInactive is returned when a funding method is inactive.
	ErrFundingMethodInactive = errors.New("funding method is inactive")

	// ErrUnauthorized is returned when user is not authorized.
	ErrUnauthorized = errors.New("not authorized to access this funding method")

	// ErrCannotDeleteDefault is returned when attempting to delete a default funding method.
	ErrCannotDeleteDefault = errors.New("cannot delete default funding method")

	// ErrInvalidExpiryDate is returned when the expiry date is invalid.
	ErrInvalidExpiryDate = errors.New("invalid expiry date")

	// ErrPermanentVAAlreadyExists is returned when the wallet already has a permanent
	// virtual account for this provider (one per wallet and provider).
	ErrPermanentVAAlreadyExists = errors.New("wallet already has a permanent virtual account for this payment provider")
)
