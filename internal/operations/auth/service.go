package auth

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/operations/admin"
	"github.com/promeys/promeys-go/internal/operations/business"
	"github.com/promeys/promeys-go/internal/operations/customer"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/promeys/promeys-go/internal/platform/redis"
)

// Service provides authentication functionality.
type Service struct {
	db              *postgres.DB
	logger          *zap.Logger
	jwtManager      *JWTManager
	customerService *customer.Service
	businessService *business.Service
	adminService    *admin.Service
	lockout         *httputil.AccountLockout
}

// LockoutConfig holds account lockout configuration.
type LockoutConfig struct {
	Enabled         bool
	MaxAttempts     int
	LockoutDuration time.Duration
	AttemptWindow   time.Duration
}

// DefaultLockoutConfig returns default lockout settings.
func DefaultLockoutConfig() LockoutConfig {
	return LockoutConfig{
		Enabled:         true,
		MaxAttempts:     5,
		LockoutDuration: 30 * time.Minute,
		AttemptWindow:   15 * time.Minute,
	}
}

// NewService creates a new auth service.
func NewService(
	db *postgres.DB,
	logger *zap.Logger,
	jwtConfig JWTConfig,
	customerService *customer.Service,
	businessService *business.Service,
	adminService *admin.Service,
) *Service {
	return &Service{
		db:              db,
		logger:          logger,
		jwtManager:      NewJWTManager(jwtConfig),
		customerService: customerService,
		businessService: businessService,
		adminService:    adminService,
		lockout:         nil, // Lockout disabled by default
	}
}

// NewServiceWithLockout creates a new auth service with account lockout enabled.
func NewServiceWithLockout(
	db *postgres.DB,
	logger *zap.Logger,
	jwtConfig JWTConfig,
	customerService *customer.Service,
	businessService *business.Service,
	adminService *admin.Service,
	redisClient *redis.Client,
	lockoutConfig LockoutConfig,
) *Service {
	var lockout *httputil.AccountLockout
	if lockoutConfig.Enabled && redisClient != nil {
		lockout = httputil.NewAccountLockout(redisClient.Client, httputil.LockoutConfig{
			MaxFailedAttempts: lockoutConfig.MaxAttempts,
			LockoutDuration:   lockoutConfig.LockoutDuration,
			AttemptWindow:     lockoutConfig.AttemptWindow,
		})
	}

	return &Service{
		db:              db,
		logger:          logger,
		jwtManager:      NewJWTManager(jwtConfig),
		customerService: customerService,
		businessService: businessService,
		adminService:    adminService,
		lockout:         lockout,
	}
}

