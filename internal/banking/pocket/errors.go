package pocket

import "errors"

var (
	// ErrNotFound is returned when a pocket is not found.
	ErrNotFound = errors.New("pocket not found")

	// ErrAlreadyExists is returned when a pocket with the same name already exists.
	ErrAlreadyExists = errors.New("pocket already exists")

	// ErrInsufficientBalance is returned when there's insufficient balance for withdrawal.
	ErrInsufficientBalance = errors.New("insufficient pocket balance")

	// ErrPocketClosed is returned when operating on a closed pocket.
	ErrPocketClosed = errors.New("pocket is closed")

	// ErrPocketDeleted is returned when operating on a deleted pocket.
	ErrPocketDeleted = errors.New("pocket is deleted")

	// ErrInvalidAmount is returned when an invalid amount is provided.
	ErrInvalidAmount = errors.New("invalid amount")

	// ErrWalletNotFound is returned when the customer wallet is not found.
	ErrWalletNotFound = errors.New("customer wallet not found")

	// ErrPostingFailed is returned when journal posting fails.
	ErrPostingFailed = errors.New("posting failed")

	// ErrHasBalance is returned when trying to delete a pocket with balance.
	ErrHasBalance = errors.New("cannot delete pocket with balance")
)
