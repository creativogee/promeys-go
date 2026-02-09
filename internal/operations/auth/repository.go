package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// createSession creates a new session.
func (s *Service) createSession(ctx context.Context, id string, params CreateSessionParams) error {
	query := `
		INSERT INTO session (
			id, user_id, user_type, device_id, client_type,
			access_token_jti, refresh_token_jti, ip_address, user_agent,
			device_info, is_active, last_used_at, expires_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			COALESCE($10, '{}'::jsonb), TRUE, NOW(), $11
		)
	`

	_, err := s.db.ExecContext(ctx, query,
		id,
		params.UserID,
		params.UserType,
		params.DeviceID,
		params.ClientType,
		params.AccessTokenJTI,
		params.RefreshTokenJTI,
		params.IPAddress,
		params.UserAgent,
		params.DeviceInfo,
		params.ExpiresAt,
	)

	return err
}

// getSessionByAccessJTI retrieves a session by access token JTI.
func (s *Service) getSessionByAccessJTI(ctx context.Context, jti string) (*Session, error) {
	query := `
		SELECT id, user_id, user_type, device_id, client_type,
			access_token_jti, refresh_token_jti, ip_address, user_agent,
			device_info, is_active, last_used_at, expires_at, created_at, updated_at
		FROM session
		WHERE access_token_jti = $1
	`

	var sess Session
	err := s.db.QueryRowContext(ctx, query, jti).Scan(
		&sess.ID,
		&sess.UserID,
		&sess.UserType,
		&sess.DeviceID,
		&sess.ClientType,
		&sess.AccessTokenJTI,
		&sess.RefreshTokenJTI,
		&sess.IPAddress,
		&sess.UserAgent,
		&sess.DeviceInfo,
		&sess.IsActive,
		&sess.LastUsedAt,
		&sess.ExpiresAt,
		&sess.CreatedAt,
		&sess.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	return &sess, nil
}

// getSessionByRefreshJTI retrieves a session by refresh token JTI.
func (s *Service) getSessionByRefreshJTI(ctx context.Context, jti string) (*Session, error) {
	query := `
		SELECT id, user_id, user_type, device_id, client_type,
			access_token_jti, refresh_token_jti, ip_address, user_agent,
			device_info, is_active, last_used_at, expires_at, created_at, updated_at
		FROM session
		WHERE refresh_token_jti = $1
	`

	var sess Session
	err := s.db.QueryRowContext(ctx, query, jti).Scan(
		&sess.ID,
		&sess.UserID,
		&sess.UserType,
		&sess.DeviceID,
		&sess.ClientType,
		&sess.AccessTokenJTI,
		&sess.RefreshTokenJTI,
		&sess.IPAddress,
		&sess.UserAgent,
		&sess.DeviceInfo,
		&sess.IsActive,
		&sess.LastUsedAt,
		&sess.ExpiresAt,
		&sess.CreatedAt,
		&sess.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	return &sess, nil
}

// getSessionByID retrieves a session by ID.
func (s *Service) getSessionByID(ctx context.Context, id string) (*Session, error) {
	query := `
		SELECT id, user_id, user_type, device_id, client_type,
			access_token_jti, refresh_token_jti, ip_address, user_agent,
			device_info, is_active, last_used_at, expires_at, created_at, updated_at
		FROM session
		WHERE id = $1
	`

	var sess Session
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&sess.ID,
		&sess.UserID,
		&sess.UserType,
		&sess.DeviceID,
		&sess.ClientType,
		&sess.AccessTokenJTI,
		&sess.RefreshTokenJTI,
		&sess.IPAddress,
		&sess.UserAgent,
		&sess.DeviceInfo,
		&sess.IsActive,
		&sess.LastUsedAt,
		&sess.ExpiresAt,
		&sess.CreatedAt,
		&sess.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	return &sess, nil
}

// updateSessionTokens updates the token JTIs for a session.
func (s *Service) updateSessionTokens(ctx context.Context, sessionID, accessJTI, refreshJTI string) error {
	query := `
		UPDATE session
		SET access_token_jti = $2,
			refresh_token_jti = $3,
			last_used_at = NOW(),
			updated_at = NOW()
		WHERE id = $1 AND is_active = TRUE
	`

	result, err := s.db.ExecContext(ctx, query, sessionID, accessJTI, refreshJTI)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrSessionNotFound
	}

	return nil
}

// updateSessionLastUsed updates the last used timestamp for a session.
func (s *Service) updateSessionLastUsed(ctx context.Context, sessionID string) error {
	query := `
		UPDATE session
		SET last_used_at = NOW(),
			updated_at = NOW()
		WHERE id = $1 AND is_active = TRUE
	`

	_, err := s.db.ExecContext(ctx, query, sessionID)
	return err
}

// revokeSession revokes a session by setting is_active to false.
func (s *Service) revokeSession(ctx context.Context, sessionID string) error {
	query := `
		UPDATE session
		SET is_active = FALSE,
			updated_at = NOW()
		WHERE id = $1
	`

	result, err := s.db.ExecContext(ctx, query, sessionID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrSessionNotFound
	}

	return nil
}

// revokeAllUserSessions revokes all sessions for a user.
func (s *Service) revokeAllUserSessions(ctx context.Context, userID string, userType UserType) error {
	query := `
		UPDATE session
		SET is_active = FALSE,
			updated_at = NOW()
		WHERE user_id = $1 AND user_type = $2 AND is_active = TRUE
	`

	_, err := s.db.ExecContext(ctx, query, userID, userType)
	return err
}

// getUserSessions retrieves all active sessions for a user.
func (s *Service) getUserSessions(ctx context.Context, userID string, userType UserType) ([]Session, error) {
	query := `
		SELECT id, user_id, user_type, device_id, client_type,
			access_token_jti, refresh_token_jti, ip_address, user_agent,
			device_info, is_active, last_used_at, expires_at, created_at, updated_at
		FROM session
		WHERE user_id = $1 AND user_type = $2 AND is_active = TRUE
		ORDER BY last_used_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query, userID, userType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sessions := []Session{}
	for rows.Next() {
		var sess Session
		if err := rows.Scan(
			&sess.ID,
			&sess.UserID,
			&sess.UserType,
			&sess.DeviceID,
			&sess.ClientType,
			&sess.AccessTokenJTI,
			&sess.RefreshTokenJTI,
			&sess.IPAddress,
			&sess.UserAgent,
			&sess.DeviceInfo,
			&sess.IsActive,
			&sess.LastUsedAt,
			&sess.ExpiresAt,
			&sess.CreatedAt,
			&sess.UpdatedAt,
		); err != nil {
			return nil, err
		}
		sessions = append(sessions, sess)
	}

	return sessions, rows.Err()
}

// createVerificationToken creates a new verification token.
func (s *Service) createVerificationToken(ctx context.Context, params CreateTokenParams) error {
	query := `
		INSERT INTO auth_verification_token (
			id, token_hash, purpose, user_id, user_type, email, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := s.db.ExecContext(ctx, query,
		params.ID,
		params.TokenHash,
		params.Purpose,
		params.UserID,
		params.UserType,
		params.Email,
		params.ExpiresAt,
	)
	return err
}

// getVerificationTokenByHash retrieves a verification token by its hash.
func (s *Service) getVerificationTokenByHash(ctx context.Context, tokenHash string) (*VerificationToken, error) {
	query := `
		SELECT id, token_hash, purpose, user_id, user_type, email,
			expires_at, consumed_at, consumed_by_ip, created_at
		FROM auth_verification_token
		WHERE token_hash = $1
	`

	var token VerificationToken
	err := s.db.QueryRowContext(ctx, query, tokenHash).Scan(
		&token.ID,
		&token.TokenHash,
		&token.Purpose,
		&token.UserID,
		&token.UserType,
		&token.Email,
		&token.ExpiresAt,
		&token.ConsumedAt,
		&token.ConsumedByIP,
		&token.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvalidOrExpiredToken
		}
		return nil, err
	}

	return &token, nil
}

// consumeVerificationToken marks a token as consumed.
func (s *Service) consumeVerificationToken(ctx context.Context, tokenID string, ipAddress string) error {
	query := `
		UPDATE auth_verification_token
		SET consumed_at = NOW(),
			consumed_by_ip = $2
		WHERE id = $1 AND consumed_at IS NULL
	`

	result, err := s.db.ExecContext(ctx, query, tokenID, ipAddress)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrTokenAlreadyConsumed
	}

	return nil
}