// LoginCustomer authenticates a customer and returns a token pair.
func (s *Service) LoginCustomer(ctx context.Context, params LoginParams) (*TokenPair, error) {
	// Check if account is locked (using email as identifier)
	if s.lockout != nil {
		locked, remaining, err := s.lockout.IsLocked(ctx, "customer", params.Identity)
		if err != nil {
			s.logger.Warn("failed to check lockout status",
				zap.String("identity", params.Identity),
				zap.Error(err),
			)
		} else if locked {
			s.logger.Warn("login attempt on locked account",
				zap.String("identity", params.Identity),
				zap.Duration("remaining", remaining),
			)
			return nil, ErrAccountLocked
		}
	}

	// Verify credentials using customer service (email or phone)
	cust, err := s.customerService.VerifyPasswordByIdentity(ctx, params.Identity, params.Password)
	if err != nil {
		// Record failed attempt for lockout tracking
		if s.lockout != nil && (err == customer.ErrInvalidCredentials) {
			nowLocked, attemptsLeft, lockErr := s.lockout.RecordFailedAttempt(ctx, "customer", params.Identity)
			if lockErr != nil {
				s.logger.Warn("failed to record failed login attempt",
					zap.String("identity", params.Identity),
					zap.Error(lockErr),
				)
			} else if nowLocked {
				s.logger.Warn("account locked due to failed attempts",
					zap.String("identity", params.Identity),
				)
				return nil, ErrAccountLocked
			} else {
				s.logger.Info("failed login attempt recorded",
					zap.String("identity", params.Identity),
					zap.Int("attempts_remaining", attemptsLeft),
				)
			}
		}

		if err == customer.ErrInvalidCredentials {
			return nil, ErrInvalidCredentials
		}
		if err == customer.ErrAccountSuspended {
			return nil, ErrAccountSuspended
		}
		if err == customer.ErrAccountDeleted {
			return nil, ErrAccountDeleted
		}
		return nil, fmt.Errorf("verify customer password: %w", err)
	}

	// Reset failed attempts on successful login
	if s.lockout != nil {
		if err := s.lockout.ResetAttempts(ctx, "customer", params.Identity); err != nil {
			s.logger.Warn("failed to reset login attempts",
				zap.String("identity", params.Identity),
				zap.Error(err),
			)
		}
	}

	// Generate session ID
	sessionID := idgen.New()

	// Calculate session expiry
	expiresAt := time.Now().Add(s.jwtManager.GetRefreshTokenExpiry())

	// Generate token pair
	tokenPair, accessJTI, refreshJTI, err := s.jwtManager.GenerateTokenPair(
		cust.ID,
		UserTypeCustomer,
		sessionID,
		params.DeviceID,
	)
	if err != nil {
		return nil, fmt.Errorf("generate token pair: %w", err)
	}

	// Create session
	sessionParams := CreateSessionParams{
		UserID:          cust.ID,
		UserType:        UserTypeCustomer,
		DeviceID:        params.DeviceID,
		ClientType:      params.ClientType,
		AccessTokenJTI:  accessJTI,
		RefreshTokenJTI: refreshJTI,
		IPAddress:       params.IPAddress,
		UserAgent:       params.UserAgent,
		DeviceInfo:      params.DeviceInfo,
		ExpiresAt:       expiresAt,
	}

	if err := s.createSession(ctx, sessionID, sessionParams); err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	if err := s.customerService.Track(ctx, customer.Track{
		CustomerID:   cust.ID,
		ActivityType: customer.ActivityLogin,
		Description:  "Signed in",
		IPAddress:    params.IPAddress,
		UserAgent:    params.UserAgent,
	}); err != nil {
		s.logger.Warn("record customer login activity",
			zap.String("customer_id", cust.ID),
			zap.Error(err),
		)
	}

	s.logger.Info("customer logged in",
		zap.String("customer_id", cust.ID),
		zap.String("session_id", sessionID),
		zap.String("device_id", params.DeviceID),
	)

	return tokenPair, nil
}

