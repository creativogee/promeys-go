package transaction

import "errors"

var (
	// ErrNotFound is returned when a transaction is not found.
	ErrNotFound = errors.New("transaction not found")

	// ErrDuplicateReference is returned when a duplicate reference is used.
	ErrDuplicateReference = errors.New("duplicate transaction reference")

	// ErrInvalidStatus is returned when an invalid status transition is attempted.
	ErrInvalidStatus = errors.New("invalid status transition")

	// ErrAlreadyCompleted is returned when trying to update a completed transaction.
	ErrAlreadyCompleted = errors.New("transaction already completed")

	// ErrAlreadyFailed is returned when trying to update a failed transaction.
	ErrAlreadyFailed = errors.New("transaction already failed")

	// ErrAlreadyReversed is returned when trying to update a reversed transaction.
	ErrAlreadyReversed = errors.New("transaction already reversed")

	// ErrInvalidAmount is returned when an invalid amount is provided.
	ErrInvalidAmount = errors.New("invalid transaction amount")

	// ErrStaleStateTransition is returned when the transaction status has changed since it was read.
	ErrStaleStateTransition = errors.New("transaction state has changed since it was read")
)
