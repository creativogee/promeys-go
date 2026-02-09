package systemlog

import "errors"

// ErrLogNotFound is returned when a log entry is not found.
var ErrLogNotFound = errors.New("log not found")