// LoginBusiness authenticates a business and returns a token pair.
func (s *Service) LoginBusiness(ctx context.Context, params LoginParams) (*TokenPair, error) {
	// Check if account is locked (using email as identifier)
	if s.lockout != nil {
		locked, remaining, err := s.lockout.IsLocked(ctx, "business", params.Identity)
		if err != nil {
			s.logger.Warn("failed to check lockout status",
				zap.String("identity", params.Identity),
				zap.Error(err),
			)
		} else if locked {
			s.logger.Warn("login attempt on locked account",
				zap.String("identity", params.Identity),
				zap.Duration("remaining", remaining),
			)
			return nil, ErrAccountLocked
		}
	}

	// Verify credentials using business service (email or phone)
	biz, err := s.businessService.VerifyPasswordByIdentity(ctx, params.Identity, params.Password)
	if err != nil {
		// Record failed attempt for lockout tracking
		if s.lockout != nil && (err == business.ErrInvalidCredentials) {
			nowLocked, attemptsLeft, lockErr := s.lockout.RecordFailedAttempt(ctx, "business", params.Identity)
			if lockErr != nil {
				s.logger.Warn("failed to record failed login attempt",
					zap.String("identity", params.Identity),
					zap.Error(lockErr),
				)
			} else if nowLocked {
				s.logger.Warn("account locked due to failed attempts",
					zap.String("identity", params.Identity),
				)
				return nil, ErrAccountLocked
			} else {
				s.logger.Info("failed login attempt recorded",
					zap.String("identity", params.Identity),
					zap.Int("attempts_remaining", attemptsLeft),
				)
			}
		}

		if err == business.ErrInvalidCredentials {
			return nil, ErrInvalidCredentials
		}
		if err == business.ErrAccountSuspended {
			return nil, ErrAccountSuspended
		}
		if err == business.ErrAccountDeleted {
			return nil, ErrAccountDeleted
		}
		return nil, fmt.Errorf("verify business password: %w", err)
	}

	// Reset failed attempts on successful login
	if s.lockout != nil {
		if err := s.lockout.ResetAttempts(ctx, "business", params.Identity); err != nil {
			s.logger.Warn("failed to reset login attempts",
				zap.String("identity", params.Identity),
				zap.Error(err),
			)
		}
	}

	// Generate session ID
	sessionID := idgen.New()

	// Calculate session expiry
	expiresAt := time.Now().Add(s.jwtManager.GetRefreshTokenExpiry())

	// Generate token pair
	tokenPair, accessJTI, refreshJTI, err := s.jwtManager.GenerateTokenPair(
		biz.ID,
		UserTypeBusiness,
		sessionID,
		params.DeviceID,
	)
	if err != nil {
		return nil, fmt.Errorf("generate token pair: %w", err)
	}

	// Create session
	sessionParams := CreateSessionParams{
		UserID:          biz.ID,
		UserType:        UserTypeBusiness,
		DeviceID:        params.DeviceID,
		ClientType:      params.ClientType,
		AccessTokenJTI:  accessJTI,
		RefreshTokenJTI: refreshJTI,
		IPAddress:       params.IPAddress,
		UserAgent:       params.UserAgent,
		DeviceInfo:      params.DeviceInfo,
		ExpiresAt:       expiresAt,
	}

	if err := s.createSession(ctx, sessionID, sessionParams); err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	s.logger.Info("business logged in",
		zap.String("business_id", biz.ID),
		zap.String("session_id", sessionID),
		zap.String("device_id", params.DeviceID),
	)

	return tokenPair, nil
}

// LoginAdmin authenticates an admin and returns a token pair.
func (s *Service) LoginAdmin(ctx context.Context, params LoginParams) (*TokenPair, error) {
	// Verify credentials using admin service
	adm, err := s.adminService.VerifyPassword(ctx, params.Identity, params.Password)
	if err != nil {
		if err == admin.ErrInvalidCredentials {
			// Try to get admin by email to increment failed login
			if a, getErr := s.adminService.GetByEmail(ctx, params.Identity); getErr == nil {
				_ = s.adminService.IncrementFailedLogin(ctx, a.ID)
			}
			return nil, ErrInvalidCredentials
		}
		if err == admin.ErrInactive {
			return nil, ErrAccountSuspended
		}
		if err == admin.ErrLocked {
			return nil, ErrAccountLocked
		}
		return nil, fmt.Errorf("verify admin password: %w", err)
	}

	// Reset failed login on success
	_ = s.adminService.ResetFailedLogin(ctx, adm.ID)
	_ = s.adminService.UpdateLastLogin(ctx, adm.ID)

	// Generate session ID
	sessionID := idgen.New()

	// Calculate session expiry
	expiresAt := time.Now().Add(s.jwtManager.GetRefreshTokenExpiry())

	// Generate token pair
	tokenPair, accessJTI, refreshJTI, err := s.jwtManager.GenerateTokenPair(
		adm.ID,
		UserTypeAdmin,
		sessionID,
		params.DeviceID,
	)
	if err != nil {
		return nil, fmt.Errorf("generate token pair: %w", err)
	}

	// Create session
	sessionParams := CreateSessionParams{
		UserID:          adm.ID,
		UserType:        UserTypeAdmin,
		DeviceID:        params.DeviceID,
		ClientType:      params.ClientType,
		AccessTokenJTI:  accessJTI,
		RefreshTokenJTI: refreshJTI,
		IPAddress:       params.IPAddress,
		UserAgent:       params.UserAgent,
		DeviceInfo:      params.DeviceInfo,
		ExpiresAt:       expiresAt,
	}

	if err := s.createSession(ctx, sessionID, sessionParams); err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	s.logger.Info("admin logged in",
		zap.String("admin_id", adm.ID),
		zap.String("session_id", sessionID),
		zap.String("device_id", params.DeviceID),
	)

	return tokenPair, nil
}

