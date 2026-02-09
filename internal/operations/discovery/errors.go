package discovery

import "errors"

var (
	// ErrFeaturedNotFound is returned when a featured business is not found.
	ErrFeaturedNotFound = errors.New("featured business not found")

	// ErrFeaturedAlreadyExists is returned when a business is already featured.
	ErrFeaturedAlreadyExists = errors.New("business is already featured")

	// ErrTopBusinessNotFound is returned when a top business ranking is not found.
	ErrTopBusinessNotFound = errors.New("top business ranking not found")

	// ErrInvalidDate is returned when an invalid date is provided.
	ErrInvalidDate = errors.New("invalid date")

	// ErrEmptyQuery is returned when search query is empty.
	ErrEmptyQuery = errors.New("search query is required")
)
