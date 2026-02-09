package exchange

import "errors"

var (
	// ErrNotFound is returned when an exchange rate is not found.
	ErrNotFound = errors.New("exchange rate not found")

	// ErrDuplicateRate is returned when a duplicate rate exists for the same date and currency pair.
	ErrDuplicateRate = errors.New("duplicate exchange rate for date and currency pair")

	// ErrInvalidRate is returned when an invalid rate value is provided.
	ErrInvalidRate = errors.New("invalid exchange rate value")

	// ErrInvalidCurrency is returned when an invalid currency code is provided.
	ErrInvalidCurrency = errors.New("invalid currency code")

	// ErrInvalidCountry is returned when an invalid country code is provided.
	ErrInvalidCountry = errors.New("invalid country code")
)
