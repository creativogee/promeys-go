package lien

import "errors"

var (
	// ErrNotFound is returned when a lien is not found.
	ErrNotFound = errors.New("lien not found")

	// ErrAlreadyReleased is returned when trying to release an already released lien.
	ErrAlreadyReleased = errors.New("lien already released")

	// ErrAlreadyExpired is returned when trying to operate on an expired lien.
	ErrAlreadyExpired = errors.New("lien already expired")

	// ErrInsufficientBalance is returned when the wallet has insufficient balance for a lien.
	ErrInsufficientBalance = errors.New("insufficient balance for lien")

	// ErrWalletNotFound is returned when the wallet is not found.
	ErrWalletNotFound = errors.New("wallet not found")

	// ErrInvalidOwnerType is returned when an invalid owner type is provided.
	ErrInvalidOwnerType = errors.New("invalid owner type")

	// ErrInvalidStatus is returned when trying to perform an operation on a lien with invalid status.
	ErrInvalidStatus = errors.New("invalid lien status for operation")

	// ErrInvalidExpiresAt is returned when the expiration date is invalid.
	ErrInvalidExpiresAt = errors.New("expiration date must be in the future")
)
