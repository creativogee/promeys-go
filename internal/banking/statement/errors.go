package statement

import "errors"

var (
	// ErrNotFound is returned when a statement is not found.
	ErrNotFound = errors.New("statement not found")

	// ErrInvalidDateRange is returned when the date range is invalid.
	ErrInvalidDateRange = errors.New("invalid date range: end date must be after start date")

	// ErrFutureDateRange is returned when the date range extends into the future.
	ErrFutureDateRange = errors.New("date range cannot extend into the future")

	// ErrNoTransactions is returned when there are no transactions in the period.
	ErrNoTransactions = errors.New("no transactions found in the specified period")

	// ErrWalletNotFound is returned when the wallet is not found.
	ErrWalletNotFound = errors.New("wallet not found")

	// ErrInvalidOwnerType is returned when an invalid owner type is provided.
	ErrInvalidOwnerType = errors.New("invalid owner type")

	// ErrStatementGenerating is returned when statement generation is already in progress.
	ErrStatementGenerating = errors.New("statement generation already in progress")

	// ErrStatementFailed is returned when statement generation has failed.
	ErrStatementFailed = errors.New("statement generation failed")
)
