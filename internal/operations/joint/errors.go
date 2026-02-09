package joint

import "errors"

var (
	// ErrJointNotFound is returned when a joint is not found.
	ErrJointNotFound = errors.New("joint not found")

	// ErrJointExpired is returned when a joint code has expired.
	ErrJointExpired = errors.New("joint code has expired")

	// ErrJointAlreadyUsed is returned when a joint code has already been used.
	ErrJointAlreadyUsed = errors.New("joint code already used")

	// ErrJointRevoked is returned when a joint code has been revoked.
	ErrJointRevoked = errors.New("joint code has been revoked")

	// ErrSelfLinking is returned when attempting to link to self.
	ErrSelfLinking = errors.New("cannot link to self")

	// ErrUnauthorized is returned when user is not authorized.
	ErrUnauthorized = errors.New("not authorized to access this joint")

	// ErrActiveJointExists is returned when an active joint already exists.
	ErrActiveJointExists = errors.New("active joint code already exists")
)
