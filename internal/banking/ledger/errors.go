package ledger

import "errors"

var (
	// ErrAccountNotFound is returned when a GL account is not found.
	ErrAccountNotFound = errors.New("GL account not found")

	// ErrInvalidAccountCode is returned when an invalid account code is provided.
	ErrInvalidAccountCode = errors.New("invalid account code")

	// ErrInvalidCurrency is returned when an invalid currency is provided.
	ErrInvalidCurrency = errors.New("invalid currency")

	// ErrInvalidPeriod is returned when an invalid reporting period is provided.
	ErrInvalidPeriod = errors.New("invalid reporting period")
)
