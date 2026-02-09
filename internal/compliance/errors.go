package compliance

import "errors"

// Domain errors for compliance operations.
var (
	ErrAMLAlertNotFound     = errors.New("aml alert not found")
	ErrSanctionsHitNotFound = errors.New("sanctions hit not found")
	ErrFraudAlertNotFound   = errors.New("fraud alert not found")
	ErrInvalidStatus        = errors.New("invalid alert status")
	ErrInvalidSeverity      = errors.New("invalid severity level")
	ErrAlertAlreadyResolved = errors.New("alert already resolved")
	ErrUnauthorizedAction   = errors.New("unauthorized action on alert")
)

// Additional compliance errors.
var (
	ErrComplianceCaseNotFound = errors.New("compliance case not found")
	ErrSTRNotFound            = errors.New("str record not found")
	ErrInvalidCaseStatus      = errors.New("invalid case status")
	ErrInvalidSTRStatus       = errors.New("invalid str status")
)
