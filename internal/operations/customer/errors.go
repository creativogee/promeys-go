package customer

import "errors"

var (
	// ErrNotFound is returned when a customer is not found.
	ErrNotFound = errors.New("customer not found")

	// ErrEmailExists is returned when attempting to create/update with an existing email.
	ErrEmailExists = errors.New("email already exists")

	// ErrPhoneExists is returned when attempting to create/update with an existing phone number.
	ErrPhoneExists = errors.New("phone number already exists")

	// ErrBVNExists is returned when attempting to update with an existing BVN hash.
	ErrBVNExists = errors.New("BVN already registered")

	// ErrNINExists is returned when attempting to update with an existing NIN hash.
	ErrNINExists = errors.New("NIN already registered")

	// ErrExternalIDExists is returned when external_id already exists within the business context.
	ErrExternalIDExists = errors.New("external ID already exists")

	// ErrInvalidStatus is returned when an invalid status is provided.
	ErrInvalidStatus = errors.New("invalid customer status")

	// ErrInvalidKYCLevel is returned when an invalid KYC level is provided.
	ErrInvalidKYCLevel = errors.New("invalid KYC level")

	// ErrAccountSuspended is returned when the customer account is suspended.
	ErrAccountSuspended = errors.New("customer account is suspended")

	// ErrAccountDeleted is returned when the customer account is deleted.
	ErrAccountDeleted = errors.New("customer account is deleted")

	// ErrInvalidCredentials is returned when login credentials are invalid.
	ErrInvalidCredentials = errors.New("invalid credentials")
)
