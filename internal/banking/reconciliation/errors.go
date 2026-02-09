package reconciliation

import "errors"

var (
	// ErrSessionNotFound is returned when a reconciliation session is not found.
	ErrSessionNotFound = errors.New("reconciliation session not found")

	// ErrItemNotFound is returned when a reconciliation item is not found.
	ErrItemNotFound = errors.New("reconciliation item not found")

	// ErrAlreadyMatched is returned when trying to match an already matched item.
	ErrAlreadyMatched = errors.New("item is already matched")

	// ErrAlreadyCompleted is returned when trying to modify a completed session.
	ErrAlreadyCompleted = errors.New("reconciliation session is already completed")

	// ErrInvalidDateRange is returned when the date range is invalid.
	ErrInvalidDateRange = errors.New("invalid date range: end date must be after start date")

	// ErrItemSourceMismatch is returned when trying to match items of the same source.
	ErrItemSourceMismatch = errors.New("cannot match items of the same source")

	// ErrNoItemsToReconcile is returned when there are no items to reconcile.
	ErrNoItemsToReconcile = errors.New("no items to reconcile")

	// ErrInvalidImportFile is returned when the import file is invalid.
	ErrInvalidImportFile = errors.New("invalid import file format")

	// ErrNostroAccountNotFound is returned when the nostro account is not found.
	ErrNostroAccountNotFound = errors.New("nostro account not found")

	// ErrCrossSessionMatch is returned when items from different sessions are matched.
	ErrCrossSessionMatch = errors.New("cannot match items from different sessions")

	// ErrSessionImmutable is returned when attempting to mutate a completed session.
	ErrSessionImmutable = errors.New("reconciliation session is immutable")

	// ErrInvalidItemTransition is returned when an item transition is invalid.
	ErrInvalidItemTransition = errors.New("invalid reconciliation item transition")

	// ErrApprovalRequired is returned when completion is attempted before approval.
	ErrApprovalRequired = errors.New("reconciliation session approval is required before completion")
)
