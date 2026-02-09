package sponsor

import "errors"

var (
	// ErrSponsorNotFound is returned when a sponsor is not found.
	ErrSponsorNotFound = errors.New("sponsor not found")

	// ErrDuplicateSponsorCode is returned when a duplicate sponsor code is used.
	ErrDuplicateSponsorCode = errors.New("duplicate sponsor code")

	// ErrSponsorInactive is returned when trying to use an inactive sponsor.
	ErrSponsorInactive = errors.New("sponsor is inactive")

	// ErrNostroAccountNotFound is returned when a nostro account is not found.
	ErrNostroAccountNotFound = errors.New("nostro account not found")

	// ErrDuplicateNostroAccount is returned when a duplicate nostro account exists.
	ErrDuplicateNostroAccount = errors.New("duplicate nostro account code")

	// ErrNostroAccountInactive is returned when trying to use an inactive nostro account.
	ErrNostroAccountInactive = errors.New("nostro account is inactive")

	// ErrInstructionNotFound is returned when an instruction is not found.
	ErrInstructionNotFound = errors.New("instruction not found")

	// ErrDuplicateInstruction is returned when a duplicate instruction reference is used.
	ErrDuplicateInstruction = errors.New("duplicate instruction reference")

	// ErrInvalidInstructionStatus is returned when an invalid status transition is attempted.
	ErrInvalidInstructionStatus = errors.New("invalid instruction status transition")

	// ErrInstructionAlreadyCompleted is returned when trying to update a completed instruction.
	ErrInstructionAlreadyCompleted = errors.New("instruction already completed")

	// ErrInstructionAlreadyFailed is returned when trying to update a failed instruction.
	ErrInstructionAlreadyFailed = errors.New("instruction already failed")

	// ErrInstructionTerminal is returned when an instruction is in a terminal state.
	ErrInstructionTerminal = errors.New("instruction is in a terminal state")
)
