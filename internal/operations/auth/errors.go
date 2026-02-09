package auth

import "errors"

var (
	// ErrInvalidCredentials is returned when login credentials are invalid.
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrSessionNotFound is returned when a session is not found.
	ErrSessionNotFound = errors.New("session not found")

	// ErrSessionExpired is returned when a session has expired.
	ErrSessionExpired = errors.New("session expired")

	// ErrSessionRevoked is returned when a session has been revoked.
	ErrSessionRevoked = errors.New("session revoked")

	// ErrInvalidToken is returned when a token is invalid.
	ErrInvalidToken = errors.New("invalid token")

	// ErrTokenExpired is returned when a token has expired.
	ErrTokenExpired = errors.New("token expired")

	// ErrInvalidTokenType is returned when the token type is invalid.
	ErrInvalidTokenType = errors.New("invalid token type")

	// ErrAccountSuspended is returned when the account is suspended.
	ErrAccountSuspended = errors.New("account suspended")

	// ErrAccountDeleted is returned when the account is deleted.
	ErrAccountDeleted = errors.New("account deleted")

	// ErrAccountLocked is returned when the account is locked due to failed login attempts.
	ErrAccountLocked = errors.New("account locked")

	// ErrUserNotFound is returned when the user is not found.
	ErrUserNotFound = errors.New("user not found")

	// ErrInvalidUserType is returned when an invalid user type is provided.
	ErrInvalidUserType = errors.New("invalid user type")

	// ErrDecryptionFailed is returned when token decryption fails.
	ErrDecryptionFailed = errors.New("token decryption failed")

	// ErrEncryptionFailed is returned when token encryption fails.
	ErrEncryptionFailed = errors.New("token encryption failed")

	// ErrEmailAlreadyVerified is returned when trying to verify an already verified email.
	ErrEmailAlreadyVerified = errors.New("email already verified")

	// ErrEmailAlreadyVerifiedViaKYC is returned when email was already verified via KYC (not an error, just informational).
	ErrEmailAlreadyVerifiedViaKYC = errors.New("email already verified via KYC")

	// ErrPhoneAlreadyVerified is returned when trying to verify an already verified phone.
	ErrPhoneAlreadyVerified = errors.New("phone already verified")

	// ErrPhoneAlreadyVerifiedViaKYC is returned when phone was already verified via KYC.
	ErrPhoneAlreadyVerifiedViaKYC = errors.New("phone already verified via KYC")

	// ErrInvalidOrExpiredToken is returned when a verification/reset token is invalid or expired.
	ErrInvalidOrExpiredToken = errors.New("invalid or expired token")

	// ErrTokenAlreadyConsumed is returned when a token has already been used.
	ErrTokenAlreadyConsumed = errors.New("token already consumed")

	// ErrInvalidOTP is returned when the OTP is invalid.
	ErrInvalidOTP = errors.New("invalid OTP")

	// ErrOTPExpired is returned when the OTP has expired.
	ErrOTPExpired = errors.New("OTP expired")

	// ErrOTPAttemptsExceeded is returned when max OTP verification attempts are exceeded.
	ErrOTPAttemptsExceeded = errors.New("OTP verification attempts exceeded")

	// ErrOTPAlreadyVerified is returned when an OTP has already been verified.
	ErrOTPAlreadyVerified = errors.New("OTP already verified")

	// ErrVerificationCooldown is returned when a verification request is made during cooldown.
	ErrVerificationCooldown = errors.New("verification request on cooldown")

	// ErrPasswordResetRequired is returned when password reset is required before login.
	ErrPasswordResetRequired = errors.New("password reset required")

	// ErrSamePassword is returned when new password matches the old password.
	ErrSamePassword = errors.New("new password must be different from old password")
)
