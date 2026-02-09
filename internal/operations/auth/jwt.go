package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
)

// JWTConfig contains JWT configuration.
type JWTConfig struct {
	SecretKey          string
	AccessTokenExpiry  time.Duration
	RefreshTokenExpiry time.Duration
	EncryptionKey      string // 32-byte key for AES-256-GCM encryption
}

// DefaultJWTConfig returns default JWT configuration.
func DefaultJWTConfig() JWTConfig {
	return JWTConfig{
		AccessTokenExpiry:  15 * time.Minute,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
	}
}

// JWTManager handles JWT token operations.
type JWTManager struct {
	config JWTConfig
}

// NewJWTManager creates a new JWT manager.
func NewJWTManager(config JWTConfig) *JWTManager {
	return &JWTManager{
		config: config,
	}
}

// GenerateTokenPair generates an access and refresh token pair.
func (m *JWTManager) GenerateTokenPair(userID string, userType UserType, sessionID, deviceID string) (*TokenPair, string, string, error) {
	now := time.Now()

	// Generate access token
	accessJTI := idgen.New()
	accessClaims := AccessTokenClaims{
		Claims: Claims{
			UserID:    userID,
			UserType:  userType,
			SessionID: sessionID,
			DeviceID:  deviceID,
			IssuedAt:  now.Unix(),
			ExpiresAt: now.Add(m.config.AccessTokenExpiry).Unix(),
			TokenID:   accessJTI,
		},
		Type: "access",
	}

	accessToken, err := m.encodeAndEncryptToken(accessClaims)
	if err != nil {
		return nil, "", "", fmt.Errorf("generate access token: %w", err)
	}

	// Generate refresh token
	refreshJTI := idgen.New()
	refreshClaims := RefreshTokenClaims{
		Claims: Claims{
			UserID:    userID,
			UserType:  userType,
			SessionID: sessionID,
			DeviceID:  deviceID,
			IssuedAt:  now.Unix(),
			ExpiresAt: now.Add(m.config.RefreshTokenExpiry).Unix(),
			TokenID:   refreshJTI,
		},
		Type: "refresh",
	}

	refreshToken, err := m.encodeAndEncryptToken(refreshClaims)
	if err != nil {
		return nil, "", "", fmt.Errorf("generate refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(m.config.AccessTokenExpiry.Seconds()),
		TokenType:    "Bearer",
	}, accessJTI, refreshJTI, nil
}

// ValidateAccessToken validates an access token and returns its claims.
func (m *JWTManager) ValidateAccessToken(token string) (*AccessTokenClaims, error) {
	var claims AccessTokenClaims
	if err := m.decryptAndDecodeToken(token, &claims); err != nil {
		return nil, err
	}

	if claims.Type != "access" {
		return nil, ErrInvalidTokenType
	}

	if time.Unix(claims.ExpiresAt, 0).Before(time.Now()) {
		return nil, ErrTokenExpired
	}

	return &claims, nil
}

// ValidateRefreshToken validates a refresh token and returns its claims.
func (m *JWTManager) ValidateRefreshToken(token string) (*RefreshTokenClaims, error) {
	var claims RefreshTokenClaims
	if err := m.decryptAndDecodeToken(token, &claims); err != nil {
		return nil, err
	}

	if claims.Type != "refresh" {
		return nil, ErrInvalidTokenType
	}

	if time.Unix(claims.ExpiresAt, 0).Before(time.Now()) {
		return nil, ErrTokenExpired
	}

	return &claims, nil
}

// encodeAndEncryptToken encodes claims as JSON and encrypts with AES-GCM.
func (m *JWTManager) encodeAndEncryptToken(claims interface{}) (string, error) {
	// Encode claims as JSON
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("marshal claims: %w", err)
	}

	// Encrypt with AES-GCM
	encrypted, err := m.encrypt(payload)
	if err != nil {
		return "", err
	}

	return encrypted, nil
}

// decryptAndDecodeToken decrypts a token and decodes the JSON claims.
func (m *JWTManager) decryptAndDecodeToken(token string, claims interface{}) error {
	// Decrypt token
	decrypted, err := m.decrypt(token)
	if err != nil {
		return err
	}

	// Decode JSON claims
	if err := json.Unmarshal(decrypted, claims); err != nil {
		return ErrInvalidToken
	}

	return nil
}

// encrypt encrypts data using AES-256-GCM.
func (m *JWTManager) encrypt(plaintext []byte) (string, error) {
	key := []byte(m.config.EncryptionKey)
	if len(key) != 32 {
		return "", fmt.Errorf("encryption key must be 32 bytes")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", ErrEncryptionFailed
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", ErrEncryptionFailed
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", ErrEncryptionFailed
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.URLEncoding.EncodeToString(ciphertext), nil
}

// decrypt decrypts data using AES-256-GCM.
func (m *JWTManager) decrypt(ciphertext string) ([]byte, error) {
	key := []byte(m.config.EncryptionKey)
	if len(key) != 32 {
		return nil, fmt.Errorf("encryption key must be 32 bytes")
	}

	data, err := base64.URLEncoding.DecodeString(ciphertext)
	if err != nil {
		return nil, ErrDecryptionFailed
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, ErrDecryptionFailed
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, ErrDecryptionFailed
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, ErrDecryptionFailed
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return nil, ErrDecryptionFailed
	}

	return plaintext, nil
}

// GetAccessTokenExpiry returns the access token expiry duration.
func (m *JWTManager) GetAccessTokenExpiry() time.Duration {
	return m.config.AccessTokenExpiry
}

// GetRefreshTokenExpiry returns the refresh token expiry duration.
func (m *JWTManager) GetRefreshTokenExpiry() time.Duration {
	return m.config.RefreshTokenExpiry
}
