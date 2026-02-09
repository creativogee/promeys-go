package customeraccount

import "errors"

// ErrAlreadyExists is returned when a customer account already exists for the customer.
var ErrAlreadyExists = errors.New("customer account already exists")

// ErrNotFound is returned when a customer account is not found.
var ErrNotFound = errors.New("customer account not found")
