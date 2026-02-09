package http

import (
	"errors"
	"net/http"
)

// Common error codes.
const (
	CodeBadRequest          = "BAD_REQUEST"
	CodeUnauthorized        = "UNAUTHORIZED"
	CodeForbidden           = "FORBIDDEN"
	CodeNotFound            = "NOT_FOUND"
	CodeConflict            = "CONFLICT"
	CodeValidationFailed    = "VALIDATION_FAILED"
	CodeInternalError       = "INTERNAL_ERROR"
	CodeServiceUnavailable  = "SERVICE_UNAVAILABLE"
	CodeInsufficientBalance = "INSUFFICIENT_BALANCE"
	CodeInvalidCredentials  = "INVALID_CREDENTIALS"
	CodeTokenExpired        = "TOKEN_EXPIRED"
	CodeTokenInvalid        = "TOKEN_INVALID"
	CodeAccountSuspended    = "ACCOUNT_SUSPENDED"
	CodeAccountLocked       = "ACCOUNT_LOCKED"
	CodeDuplicateEntry      = "DUPLICATE_ENTRY"
	CodeRateLimitExceeded   = "RATE_LIMIT_EXCEEDED"
)

// APIError represents an API error with HTTP status code.
type APIError struct {
	Status  int
	Code    string
	Message string
	Details map[string]string
	Err     error
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

// Unwrap returns the wrapped error.
func (e *APIError) Unwrap() error {
	return e.Err
}

// NewAPIError creates a new API error.
func NewAPIError(status int, code, message string) *APIError {
	return &APIError{
		Status:  status,
		Code:    code,
		Message: message,
	}
}

// WithDetails adds details to the error.
func (e *APIError) WithDetails(details map[string]string) *APIError {
	e.Details = details
	return e
}

// WithError wraps an underlying error.
func (e *APIError) WithError(err error) *APIError {
	e.Err = err
	return e
}

// Common API errors.
var (
	ErrBadRequest          = NewAPIError(http.StatusBadRequest, CodeBadRequest, "Bad request")
	ErrUnauthorized        = NewAPIError(http.StatusUnauthorized, CodeUnauthorized, "Unauthorized")
	ErrForbidden           = NewAPIError(http.StatusForbidden, CodeForbidden, "Forbidden")
	ErrNotFound            = NewAPIError(http.StatusNotFound, CodeNotFound, "Resource not found")
	ErrConflict            = NewAPIError(http.StatusConflict, CodeConflict, "Resource conflict")
	ErrInternalError       = NewAPIError(http.StatusInternalServerError, CodeInternalError, "Internal server error")
	ErrServiceUnavailable  = NewAPIError(http.StatusServiceUnavailable, CodeServiceUnavailable, "Service unavailable")
	ErrInsufficientBalance = NewAPIError(http.StatusUnprocessableEntity, CodeInsufficientBalance, "Insufficient balance")
	ErrInvalidCredentials  = NewAPIError(http.StatusUnauthorized, CodeInvalidCredentials, "Invalid credentials")
	ErrTokenExpired        = NewAPIError(http.StatusUnauthorized, CodeTokenExpired, "Token expired")
	ErrTokenInvalid        = NewAPIError(http.StatusUnauthorized, CodeTokenInvalid, "Invalid token")
	ErrAccountSuspended    = NewAPIError(http.StatusForbidden, CodeAccountSuspended, "Account suspended")
	ErrAccountLocked       = NewAPIError(http.StatusForbidden, CodeAccountLocked, "Account locked")
	ErrDuplicateEntry      = NewAPIError(http.StatusConflict, CodeDuplicateEntry, "Duplicate entry")
	ErrRateLimitExceeded   = NewAPIError(http.StatusTooManyRequests, CodeRateLimitExceeded, "Rate limit exceeded")
)

// HandleError writes an appropriate error response based on the error type.
func HandleError(w http.ResponseWriter, err error) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		if apiErr.Details != nil {
			ErrorWithDetails(w, apiErr.Status, apiErr.Code, apiErr.Message, apiErr.Details)
		} else {
			Error(w, apiErr.Status, apiErr.Code, apiErr.Message)
		}
		return
	}

	// Default to internal error for unknown errors
	InternalError(w, "")
}

// ErrorMapper maps domain errors to API errors.
type ErrorMapper struct {
	mappings map[error]*APIError
}

// NewErrorMapper creates a new error mapper.
func NewErrorMapper() *ErrorMapper {
	return &ErrorMapper{
		mappings: make(map[error]*APIError),
	}
}

// Register registers a mapping from a domain error to an API error.
func (m *ErrorMapper) Register(domainErr error, apiErr *APIError) *ErrorMapper {
	m.mappings[domainErr] = apiErr
	return m
}

// Map maps a domain error to an API error.
func (m *ErrorMapper) Map(err error) *APIError {
	for domainErr, apiErr := range m.mappings {
		if errors.Is(err, domainErr) {
			return apiErr
		}
	}
	return nil
}

// HandleMappedError handles an error using the error mapper.
func (m *ErrorMapper) HandleMappedError(w http.ResponseWriter, err error) bool {
	if apiErr := m.Map(err); apiErr != nil {
		HandleError(w, apiErr)
		return true
	}
	return false
}
