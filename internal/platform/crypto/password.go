package crypto

import (
	"errors"
	"strings"
	"unicode"
)

// PasswordRequirements defines the password complexity requirements.
type PasswordRequirements struct {
	MinLength        int  // Minimum password length
	RequireUppercase bool // Require at least one uppercase letter
	RequireLowercase bool // Require at least one lowercase letter
	RequireDigit     bool // Require at least one digit
	RequireSpecial   bool // Require at least one special character
}

// DefaultPasswordRequirements returns the recommended password requirements.
func DefaultPasswordRequirements() PasswordRequirements {
	return PasswordRequirements{
		MinLength:        8,
		RequireUppercase: true,
		RequireLowercase: true,
		RequireDigit:     true,
		RequireSpecial:   true,
	}
}

// Password validation errors.
var (
	ErrPasswordTooShort    = errors.New("password must be at least 8 characters")
	ErrPasswordNoUppercase = errors.New("password must contain at least one uppercase letter")
	ErrPasswordNoLowercase = errors.New("password must contain at least one lowercase letter")
	ErrPasswordNoDigit     = errors.New("password must contain at least one digit")
	ErrPasswordNoSpecial   = errors.New("password must contain at least one special character")
)

// ValidatePassword validates a password against the given requirements.
// Returns nil if the password meets all requirements, or an error describing the first violation.
func ValidatePassword(password string, req PasswordRequirements) error {
	if len(password) < req.MinLength {
		return ErrPasswordTooShort
	}

	var hasUppercase, hasLowercase, hasDigit, hasSpecial bool

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUppercase = true
		case unicode.IsLower(char):
			hasLowercase = true
		case unicode.IsDigit(char):
			hasDigit = true
		case isSpecialChar(char):
			hasSpecial = true
		}
	}

	if req.RequireUppercase && !hasUppercase {
		return ErrPasswordNoUppercase
	}
	if req.RequireLowercase && !hasLowercase {
		return ErrPasswordNoLowercase
	}
	if req.RequireDigit && !hasDigit {
		return ErrPasswordNoDigit
	}
	if req.RequireSpecial && !hasSpecial {
		return ErrPasswordNoSpecial
	}

	return nil
}

// ValidatePasswordWithDetails validates a password and returns all violations.
func ValidatePasswordWithDetails(password string, req PasswordRequirements) []error {
	var errs []error

	if len(password) < req.MinLength {
		errs = append(errs, ErrPasswordTooShort)
	}

	var hasUppercase, hasLowercase, hasDigit, hasSpecial bool

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUppercase = true
		case unicode.IsLower(char):
			hasLowercase = true
		case unicode.IsDigit(char):
			hasDigit = true
		case isSpecialChar(char):
			hasSpecial = true
		}
	}

	if req.RequireUppercase && !hasUppercase {
		errs = append(errs, ErrPasswordNoUppercase)
	}
	if req.RequireLowercase && !hasLowercase {
		errs = append(errs, ErrPasswordNoLowercase)
	}
	if req.RequireDigit && !hasDigit {
		errs = append(errs, ErrPasswordNoDigit)
	}
	if req.RequireSpecial && !hasSpecial {
		errs = append(errs, ErrPasswordNoSpecial)
	}

	return errs
}

// isSpecialChar checks if a character is a special character.
func isSpecialChar(char rune) bool {
	specialChars := "!@#$%^&*()_+-=[]{}|;':\",./<>?`~"
	return strings.ContainsRune(specialChars, char)
}

// FormatPasswordRequirements returns a human-readable description of password requirements.
func FormatPasswordRequirements(req PasswordRequirements) string {
	var parts []string
	parts = append(parts, "at least 8 characters")
	if req.RequireUppercase {
		parts = append(parts, "one uppercase letter")
	}
	if req.RequireLowercase {
		parts = append(parts, "one lowercase letter")
	}
	if req.RequireDigit {
		parts = append(parts, "one digit")
	}
	if req.RequireSpecial {
		parts = append(parts, "one special character (!@#$%^&*...)")
	}
	return "Password must contain: " + strings.Join(parts, ", ")
}