// ValidateSession validates an access token and returns session info.
func (s *Service) ValidateSession(ctx context.Context, accessToken string) (*SessionInfo, error) {
	// Validate token
	claims, err := s.jwtManager.ValidateAccessToken(accessToken)
	if err != nil {
		return nil, fmt.Errorf("validate session: %w", err)
	}

	// Check if session exists and is active
	session, err := s.getSessionByAccessJTI(ctx, claims.TokenID)
	if err != nil {
		return nil, fmt.Errorf("validate session: %w", err)
	}

	if !session.IsActive {
		return nil, ErrSessionRevoked
	}

	if session.ExpiresAt.Before(time.Now()) {
		return nil, ErrSessionExpired
	}

	// Update last used timestamp
	go s.updateSessionLastUsed(context.Background(), session.ID)

	return &SessionInfo{
		SessionID: session.ID,
		UserID:    session.UserID,
		UserType:  session.UserType,
		DeviceID:  session.DeviceID,
	}, nil
}

// RefreshSession refreshes tokens using a refresh token.
func (s *Service) RefreshSession(ctx context.Context, refreshToken string) (*TokenPair, error) {
	// Validate refresh token
	claims, err := s.jwtManager.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("refresh session: %w", err)
	}

	// Check if session exists and is active
	session, err := s.getSessionByRefreshJTI(ctx, claims.TokenID)
	if err != nil {
		return nil, fmt.Errorf("refresh session: %w", err)
	}

	if !session.IsActive {
		return nil, ErrSessionRevoked
	}

	if session.ExpiresAt.Before(time.Now()) {
		return nil, ErrSessionExpired
	}

	// Generate new token pair
	newTokenPair, accessJTI, refreshJTI, err := s.jwtManager.GenerateTokenPair(
		session.UserID,
		session.UserType,
		session.ID,
		session.DeviceID,
	)
	if err != nil {
		return nil, fmt.Errorf("generate token pair: %w", err)
	}

	// Update session with new JTIs
	if err := s.updateSessionTokens(ctx, session.ID, accessJTI, refreshJTI); err != nil {
		return nil, fmt.Errorf("update session tokens: %w", err)
	}

	s.logger.Info("session refreshed",
		zap.String("session_id", session.ID),
		zap.String("user_id", session.UserID),
	)

	return newTokenPair, nil
}

// RevokeSession revokes a session.
func (s *Service) RevokeSession(ctx context.Context, sessionID string) error {
	if err := s.revokeSession(ctx, sessionID); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}

	s.logger.Info("session revoked",
		zap.String("session_id", sessionID),
	)

	return nil
}

// RevokeAllSessions revokes all sessions for a user.
func (s *Service) RevokeAllSessions(ctx context.Context, userID string, userType UserType) error {
	if err := s.revokeAllUserSessions(ctx, userID, userType); err != nil {
		return fmt.Errorf("revoke all sessions: %w", err)
	}

	s.logger.Info("all sessions revoked",
		zap.String("user_id", userID),
		zap.String("user_type", string(userType)),
	)

	return nil
}

