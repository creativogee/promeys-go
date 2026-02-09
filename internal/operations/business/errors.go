package business

import "errors"

var (
	// ErrNotFound is returned when a business is not found.
	ErrNotFound = errors.New("business not found")

	// ErrEmailExists is returned when attempting to create/update with an existing email.
	ErrEmailExists = errors.New("email already exists")

	// ErrPhoneExists is returned when attempting to create/update with an existing phone number.
	ErrPhoneExists = errors.New("phone number already exists")

	// ErrNameExists is returned when attempting to create/update with an existing business name.
	ErrNameExists = errors.New("business name already exists")

	// ErrRCNumberExists is returned when attempting to update with an existing RC number hash.
	ErrRCNumberExists = errors.New("RC number already registered")

	// ErrRegistrationNumberExists is returned when country+registration_number already exists.
	ErrRegistrationNumberExists = errors.New("registration number already exists for this country")

	// ErrExternalIDExists is returned when external_id already exists.
	ErrExternalIDExists = errors.New("external ID already exists")

	// ErrInvalidStatus is returned when an invalid status is provided.
	ErrInvalidStatus = errors.New("invalid business status")

	// ErrInvalidKYBLevel is returned when an invalid KYB level is provided.
	ErrInvalidKYBLevel = errors.New("invalid KYB level")

	// ErrAccountSuspended is returned when the business account is suspended.
	ErrAccountSuspended = errors.New("business account is suspended")

	// ErrAccountDeleted is returned when the business account is deleted.
	ErrAccountDeleted = errors.New("business account is deleted")

	// ErrInvalidCredentials is returned when login credentials are invalid.
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrHoldingNotFound is returned when the holding company is not found.
	ErrHoldingNotFound = errors.New("holding company not found")
)
