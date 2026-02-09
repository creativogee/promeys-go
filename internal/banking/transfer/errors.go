package transfer

import "errors"

var (
	// ErrInvalidTransfer is returned when transfer parameters are invalid.
	ErrInvalidTransfer = errors.New("invalid transfer parameters")
	// ErrInsufficientBalance is returned when sender has insufficient available balance.
	ErrInsufficientBalance = errors.New("insufficient balance")
	// ErrPostingFailed is returned when the journal posting fails.
	ErrPostingFailed = errors.New("transfer posting failed")
	// ErrAccountNotFound is returned when account_number + bank_code lookup finds no account.
	ErrAccountNotFound = errors.New("account not found")
	// ErrUnsupportedBankCode is returned when bank_code is not yet supported (e.g. external NUBAN).
	ErrUnsupportedBankCode = errors.New("unsupported bank code; only Promeys (001) is supported")
	// ErrBankCodeRequired is returned when account_number is provided without bank_code.
	ErrBankCodeRequired = errors.New("bank_code is required when account_number is provided")
)