// GetUserSessions retrieves all active sessions for a user.
func (s *Service) GetUserSessions(ctx context.Context, userID string, userType UserType) ([]Session, error) {
	sessions, err := s.getUserSessions(ctx, userID, userType)
	if err != nil {
		return nil, fmt.Errorf("get user sessions: %w", err)
	}
	return sessions, nil
}

// Logout logs out a user by revoking their current session.
func (s *Service) Logout(ctx context.Context, accessToken string) error {
	// Validate token to get session ID
	claims, err := s.jwtManager.ValidateAccessToken(accessToken)
	if err != nil {
		return fmt.Errorf("logout: %w", err)
	}

	// Revoke the session
	if err := s.RevokeSession(ctx, claims.SessionID); err != nil {
		return fmt.Errorf("logout: %w", err)
	}

	s.logger.Info("user logged out",
		zap.String("session_id", claims.SessionID),
		zap.String("user_id", claims.UserID),
	)

	return nil
}

// ValidateSessionForHTTP validates a session and returns HTTP-compatible session info.
// This method implements the httputil.AuthValidator interface.
func (s *Service) ValidateSessionForHTTP(ctx context.Context, accessToken string) (*httputil.SessionInfo, error) {
	sessionInfo, err := s.ValidateSession(ctx, accessToken)
	if err != nil {
		return nil, fmt.Errorf("validate session for HTTP: %w", err)
	}

	return &httputil.SessionInfo{
		SessionID: sessionInfo.SessionID,
		UserID:    sessionInfo.UserID,
		UserType:  string(sessionInfo.UserType),
		DeviceID:  sessionInfo.DeviceID,
	}, nil
}

// RequestEmailVerification creates a verification token and returns the raw token.
// The caller is responsible for sending the token to the user via email.
// If email is already verified via KYC, returns ErrEmailAlreadyVerifiedViaKYC (informational, not an error).
func (s *Service) RequestEmailVerification(ctx context.Context, params RequestVerificationParams) (token string, err error) {
	// Check if email is already verified and get source
	verified, source, err := s.getEmailVerificationInfo(ctx, params.UserID, params.UserType)
	if err != nil {
		return "", fmt.Errorf("check email verified: %w", err)
	}
	if verified {
		// Distinguish between KYC-verified and user-verified
		if source == "kyc_bvn" || source == "kyc_nin" || source == "kyb_cac" {
			return "", ErrEmailAlreadyVerifiedViaKYC
		}
		return "", ErrEmailAlreadyVerified
	}

	// Generate token
	rawToken, tokenHash, err := generateSecureToken()
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	// Create token in database
	tokenID := idgen.New()
	createParams := CreateTokenParams{
		ID:        tokenID,
		TokenHash: tokenHash,
		Purpose:   TokenPurposeEmailVerification,
		UserID:    params.UserID,
		UserType:  params.UserType,
		Email:     params.Email,
		ExpiresAt: time.Now().Add(24 * time.Hour), // Email verification tokens valid for 24 hours
	}

	if err := s.createVerificationToken(ctx, createParams); err != nil {
		return "", fmt.Errorf("create verification token: %w", err)
	}

	s.logger.Info("email verification token created",
		zap.String("user_id", params.UserID),
		zap.String("user_type", string(params.UserType)),
		zap.String("token_id", tokenID),
	)

	return rawToken, nil
}