// createOTPChallenge creates a new OTP challenge.
func (s *Service) createOTPChallenge(ctx context.Context, params CreateOTPParams) error {
	query := `
		INSERT INTO auth_otp_challenge (
			id, otp_hash, purpose, channel, user_id, user_type, recipient,
			max_attempts, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := s.db.ExecContext(ctx, query,
		params.ID,
		params.OTPHash,
		params.Purpose,
		params.Channel,
		params.UserID,
		params.UserType,
		params.Recipient,
		params.MaxAttempts,
		params.ExpiresAt,
	)
	return err
}

// getOTPChallengeByID retrieves an OTP challenge by ID.
func (s *Service) getOTPChallengeByID(ctx context.Context, challengeID string) (*OTPChallenge, error) {
	query := `
		SELECT id, otp_hash, purpose, channel, user_id, user_type, recipient,
			attempts, max_attempts, expires_at, verified_at, created_at
		FROM auth_otp_challenge
		WHERE id = $1
	`

	var challenge OTPChallenge
	err := s.db.QueryRowContext(ctx, query, challengeID).Scan(
		&challenge.ID,
		&challenge.OTPHash,
		&challenge.Purpose,
		&challenge.Channel,
		&challenge.UserID,
		&challenge.UserType,
		&challenge.Recipient,
		&challenge.Attempts,
		&challenge.MaxAttempts,
		&challenge.ExpiresAt,
		&challenge.VerifiedAt,
		&challenge.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvalidOTP
		}
		return nil, err
	}

	return &challenge, nil
}

// incrementOTPAttempts increments the attempt counter for an OTP challenge.
func (s *Service) incrementOTPAttempts(ctx context.Context, challengeID string) error {
	query := `
		UPDATE auth_otp_challenge
		SET attempts = attempts + 1
		WHERE id = $1
	`

	_, err := s.db.ExecContext(ctx, query, challengeID)
	return err
}

// verifyOTPChallenge marks an OTP challenge as verified.
func (s *Service) verifyOTPChallenge(ctx context.Context, challengeID string) error {
	query := `
		UPDATE auth_otp_challenge
		SET verified_at = NOW()
		WHERE id = $1 AND verified_at IS NULL
	`

	result, err := s.db.ExecContext(ctx, query, challengeID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrOTPAlreadyVerified
	}

	return nil
}

// updateEmailVerifiedAt marks a user's email as verified.
func (s *Service) updateEmailVerifiedAt(ctx context.Context, userID string, userType UserType) error {
	var tableName string
	switch userType {
	case UserTypeCustomer:
		tableName = "customer"
	case UserTypeBusiness:
		tableName = "business"
	case UserTypeAdmin:
		tableName = "admin"
	default:
		return ErrInvalidUserType
	}

	query := fmt.Sprintf(`
		UPDATE %s
		SET email_verified_at = NOW(),
			email_verified_source = 'link',
			updated_at = NOW()
		WHERE id = $1
	`, tableName)

	result, err := s.db.ExecContext(ctx, query, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrUserNotFound
	}

	return nil
}

// markEmailVerifiedFromKYC marks a user's email as verified via KYC during registration.
func (s *Service) markEmailVerifiedFromKYC(ctx context.Context, userID string, userType UserType, source string) error {
	var tableName string
	switch userType {
	case UserTypeCustomer:
		tableName = "customer"
	case UserTypeBusiness:
		tableName = "business"
	case UserTypeAdmin:
		// Admin doesn't support KYC-based verification
		return ErrInvalidUserType
	default:
		return ErrInvalidUserType
	}

	query := fmt.Sprintf(`
		UPDATE %s
		SET email_verified_at = NOW(),
			email_verified_source = $2,
			updated_at = NOW()
		WHERE id = $1
	`, tableName)

	result, err := s.db.ExecContext(ctx, query, userID, source)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrUserNotFound
	}

	return nil
}

// markPhoneVerifiedFromKYC marks a user's phone as verified via KYC during registration.
func (s *Service) markPhoneVerifiedFromKYC(ctx context.Context, userID string, userType UserType, source string) error {
	var tableName string
	switch userType {
	case UserTypeCustomer:
		tableName = "customer"
	case UserTypeBusiness:
		tableName = "business"
	case UserTypeAdmin:
		// Admin doesn't support KYC-based verification
		return ErrInvalidUserType
	default:
		return ErrInvalidUserType
	}

	query := fmt.Sprintf(`
		UPDATE %s
		SET phone_verified_at = NOW(),
			phone_verified_source = $2,
			updated_at = NOW()
		WHERE id = $1
	`, tableName)

	result, err := s.db.ExecContext(ctx, query, userID, source)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrUserNotFound
	}

	return nil
}

// isEmailVerified checks if a user's email is verified.
func (s *Service) isEmailVerified(ctx context.Context, userID string, userType UserType) (bool, error) {
	var tableName string
	switch userType {
	case UserTypeCustomer:
		tableName = "customer"
	case UserTypeBusiness:
		tableName = "business"
	case UserTypeAdmin:
		tableName = "admin"
	default:
		return false, ErrInvalidUserType
	}

	query := fmt.Sprintf(`
		SELECT email_verified_at IS NOT NULL
		FROM %s
		WHERE id = $1
	`, tableName)

	var verified bool
	err := s.db.QueryRowContext(ctx, query, userID).Scan(&verified)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, ErrUserNotFound
		}
		return false, err
	}

	return verified, nil
}

// getEmailVerificationInfo returns email verification status and source.
func (s *Service) getEmailVerificationInfo(ctx context.Context, userID string, userType UserType) (verified bool, source string, err error) {
	var tableName string
	switch userType {
	case UserTypeCustomer:
		tableName = "customer"
	case UserTypeBusiness:
		tableName = "business"
	case UserTypeAdmin:
		tableName = "admin"
	default:
		return false, "", ErrInvalidUserType
	}

	query := fmt.Sprintf(`
		SELECT email_verified_at IS NOT NULL, COALESCE(email_verified_source, '')
		FROM %s
		WHERE id = $1
	`, tableName)

	var isVerified bool
	var verifiedSource string
	err = s.db.QueryRowContext(ctx, query, userID).Scan(&isVerified, &verifiedSource)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, "", ErrUserNotFound
		}
		return false, "", err
	}

	return isVerified, verifiedSource, nil
}

// updatePassword updates a user's password.
func (s *Service) updatePassword(ctx context.Context, userID string, userType UserType, hashedPassword string) error {
	var tableName string
	switch userType {
	case UserTypeCustomer:
		tableName = "customer"
	case UserTypeBusiness:
		tableName = "business"
	case UserTypeAdmin:
		tableName = "admin"
	default:
		return ErrInvalidUserType
	}

	query := fmt.Sprintf(`
		UPDATE %s
		SET password = $2,
			password_changed_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
	`, tableName)

	result, err := s.db.ExecContext(ctx, query, userID, hashedPassword)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrUserNotFound
	}

	return nil
}

// getUserByEmail retrieves a user by email.
func (s *Service) getUserByEmail(ctx context.Context, email string, userType UserType) (id string, found bool, err error) {
	var tableName string
	switch userType {
	case UserTypeCustomer:
		tableName = "customer"
	case UserTypeBusiness:
		tableName = "business"
	case UserTypeAdmin:
		tableName = "admin"
	default:
		return "", false, ErrInvalidUserType
	}

	query := fmt.Sprintf(`
		SELECT id
		FROM %s
		WHERE email = $1
	`, tableName)

	var userID string
	err = s.db.QueryRowContext(ctx, query, email).Scan(&userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", false, nil
		}
		return "", false, err
	}

	return userID, true, nil
}
