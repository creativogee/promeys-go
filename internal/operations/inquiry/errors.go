package inquiry

import "errors"

var (
	ErrNotFound           = errors.New("inquiry not found")
	ErrUnauthorized       = errors.New("not authorized to access this inquiry")
	ErrInvalidTransition  = errors.New("invalid status transition")
	ErrAlreadyTerminal    = errors.New("inquiry is already closed, cancelled, or expired")
	ErrTargetNotFound     = errors.New("target business not found")
	ErrTargetNotActive    = errors.New("target business is not active")
	ErrContactRequired    = errors.New("at least one contact method must be shared")
	ErrContactMissing     = errors.New("selected contact not available in your profile")
)