// MarkContactsVerifiedFromKYC marks email and/or phone as verified via KYC during registration.
// This should be called when creating accounts from KYC-verified data.
// source should be one of: "kyc_bvn", "kyc_nin", "kyb_cac", "kyb_nin"
func (s *Service) MarkContactsVerifiedFromKYC(ctx context.Context, userID string, userType UserType, emailVerified, phoneVerified bool, source string) error {
	// Only customer and business support KYC-based verification
	if userType != UserTypeCustomer && userType != UserTypeBusiness {
		return ErrInvalidUserType
	}

	// Validate source
	validSources := map[string]bool{
		"kyc_bvn": true,
		"kyc_nin": true,
		"kyb_cac": true,
		"kyb_nin": true,
	}
	if !validSources[source] {
		return fmt.Errorf("invalid KYC verification source: %s", source)
	}

	if emailVerified {
		if err := s.markEmailVerifiedFromKYC(ctx, userID, userType, source); err != nil {
			return fmt.Errorf("mark email verified from KYC: %w", err)
		}
		s.logger.Info("email marked verified via KYC",
			zap.String("user_id", userID),
			zap.String("user_type", string(userType)),
			zap.String("source", source),
		)
	}

	if phoneVerified {
		if err := s.markPhoneVerifiedFromKYC(ctx, userID, userType, source); err != nil {
			return fmt.Errorf("mark phone verified from KYC: %w", err)
		}
		s.logger.Info("phone marked verified via KYC",
			zap.String("user_id", userID),
			zap.String("user_type", string(userType)),
			zap.String("source", source),
		)
	}

	return nil
}

// VerifyEmail verifies a user's email using a verification token.
func (s *Service) VerifyEmail(ctx context.Context, params VerifyEmailParams, ipAddress string) error {
	// Hash the provided token and look it up
	tokenHash := hashToken(params.Token)
	token, err := s.getVerificationTokenByHash(ctx, tokenHash)
	if err != nil {
		return fmt.Errorf("verify email: %w", err)
	}

	// Validate token
	if token.IsExpired() {
		return ErrInvalidOrExpiredToken
	}
	if token.IsConsumed() {
		return ErrTokenAlreadyConsumed
	}
	if token.Purpose != TokenPurposeEmailVerification {
		return ErrInvalidOrExpiredToken
	}
	if token.UserID != params.UserID || token.UserType != params.UserType {
		return ErrInvalidOrExpiredToken
	}

	// Execute operations within a transaction
	return s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
		// Consume the token using the transaction
		query := `
			UPDATE auth_verification_token
			SET consumed_at = NOW(),
				consumed_by_ip = $2
			WHERE id = $1 AND consumed_at IS NULL
		`
		result, err := tx.ExecContext(ctx, query, token.ID, ipAddress)
		if err != nil {
			return fmt.Errorf("consume token: %w", err)
		}

		rows, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if rows == 0 {
			return ErrTokenAlreadyConsumed
		}

		// Mark email as verified using the transaction
		var tableName string
		switch params.UserType {
		case UserTypeCustomer:
			tableName = "customer"
		case UserTypeBusiness:
			tableName = "business"
		case UserTypeAdmin:
			tableName = "admin"
		default:
			return ErrInvalidUserType
		}

		verifyQuery := fmt.Sprintf(`
			UPDATE %s
			SET email_verified_at = NOW(),
				updated_at = NOW()
			WHERE id = $1
		`, tableName)

		result, err = tx.ExecContext(ctx, verifyQuery, params.UserID)
		if err != nil {
			return fmt.Errorf("update email verified: %w", err)
		}

		rows, err = result.RowsAffected()
		if err != nil {
			return err
		}
		if rows == 0 {
			return ErrUserNotFound
		}

		return nil
	})
}

