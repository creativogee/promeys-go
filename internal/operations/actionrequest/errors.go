package actionrequest

import "errors"

var (
	// ErrNotFound is returned when an action request is not found.
	ErrNotFound = errors.New("action request not found")

	// ErrDuplicateRequestID is returned when a request with the same ID already exists.
	ErrDuplicateRequestID = errors.New("action request with this ID already exists")

	// ErrInvalidStatus is returned when an invalid status is provided.
	ErrInvalidStatus = errors.New("invalid action request status")

	// ErrInvalidActionID is returned when an invalid action ID is provided.
	ErrInvalidActionID = errors.New("invalid action ID")

	// ErrMakerCannotBeChecker is returned when the maker tries to approve their own request.
	ErrMakerCannotBeChecker = errors.New("maker cannot approve their own request")

	// ErrAlreadyDecided is returned when trying to approve/decline an already decided request.
	ErrAlreadyDecided = errors.New("action request has already been decided")

	// ErrExpired is returned when trying to approve/decline an expired request.
	ErrExpired = errors.New("action request has expired")

	// ErrCancelled is returned when trying to approve/decline a cancelled request.
	ErrCancelled = errors.New("action request has been cancelled")

	// ErrInvalidChecker is returned when the checker lacks required permissions.
	ErrInvalidChecker = errors.New("checker does not have required permissions")

	// ErrStepUpRequired is returned when step-up authentication is required but not provided.
	ErrStepUpRequired = errors.New("step-up authentication required")

	// ErrEffectAlreadyApplied is returned when trying to apply an effect that's already been applied.
	ErrEffectAlreadyApplied = errors.New("action effect has already been applied")

	// ErrEffectFailed is returned when applying the action effect fails.
	ErrEffectFailed = errors.New("failed to apply action effect")

	// ErrSLABreached is returned when the SLA has been breached (for escalation tracking).
	ErrSLABreached = errors.New("action request SLA has been breached")
)
