package audit

import "errors"

var (
	// ErrNotFound is returned when an audit log entry is not found.
	ErrNotFound = errors.New("audit log entry not found")

	// ErrInvalidAction is returned when an invalid action is provided.
	ErrInvalidAction = errors.New("invalid audit action")

	// ErrInvalidSeverity is returned when an invalid severity is provided.
	ErrInvalidSeverity = errors.New("invalid audit severity")
)