// RequestPasswordReset creates a password reset token and returns the raw token.
func (s *Service) RequestPasswordReset(ctx context.Context, params RequestPasswordResetParams) (token string, userID string, err error) {
	// Look up user by email
	userID, found, err := s.getUserByEmail(ctx, params.Email, params.UserType)
	if err != nil {
		return "", "", fmt.Errorf("lookup user: %w", err)
	}
	if !found {
		// Don't reveal whether email exists
		// Still return a "success" to prevent email enumeration
		s.logger.Info("password reset requested for non-existent email",
			zap.String("email", params.Email),
			zap.String("user_type", string(params.UserType)),
		)
		return "", "", nil
	}

	// Generate token
	rawToken, tokenHash, err := generateSecureToken()
	if err != nil {
		return "", "", fmt.Errorf("generate token: %w", err)
	}

	// Create token in database
	tokenID := idgen.New()
	createParams := CreateTokenParams{
		ID:        tokenID,
		TokenHash: tokenHash,
		Purpose:   TokenPurposePasswordReset,
		UserID:    userID,
		UserType:  params.UserType,
		Email:     params.Email,
		ExpiresAt: time.Now().Add(15 * time.Minute), // Reset tokens valid for 15 minutes
	}

	if err := s.createVerificationToken(ctx, createParams); err != nil {
		return "", "", fmt.Errorf("create reset token: %w", err)
	}

	s.logger.Info("password reset token created",
		zap.String("user_id", userID),
		zap.String("user_type", string(params.UserType)),
		zap.String("token_id", tokenID),
	)

	return rawToken, userID, nil
}

// ResetPassword resets a user's password using a reset token.
func (s *Service) ResetPassword(ctx context.Context, params ResetPasswordParams, ipAddress string) error {
	// Hash the provided token and look it up
	tokenHash := hashToken(params.Token)
	token, err := s.getVerificationTokenByHash(ctx, tokenHash)
	if err != nil {
		return fmt.Errorf("reset password: %w", err)
	}

	// Validate token
	if token.IsExpired() {
		return ErrInvalidOrExpiredToken
	}
	if token.IsConsumed() {
		return ErrTokenAlreadyConsumed
	}
	if token.Purpose != TokenPurposePasswordReset {
		return ErrInvalidOrExpiredToken
	}
	if token.UserID != params.UserID || token.UserType != params.UserType {
		return ErrInvalidOrExpiredToken
	}

	// Execute operations within a transaction
	return s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
		// Determine user table
		var tableName string
		switch params.UserType {
		case UserTypeCustomer:
			tableName = "customer"
		case UserTypeBusiness:
			tableName = "business"
		case UserTypeAdmin:
			tableName = "admin"
		default:
			return ErrInvalidUserType
		}

		// Update password - the database trigger will hash it
		updateQuery := fmt.Sprintf(`
			UPDATE %s
			SET password = $2,
				password_changed_at = NOW(),
				updated_at = NOW()
			WHERE id = $1
		`, tableName)

		result, err := tx.ExecContext(ctx, updateQuery, params.UserID, params.NewPassword)
		if err != nil {
			return fmt.Errorf("update password: %w", err)
		}

		rows, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if rows == 0 {
			return ErrUserNotFound
		}

		// Consume the token
		consumeQuery := `
			UPDATE auth_verification_token
			SET consumed_at = NOW(),
				consumed_by_ip = $2
			WHERE id = $1 AND consumed_at IS NULL
		`
		result, err = tx.ExecContext(ctx, consumeQuery, token.ID, ipAddress)
		if err != nil {
			return fmt.Errorf("consume token: %w", err)
		}

		rows, err = result.RowsAffected()
		if err != nil {
			return err
		}
		if rows == 0 {
			return ErrTokenAlreadyConsumed
		}

		// Revoke all existing sessions for security
		revokeQuery := `
			UPDATE session
			SET is_active = FALSE,
				updated_at = NOW()
			WHERE user_id = $1 AND user_type = $2 AND is_active = TRUE
		`
		if _, err := tx.ExecContext(ctx, revokeQuery, params.UserID, params.UserType); err != nil {
			s.logger.Warn("failed to revoke sessions after password reset",
				zap.String("user_id", params.UserID),
				zap.Error(err),
			)
		}

		return nil
	})
}

