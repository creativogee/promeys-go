package points

import "errors"

var (
	// ErrInsufficientPoints is returned when the points balance is insufficient.
	ErrInsufficientPoints = errors.New("insufficient points balance")

	// ErrRuleNotFound is returned when an earn rule is not found.
	ErrRuleNotFound = errors.New("earn rule not found")

	// ErrBalanceNotFound is returned when a points balance is not found.
	ErrBalanceNotFound = errors.New("points balance not found")

	// ErrTransactionNotFound is returned when a points transaction is not found.
	ErrTransactionNotFound = errors.New("points transaction not found")

	// ErrInvalidOwnerType is returned when an invalid owner type is provided.
	ErrInvalidOwnerType = errors.New("invalid owner type")

	// ErrInvalidPointsAmount is returned when the points amount is invalid.
	ErrInvalidPointsAmount = errors.New("invalid points amount")

	// ErrRuleInactive is returned when trying to use an inactive rule.
	ErrRuleInactive = errors.New("earn rule is inactive")

	// ErrRuleExpired is returned when trying to use an expired rule.
	ErrRuleExpired = errors.New("earn rule has expired")

	// ErrSubscriptionNotFound is returned when no active subscription is found.
	ErrSubscriptionNotFound = errors.New("no active subscription found")

	// ErrSubscriptionInactive is returned when the subscription is not active.
	ErrSubscriptionInactive = errors.New("subscription is not active")
)
