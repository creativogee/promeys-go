package subscription

import "errors"

var (
	// ErrSubscriptionNotFound is returned when a subscription is not found.
	ErrSubscriptionNotFound = errors.New("subscription not found")

	// ErrSubscriptionAlreadyExists is returned when an active subscription already exists.
	ErrSubscriptionAlreadyExists = errors.New("active subscription already exists")

	// ErrSubscriptionInactive is returned when the subscription is not active.
	ErrSubscriptionInactive = errors.New("subscription is not active")

	// ErrInvoiceNotFound is returned when an invoice is not found.
	ErrInvoiceNotFound = errors.New("invoice not found")

	// ErrInsufficientKYBLevel is returned when KYB level is insufficient.
	ErrInsufficientKYBLevel = errors.New("insufficient KYB level for this feature")

	// ErrInvalidBillingCycle is returned when the billing cycle is invalid.
	ErrInvalidBillingCycle = errors.New("invalid billing cycle")

	// ErrBusinessNotActive is returned when the business is not active.
	ErrBusinessNotActive = errors.New("business must be active")

	// ErrPolygonNotFound is returned when a polygon is not found.
	ErrPolygonNotFound = errors.New("polygon not found")

	// ErrUnauthorized is returned when user is not authorized to access the resource.
	ErrUnauthorized = errors.New("unauthorized access")
)