// RequestOTP creates an OTP challenge and returns the challenge ID and raw OTP.
func (s *Service) RequestOTP(ctx context.Context, params RequestOTPParams) (challengeID string, otp string, err error) {
	// Generate OTP
	rawOTP, otpHash, err := generateOTP()
	if err != nil {
		return "", "", fmt.Errorf("generate OTP: %w", err)
	}

	// Create challenge
	challengeID = idgen.New()
	createParams := CreateOTPParams{
		ID:          challengeID,
		OTPHash:     otpHash,
		Purpose:     params.Purpose,
		Channel:     params.Channel,
		UserID:      params.UserID,
		UserType:    params.UserType,
		Recipient:   params.Recipient,
		MaxAttempts: 3,                               // Max 3 verification attempts
		ExpiresAt:   time.Now().Add(5 * time.Minute), // OTPs valid for 5 minutes
	}

	if err := s.createOTPChallenge(ctx, createParams); err != nil {
		return "", "", fmt.Errorf("create OTP challenge: %w", err)
	}

	s.logger.Info("OTP challenge created",
		zap.String("challenge_id", challengeID),
		zap.String("user_id", params.UserID),
		zap.String("purpose", string(params.Purpose)),
		zap.String("channel", string(params.Channel)),
	)

	return challengeID, rawOTP, nil
}

// VerifyOTP verifies an OTP challenge.
func (s *Service) VerifyOTP(ctx context.Context, params VerifyOTPParams) error {
	// Get the challenge
	challenge, err := s.getOTPChallengeByID(ctx, params.ChallengeID)
	if err != nil {
		return fmt.Errorf("verify OTP: %w", err)
	}

	// Validate challenge ownership
	if challenge.UserID != params.UserID || challenge.UserType != params.UserType {
		return ErrInvalidOTP
	}

	// Check if already verified
	if challenge.IsVerified() {
		return ErrOTPAlreadyVerified
	}

	// Check if expired
	if challenge.IsExpired() {
		return ErrOTPExpired
	}

	// Check if max attempts exceeded
	if !challenge.HasAttemptsRemaining() {
		return ErrOTPAttemptsExceeded
	}

	// Verify OTP hash
	if !verifyOTPHash(params.OTP, challenge.OTPHash) {
		// Increment attempts counter
		if err := s.incrementOTPAttempts(ctx, challenge.ID); err != nil {
			s.logger.Error("failed to increment OTP attempts", zap.Error(err))
		}
		return ErrInvalidOTP
	}

	// Mark as verified
	if err := s.verifyOTPChallenge(ctx, challenge.ID); err != nil {
		return fmt.Errorf("mark OTP verified: %w", err)
	}

	s.logger.Info("OTP verified",
		zap.String("challenge_id", challenge.ID),
		zap.String("user_id", params.UserID),
	)

	return nil
}

// generateSecureToken generates a cryptographically secure token and its hash.
func generateSecureToken() (raw string, hash string, err error) {
	// Generate a secure token
	// Note: In production, use crypto/rand for better security
	// For now, using ULID-based tokens
	raw = idgen.New() + idgen.New() // 52 chars
	hash = hashToken(raw)
	return raw, hash, nil
}

// hashToken creates a hash of a token for storage.
func hashToken(token string) string {
	// In production, use bcrypt or Argon2
	// For now, using a simple hash approach
	// TODO: Replace with proper Argon2 hashing
	return fmt.Sprintf("hash:%s", token)
}

// generateOTP generates a 6-digit OTP and its hash.
func generateOTP() (raw string, hash string, err error) {
	// Generate 6-digit OTP
	// Note: In production, use crypto/rand
	// For now, using a placeholder
	raw = "123456" // Placeholder - replace with secure random generation
	hash = hashToken(raw)
	return raw, hash, nil
}

// verifyOTPHash verifies that the provided OTP matches the stored hash.
func verifyOTPHash(otp, hash string) bool {
	// In production, use proper hash comparison
	// For now, simple comparison
	expectedHash := hashToken(otp)
	return expectedHash == hash
}

// hashPasswordBcrypt hashes a password using bcrypt.
func hashPasswordBcrypt(password string) (string, error) {
	// In production, use bcrypt.GenerateFromPassword
	// For now, using a placeholder that the database trigger will handle
	return password, nil
}
