package auth

import (
	"encoding/json"
	"time"
)

// UserType represents the type of user.
type UserType string

const (
	UserTypeCustomer UserType = "customer"
	UserTypeBusiness UserType = "business"
	UserTypeAdmin    UserType = "admin"
)

// ClientType represents the type of client.
type ClientType string

const (
	ClientTypeWeb    ClientType = "web"
	ClientTypeMobile ClientType = "mobile"
)

// Session represents an authentication session.
type Session struct {
	ID              string          `json:"id"`
	UserID          string          `json:"user_id"`
	UserType        UserType        `json:"user_type"`
	DeviceID        string          `json:"device_id"`
	ClientType      ClientType      `json:"client_type"`
	AccessTokenJTI  *string         `json:"-"` // Never expose JTI
	RefreshTokenJTI *string         `json:"-"` // Never expose JTI
	IPAddress       *string         `json:"ip_address,omitempty"`
	UserAgent       *string         `json:"user_agent,omitempty"`
	DeviceInfo      json.RawMessage `json:"device_info,omitempty"`
	IsActive        bool            `json:"is_active"`
	LastUsedAt      time.Time       `json:"last_used_at"`
	ExpiresAt       time.Time       `json:"expires_at"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// TokenPair represents access and refresh tokens.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"` // Seconds until access token expires
	TokenType    string `json:"token_type"` // Always "Bearer"
}

// SessionInfo represents information about a validated session.
type SessionInfo struct {
	SessionID string   `json:"session_id"`
	UserID    string   `json:"user_id"`
	UserType  UserType `json:"user_type"`
	DeviceID  string   `json:"device_id"`
}

// LoginParams contains parameters for login.
// Identity is email or phone number for customer/business; email only for admin.
type LoginParams struct {
	Identity   string          `json:"identity" validate:"required"`
	Password   string          `json:"password" validate:"required,min=8"`
	DeviceID   string          `json:"device_id" validate:"required"`
	ClientType ClientType      `json:"client_type" validate:"required,oneof=web mobile"`
	IPAddress  *string         `json:"ip_address,omitempty"`
	UserAgent  *string         `json:"user_agent,omitempty"`
	DeviceInfo json.RawMessage `json:"device_info,omitempty"`
}

// RefreshParams contains parameters for token refresh.
type RefreshParams struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// Claims represents JWT token claims.
type Claims struct {
	UserID    string   `json:"sub"`
	UserType  UserType `json:"user_type"`
	SessionID string   `json:"session_id"`
	DeviceID  string   `json:"device_id"`
	IssuedAt  int64    `json:"iat"`
	ExpiresAt int64    `json:"exp"`
	TokenID   string   `json:"jti"` // Unique token ID for revocation
}

// AccessTokenClaims represents claims specific to access tokens.
type AccessTokenClaims struct {
	Claims
	Type string `json:"type"` // "access"
}

// RefreshTokenClaims represents claims specific to refresh tokens.
type RefreshTokenClaims struct {
	Claims
	Type string `json:"type"` // "refresh"
}

// CreateSessionParams contains parameters for creating a session.
type CreateSessionParams struct {
	UserID          string
	UserType        UserType
	DeviceID        string
	ClientType      ClientType
	AccessTokenJTI  string
	RefreshTokenJTI string
	IPAddress       *string
	UserAgent       *string
	DeviceInfo      json.RawMessage
	ExpiresAt       time.Time
}

// SessionFilter contains filters for listing sessions.
type SessionFilter struct {
	UserID     string
	UserType   UserType
	IsActive   *bool
	ClientType *ClientType
	Page       int
	PerPage    int
}

// DefaultSessionFilter returns a filter with default values.
func DefaultSessionFilter() SessionFilter {
	return SessionFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f SessionFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f SessionFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 50 {
		return 50
	}
	return f.PerPage
}

// TokenPurpose represents the purpose of a verification token.
type TokenPurpose string

const (
	TokenPurposeEmailVerification TokenPurpose = "email_verification"
	TokenPurposePasswordReset     TokenPurpose = "password_reset"
)

