package businessaccount

import "errors"

// ErrAlreadyExists is returned when a business account already exists for the business.
var ErrAlreadyExists = errors.New("business account already exists")

// ErrNotFound is returned when a business account is not found.
var ErrNotFound = errors.New("business account not found")
