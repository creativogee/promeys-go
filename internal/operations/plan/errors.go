package plan

import "errors"

var (
	// ErrPlanNotFound is returned when a plan is not found.
	ErrPlanNotFound = errors.New("plan not found")

	// ErrPlanAlreadyExists is returned when a plan with the same code already exists.
	ErrPlanAlreadyExists = errors.New("plan with this code already exists")

	// ErrPlanInUse is returned when attempting to delete a plan that has active subscriptions.
	ErrPlanInUse = errors.New("plan is in use by active subscriptions")
)
