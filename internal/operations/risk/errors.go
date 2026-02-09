package risk

import "errors"

// Domain errors for risk operations.
var (
	ErrRiskLimitNotFound    = errors.New("risk limit not found")
	ErrRiskLimitExists      = errors.New("risk limit already exists")
	ErrInvalidRiskLevel     = errors.New("invalid risk level")
	ErrInvalidLimitType     = errors.New("invalid limit type")
	ErrCustomerRiskNotFound = errors.New("customer risk assessment not found")
)
