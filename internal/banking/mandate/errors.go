package mandate

import "errors"

var (
	ErrNotFound              = errors.New("mandate not found")
	ErrAlreadyExists         = errors.New("mandate already exists for this account")
	ErrExpired               = errors.New("mandate authorization has expired")
	ErrCancelled             = errors.New("mandate authorization is cancelled")
	ErrInactive              = errors.New("mandate authorization is inactive")
	ErrUnauthorized          = errors.New("not authorized to access this mandate")
	ErrTerminalStatus        = errors.New("mandate is in a terminal state")
	ErrFundingMethodNotFound = errors.New("funding method not found")
)
