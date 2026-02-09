package permission

import "errors"

var (
	// ErrNotFound is returned when a permission is not found.
	ErrNotFound = errors.New("permission not found")

	// ErrAlreadyExists is returned when a permission with the same resource:action already exists.
	ErrAlreadyExists = errors.New("permission already exists")

	// ErrInUse is returned when attempting to delete a permission that is assigned to roles.
	ErrInUse = errors.New("permission is in use")
)
