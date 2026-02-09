package role

import "errors"

var (
	// ErrNotFound is returned when a role is not found.
	ErrNotFound = errors.New("role not found")

	// ErrAlreadyExists is returned when a role with the same name already exists.
	ErrAlreadyExists = errors.New("role already exists")

	// ErrInUse is returned when attempting to delete a role that is assigned to admins.
	ErrInUse = errors.New("role is in use")

	// ErrRoleAlreadyAssigned is returned when trying to assign a role already assigned to an admin.
	ErrRoleAlreadyAssigned = errors.New("role already assigned to admin")

	// ErrPermissionAlreadyAssigned is returned when trying to assign a permission already assigned to a role.
	ErrPermissionAlreadyAssigned = errors.New("permission already assigned to role")
)