// VerificationToken represents an email verification or password reset token.
type VerificationToken struct {
	ID          string     `json:"id"`
	TokenHash   string     `json:"-"` // Never expose
	Purpose     TokenPurpose `json:"purpose"`
	UserID      string     `json:"user_id"`
	UserType    UserType   `json:"user_type"`
	Email       string     `json:"email"`
	ExpiresAt   time.Time  `json:"expires_at"`
	ConsumedAt  *time.Time `json:"consumed_at,omitempty"`
	ConsumedByIP *string   `json:"consumed_by_ip,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// IsConsumed returns true if the token has been used.
func (t *VerificationToken) IsConsumed() bool {
	return t.ConsumedAt != nil
}

// IsExpired returns true if the token has expired.
func (t *VerificationToken) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}

// OTPPurpose represents the purpose of an OTP challenge.
type OTPPurpose string

const (
	OTPPurposeEmailVerification OTPPurpose = "email_verification"
	OTPPurposePasswordReset     OTPPurpose = "password_reset"
	OTPPurposeLoginMFA          OTPPurpose = "login_mfa"
)

// OTPChannel represents the delivery channel for OTP.
type OTPChannel string

const (
	OTPChannelEmail OTPChannel = "email"
	OTPChannelSMS   OTPChannel = "sms"
)

// OTPChallenge represents an OTP challenge for verification.
type OTPChallenge struct {
	ID           string     `json:"id"`
	OTPHash      string     `json:"-"` // Never expose
	Purpose      OTPPurpose `json:"purpose"`
	Channel      OTPChannel `json:"channel"`
	UserID       string     `json:"user_id"`
	UserType     UserType   `json:"user_type"`
	Recipient    string     `json:"recipient"` // Email or phone number
	Attempts     int        `json:"attempts"`
	MaxAttempts  int        `json:"max_attempts"`
	ExpiresAt    time.Time  `json:"expires_at"`
	VerifiedAt   *time.Time `json:"verified_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// IsVerified returns true if the OTP has been successfully verified.
func (o *OTPChallenge) IsVerified() bool {
	return o.VerifiedAt != nil
}

// IsExpired returns true if the OTP has expired.
func (o *OTPChallenge) IsExpired() bool {
	return time.Now().After(o.ExpiresAt)
}

// HasAttemptsRemaining returns true if more verification attempts are allowed.
func (o *OTPChallenge) HasAttemptsRemaining() bool {
	return o.Attempts < o.MaxAttempts
}

// CanVerify returns true if the OTP can still be verified (not expired, not verified, attempts remain).
func (o *OTPChallenge) CanVerify() bool {
	return !o.IsExpired() && !o.IsVerified() && o.HasAttemptsRemaining()
}

// RequestVerificationParams contains parameters for requesting email verification.
type RequestVerificationParams struct {
	UserID   string   `json:"user_id" validate:"required"`
	UserType UserType `json:"user_type" validate:"required,oneof=customer business admin"`
	Email    string   `json:"email" validate:"required,email"`
}

// VerifyEmailParams contains parameters for verifying email with token.
type VerifyEmailParams struct {
	Token  string `json:"token" validate:"required"`
	UserID string `json:"user_id" validate:"required"`
	UserType UserType `json:"user_type" validate:"required,oneof=customer business admin"`
}

// RequestPasswordResetParams contains parameters for requesting password reset.
type RequestPasswordResetParams struct {
	Email    string   `json:"email" validate:"required,email"`
	UserType UserType `json:"user_type" validate:"required,oneof=customer business admin"`
}

// ResetPasswordParams contains parameters for resetting password with token.
type ResetPasswordParams struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
	UserID      string `json:"user_id" validate:"required"`
	UserType    UserType `json:"user_type" validate:"required,oneof=customer business admin"`
}

// RequestOTPParams contains parameters for requesting an OTP.
type RequestOTPParams struct {
	UserID    string     `json:"user_id" validate:"required"`
	UserType  UserType   `json:"user_type" validate:"required,oneof=customer business admin"`
	Purpose   OTPPurpose `json:"purpose" validate:"required,oneof=email_verification password_reset login_mfa"`
	Channel   OTPChannel `json:"channel" validate:"required,oneof=email sms"`
	Recipient string     `json:"recipient" validate:"required"` // Email or phone number
}

// VerifyOTPParams contains parameters for verifying an OTP.
type VerifyOTPParams struct {
	ChallengeID string `json:"challenge_id" validate:"required"`
	OTP         string `json:"otp" validate:"required"`
	UserID      string `json:"user_id" validate:"required"`
	UserType    UserType `json:"user_type" validate:"required,oneof=customer business admin"`
}

// CreateTokenParams contains parameters for creating a verification token.
type CreateTokenParams struct {
	ID         string
	TokenHash  string
	Purpose    TokenPurpose
	UserID     string
	UserType   UserType
	Email      string
	ExpiresAt  time.Time
}

// CreateOTPParams contains parameters for creating an OTP challenge.
type CreateOTPParams struct {
	ID          string
	OTPHash     string
	Purpose     OTPPurpose
	Channel     OTPChannel
	UserID      string
	UserType    UserType
	Recipient   string
	MaxAttempts int
	ExpiresAt   time.Time
}
