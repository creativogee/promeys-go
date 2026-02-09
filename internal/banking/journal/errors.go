package journal

import "errors"

var (
	// ErrNotFound is returned when a journal entry is not found.
	ErrNotFound = errors.New("journal entry not found")

	// ErrUnbalanced is returned when journal entry debits don't equal credits.
	ErrUnbalanced = errors.New("journal entry not balanced")

	// ErrPostingFailed is returned when posting a journal entry fails.
	ErrPostingFailed = errors.New("posting failed")

	// ErrWalletNotFound is returned when a wallet required for posting is not found.
	ErrWalletNotFound = errors.New("wallet not found for posting")

	// ErrPocketNotFound is returned when a pocket required for posting is not found.
	ErrPocketNotFound = errors.New("pocket not found for posting")

	// ErrDuplicateReference is returned when a duplicate reference is used.
	ErrDuplicateReference = errors.New("duplicate reference")

	// ErrInvalidLines is returned when journal entry lines are invalid.
	ErrInvalidLines = errors.New("invalid journal entry lines")

	// ErrAlreadyReversed is returned when attempting to reverse an already reversed entry.
	ErrAlreadyReversed = errors.New("journal entry already reversed")

	// ErrNotPosted is returned when a non-posted entry cannot be reversed.
	ErrNotPosted = errors.New("only posted journal entries can be reversed")

	// ErrCannotReverseReversal is returned when attempting to reverse an entry
	// that is itself a reversal (use the original entry instead).
	ErrCannotReverseReversal = errors.New("cannot reverse a reversal entry")
)
