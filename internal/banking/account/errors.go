package account

import "errors"

var (
	// ErrNotFound is returned when an account is not found.
	ErrNotFound = errors.New("account not found")

	// ErrCodeExists is returned when attempting to create an account with an existing code.
	ErrCodeExists = errors.New("account code already exists")

	// ErrParentNotFound is returned when the parent account is not found.
	ErrParentNotFound = errors.New("parent account not found")

	// ErrInvalidHierarchy is returned when the account hierarchy is invalid.
	ErrInvalidHierarchy = errors.New("invalid account hierarchy")

	// ErrSystemAccount is returned when attempting to modify a system account.
	ErrSystemAccount = errors.New("cannot modify system account")

	// ErrHasChildren is returned when attempting to delete an account with children.
	ErrHasChildren = errors.New("cannot delete account with children")

	// ErrHasTransactions is returned when attempting to delete an account with transactions.
	ErrHasTransactions = errors.New("cannot delete account with transactions")

	// ErrInvalidAccountType is returned when an invalid account type is provided.
	ErrInvalidAccountType = errors.New("invalid account type")

	// ErrInvalidNormalBalance is returned when an invalid normal balance is provided.
	ErrInvalidNormalBalance = errors.New("invalid normal balance")
)
