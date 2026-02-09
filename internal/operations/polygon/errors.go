package polygon

import "errors"

var (
	// ErrPolygonNotFound is returned when a polygon is not found.
	ErrPolygonNotFound = errors.New("polygon not found")

	// ErrPolygonAlreadyExists is returned when a polygon already exists for this business.
	ErrPolygonAlreadyExists = errors.New("polygon already exists for this business")

	// ErrInvalidGeometry is returned when an invalid polygon geometry is provided.
	ErrInvalidGeometry = errors.New("invalid polygon geometry")

	// ErrPolygonOverlap is returned when a polygon overlaps with an existing polygon.
	ErrPolygonOverlap = errors.New("polygon overlaps with existing polygon")

	// ErrApprovalNotFound is returned when an approval is not found.
	ErrApprovalNotFound = errors.New("approval not found")

	// ErrApprovalAlreadyProcessed is returned when an approval has already been processed.
	ErrApprovalAlreadyProcessed = errors.New("approval already processed")

	// ErrVerificationNotFound is returned when a verification request is not found.
	ErrVerificationNotFound = errors.New("verification request not found")

	// ErrVerificationAlreadyCompleted is returned when a verification has already been completed.
	ErrVerificationAlreadyCompleted = errors.New("verification already completed")

	// ErrPricingConfigNotFound is returned when a pricing config is not found.
	ErrPricingConfigNotFound = errors.New("pricing config not found")

	// ErrUnauthorized is returned when not authorized to access a polygon.
	ErrUnauthorized = errors.New("not authorized to access this polygon")

	// ErrAreaExceedsMax is returned when polygon area exceeds maximum allowed.
	ErrAreaExceedsMax = errors.New("polygon area exceeds maximum allowed")

	// ErrAreaBelowMin is returned when polygon area is below minimum required.
	ErrAreaBelowMin = errors.New("polygon area below minimum required")

	// ErrPendingApprovalExists is returned when there's already a pending approval.
	ErrPendingApprovalExists = errors.New("pending approval already exists for this polygon")
)
