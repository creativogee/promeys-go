package wallet

import "errors"

var (
	// ErrNotFound is returned when a wallet is not found.
	ErrNotFound = errors.New("wallet not found")

	// ErrAlreadyExists is returned when a wallet already exists for owner/currency.
	ErrAlreadyExists = errors.New("wallet already exists")

	// ErrInsufficientBalance is returned when there's insufficient available balance.
	ErrInsufficientBalance = errors.New("insufficient balance")

	// ErrWalletFrozen is returned when the wallet is frozen.
	ErrWalletFrozen = errors.New("wallet is frozen")

	// ErrWalletClosed is returned when the wallet is closed.
	ErrWalletClosed = errors.New("wallet is closed")

	// ErrLienNotFound is returned when a lien is not found.
	ErrLienNotFound = errors.New("lien not found")

	// ErrLienAlreadyReleased is returned when attempting to release an already released lien.
	ErrLienAlreadyReleased = errors.New("lien already released")

	// ErrLienExpired is returned when attempting to release an expired lien.
	ErrLienExpired = errors.New("lien has expired")

	// ErrInvalidCurrency is returned when an invalid currency is provided.
	ErrInvalidCurrency = errors.New("invalid currency")

	// ErrInvalidAmount is returned when an invalid amount is provided.
	ErrInvalidAmount = errors.New("invalid amount")
)
