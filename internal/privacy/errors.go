package privacy

import "errors"

// Domain errors for privacy operations.
var (
	ErrDSRNotFound         = errors.New("dsr request not found")
	ErrDataBreachNotFound  = errors.New("data breach not found")
	ErrConsentNotFound     = errors.New("consent record not found")
	ErrInvalidDSRType      = errors.New("invalid dsr type")
	ErrInvalidDSRStatus    = errors.New("invalid dsr status")
	ErrDSRAlreadyFulfilled = errors.New("dsr already fulfilled")
	ErrUnauthorizedAction  = errors.New("unauthorized action")
	ErrSLAExpired          = errors.New("sla deadline expired")
)
