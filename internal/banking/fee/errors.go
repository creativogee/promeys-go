package fee

import "errors"

var (
	ErrConfigNotFound           = errors.New("fee config not found")
	ErrConfigAlreadyExists      = errors.New("fee config already exists for this type/country/currency")
	ErrNoActiveFeeConfig        = errors.New("no active fee config found")
	ErrInvalidCalculationMethod = errors.New("invalid fee calculation method")
)
