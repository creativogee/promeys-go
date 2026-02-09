package schedule

import "errors"

var (
	// ErrNotFound is returned when a schedule is not found.
	ErrNotFound = errors.New("schedule not found")

	// ErrInvalidFrequency is returned when the frequency configuration is invalid.
	ErrInvalidFrequency = errors.New("invalid frequency configuration")

	// ErrInvalidTrigger is returned when the trigger type is invalid for the operation.
	ErrInvalidTrigger = errors.New("invalid trigger type")

	// ErrAlreadyPaused is returned when trying to pause an already paused schedule.
	ErrAlreadyPaused = errors.New("schedule already paused")

	// ErrAlreadyActive is returned when trying to resume an already active schedule.
	ErrAlreadyActive = errors.New("schedule already active")

	// ErrVersionConflict is returned when the version does not match (optimistic locking).
	ErrVersionConflict = errors.New("version conflict: schedule was modified")

	// ErrInvalidOwnerType is returned when an invalid owner type is provided.
	ErrInvalidOwnerType = errors.New("invalid owner type")

	// ErrInvalidCategory is returned when the category is invalid.
	ErrInvalidCategory = errors.New("invalid schedule category")

	// ErrInvalidDayOfWeek is returned when day_of_week is out of range (0-6).
	ErrInvalidDayOfWeek = errors.New("day_of_week must be between 0 (Sunday) and 6 (Saturday)")

	// ErrInvalidDayOfMonth is returned when day_of_month is out of range (1-31).
	ErrInvalidDayOfMonth = errors.New("day_of_month must be between 1 and 31")

	// ErrInvalidTimeOfDay is returned when time_of_day format is invalid.
	ErrInvalidTimeOfDay = errors.New("time_of_day must be in HH:MM format (24-hour)")

	// ErrExecutionNotFound is returned when a schedule execution is not found.
	ErrExecutionNotFound = errors.New("execution not found")

	// ErrDeleted is returned when trying to operate on a deleted schedule.
	ErrDeleted = errors.New("schedule has been deleted")
)
