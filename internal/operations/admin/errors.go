package admin

import "errors"

var (
	// ErrNotFound is returned when an admin is not found.
	ErrNotFound = errors.New("admin not found")

	// ErrAlreadyExists is returned when an admin with the same email already exists.
	ErrAlreadyExists = errors.New("admin already exists")

	// ErrInactive is returned when an admin account is inactive.
	ErrInactive = errors.New("admin account is inactive")

	// ErrLocked is returned when an admin account is locked due to failed login attempts.
	ErrLocked = errors.New("admin account is locked")

	// ErrInvalidCredentials is returned when login credentials are invalid.
	ErrInvalidCredentials = errors.New("invalid credentials")
)
