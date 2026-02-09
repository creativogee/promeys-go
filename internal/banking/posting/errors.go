package posting

import "errors"

var (
	// ErrRuleNotFound is returned when a posting rule is not found.
	ErrRuleNotFound = errors.New("posting rule not found")

	// ErrInvalidConfig is returned when posting rule configuration is invalid.
	ErrInvalidConfig = errors.New("invalid posting rule configuration")

	// ErrDuplicateTransactionType is returned when a rule with the same transaction type already exists.
	ErrDuplicateTransactionType = errors.New("posting rule for transaction type already exists")

	// ErrTemplateEvaluation is returned when template evaluation fails.
	ErrTemplateEvaluation = errors.New("template evaluation failed")

	// ErrMissingAccountCode is returned when a line is missing an account code.
	ErrMissingAccountCode = errors.New("missing account code")

	// ErrNoActiveRule is returned when no active rule is found for a transaction type.
	ErrNoActiveRule = errors.New("no active posting rule found")
)
