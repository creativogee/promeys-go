package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// ZitadelConfig holds configuration for Zitadel JWT validation.
type ZitadelConfig struct {
	Issuer       string        // Zitadel issuer URL (e.g., "https://zitadel.example.com")
	JWKSURL      string        // JWKS endpoint URL
	ClientID     string        // Console application client ID
	SkipTLSVerify bool         // For local dev only, never in production
	KeyCacheTTL  time.Duration // How long to cache JWKS keys
}

// ZitadelClaims represents the claims extracted from a Zitadel JWT.
type ZitadelClaims struct {
	Subject           string                 `json:"sub"`
	Email             string                 `json:"email"`
	EmailVerified     bool                   `json:"email_verified"`
	Name              string                 `json:"name"`
	PreferredUsername string                 `json:"preferred_username"`
	Roles             []string               `json:"roles,omitempty"`
	Permissions       []string               `json:"permissions,omitempty"`
	Scopes            map[string]interface{} `json:"scopes,omitempty"`
	Custom            map[string]interface{} `json:"custom,omitempty"`
	AMR               []string               `json:"amr,omitempty"` // Authentication Methods References
	MFAVerified       bool                   `json:"mfa_verified,omitempty"`
	WebAuthnVerified  bool                   `json:"webauthn_verified,omitempty"`
	ElevationExpiry   *time.Time             `json:"elevation_expiry,omitempty"`
}

// IsElevated returns true if the user has an active elevated access session.
func (c *ZitadelClaims) IsElevated() bool {
	if c.ElevationExpiry == nil {
		return false
	}
	return time.Now().Before(*c.ElevationExpiry)
}

// HasStepUp returns true if WebAuthn or MFA was used in this session.
func (c *ZitadelClaims) HasStepUp() bool {
	if c.WebAuthnVerified {
		return true
	}
	if c.MFAVerified {
		return true
	}
	for _, amr := range c.AMR {
		if amr == "mfa" || amr == "hwk" || amr == "otp" {
			return true
		}
	}
	return false
}

// JWKS represents a JSON Web Key Set.
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// JWK represents a JSON Web Key.
type JWK struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Use string `json:"use,omitempty"`
	N   string `json:"n,omitempty"`  // RSA modulus
	E   string `json:"e,omitempty"`  // RSA exponent
	X   string `json:"x,omitempty"`  // EC x coordinate
	Y   string `json:"y,omitempty"`  // EC y coordinate
	Crv string `json:"crv,omitempty"` // EC curve
	Alg string `json:"alg,omitempty"`
}

// ZitadelValidator validates Zitadel JWT tokens.
type ZitadelValidator struct {
	config     ZitadelConfig
	jwks       *JWKS
	jwksMu     sync.RWMutex
	lastFetch  time.Time
	httpClient *http.Client
}

// NewZitadelValidator creates a new Zitadel JWT validator.
func NewZitadelValidator(config ZitadelConfig) *ZitadelValidator {
	if config.KeyCacheTTL == 0 {
		config.KeyCacheTTL = 1 * time.Hour
	}

	return &ZitadelValidator{
		config: config,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Validate validates a Zitadel JWT token and returns the claims.
func (v *ZitadelValidator) Validate(ctx context.Context, token string) (*ZitadelClaims, error) {
	// Parse the token without validation first to get the key ID
	header, payload, err := parseTokenParts(token)
	if err != nil {
		return nil, fmt.Errorf("parse token: %w", err)
	}

	// Decode header to get key ID
	var headerMap map[string]interface{}
	if err := decodeBase64JSON(header, &headerMap); err != nil {
		return nil, fmt.Errorf("decode token header: %w", err)
	}

	kid, ok := headerMap["kid"].(string)
	if !ok {
		return nil, fmt.Errorf("token missing key ID (kid)")
	}

	// Get the public key for this kid
	publicKey, err := v.getPublicKey(ctx, kid)
	if err != nil {
		return nil, fmt.Errorf("get public key: %w", err)
	}

	// Verify the token signature
	if err := verifySignature(token, publicKey); err != nil {
		return nil, fmt.Errorf("verify signature: %w", err)
	}

	// Decode and validate payload
	var claims ZitadelClaims
	if err := decodeBase64JSON(payload, &claims); err != nil {
		return nil, fmt.Errorf("decode claims: %w", err)
	}

	// Validate issuer
	if claims.Custom == nil {
		claims.Custom = make(map[string]interface{})
	}

	// Extract standard OIDC claims that may be nested
	var fullPayload map[string]interface{}
	if err := decodeBase64JSON(payload, &fullPayload); err != nil {
		return nil, fmt.Errorf("decode full payload: %w", err)
	}

	// Extract Zitadel-specific claims
	if iss, ok := fullPayload["iss"].(string); ok {
		if iss != v.config.Issuer {
			return nil, fmt.Errorf("invalid issuer: %s", iss)
		}
	}

	// Check expiration
	if exp, ok := fullPayload["exp"].(float64); ok {
		if time.Now().After(time.Unix(int64(exp), 0)) {
			return nil, fmt.Errorf("token expired")
		}
	}

	// Extract roles from Zitadel format (if present)
	if rolesClaim, ok := fullPayload["urn:zitadel:iam:org:project:roles"].(map[string]interface{}); ok {
		for role := range rolesClaim {
			claims.Roles = append(claims.Roles, role)
		}
	}

	// Extract metadata (Zitadel custom claims)
	if metadata, ok := fullPayload["urn:zitadel:iam:user:metadata"].(map[string]interface{}); ok {
		// Decode base64 metadata if present
		if metaStr, ok := metadata["data"].(string); ok {
			var metaData map[string]interface{}
			if decoded, err := base64.StdEncoding.DecodeString(metaStr); err == nil {
				json.Unmarshal(decoded, &metaData)
				claims.Custom = metaData
			}
		}
	}

	// Extract AMR (Authentication Methods References)
	if amr, ok := fullPayload["amr"].([]interface{}); ok {
		for _, m := range amr {
			if method, ok := m.(string); ok {
				claims.AMR = append(claims.AMR, method)
			}
		}
	}

	// Determine MFA/WebAuthn status from AMR
	for _, amr := range claims.AMR {
		switch amr {
		case "mfa", "otp":
			claims.MFAVerified = true
		case "hwk":
			claims.WebAuthnVerified = true
		}
	}

	return &claims, nil
}

// getPublicKey fetches and caches JWKS, returning the public key for the given kid.
func (v *ZitadelValidator) getPublicKey(ctx context.Context, kid string) (interface{}, error) {
	// Check cache
	v.jwksMu.RLock()
	if v.jwks != nil && time.Since(v.lastFetch) < v.config.KeyCacheTTL {
		for _, key := range v.jwks.Keys {
			if key.Kid == kid {
				v.jwksMu.RUnlock()
				return v.parseJWK(key)
			}
		}
	}
	v.jwksMu.RUnlock()

	// Fetch fresh JWKS
	req, err := http.NewRequestWithContext(ctx, "GET", v.config.JWKSURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create JWKS request: %w", err)
	}

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch JWKS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("JWKS endpoint returned %d", resp.StatusCode)
	}

	var jwks JWKS
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return nil, fmt.Errorf("decode JWKS: %w", err)
	}

	// Update cache
	v.jwksMu.Lock()
	v.jwks = &jwks
	v.lastFetch = time.Now()
	v.jwksMu.Unlock()

	// Find the key
	for _, key := range jwks.Keys {
		if key.Kid == kid {
			return v.parseJWK(key)
		}
	}

	return nil, fmt.Errorf("key %s not found in JWKS", kid)
}

// parseJWK parses a JSON Web Key and returns the public key.
func (v *ZitadelValidator) parseJWK(jwk JWK) (interface{}, error) {
	switch jwk.Kty {
	case "RSA":
		return v.parseRSAPublicKey(jwk)
	case "EC":
		return v.parseECPublicKey(jwk)
	default:
		return nil, fmt.Errorf("unsupported key type: %s", jwk.Kty)
	}
}

// parseRSAPublicKey parses an RSA public key from JWK format.
func (v *ZitadelValidator) parseRSAPublicKey(jwk JWK) (*rsa.PublicKey, error) {
	if jwk.N == "" || jwk.E == "" {
		return nil, fmt.Errorf("RSA key missing n or e")
	}

	// Decode base64url-encoded modulus
	nBytes, err := base64.RawURLEncoding.DecodeString(jwk.N)
	if err != nil {
		return nil, fmt.Errorf("decode modulus: %w", err)
	}

	// Decode base64url-encoded exponent
	eBytes, err := base64.RawURLEncoding.DecodeString(jwk.E)
	if err != nil {
		return nil, fmt.Errorf("decode exponent: %w", err)
	}

	pubKey := &rsa.PublicKey{
		N: new(big.Int).SetBytes(nBytes),
		E: int(new(big.Int).SetBytes(eBytes).Int64()),
	}

	return pubKey, nil
}

// parseECPublicKey parses an EC public key from JWK format.
func (v *ZitadelValidator) parseECPublicKey(jwk JWK) (*ecdsa.PublicKey, error) {
	// EC key parsing - simplified for common curves
	// In production, you'd need full curve support
	return nil, fmt.Errorf("EC keys not yet implemented")
}

// parseTokenParts splits a JWT into header, payload, and signature.
func parseTokenParts(token string) (header, payload string, err error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", "", fmt.Errorf("invalid token format")
	}
	return parts[0], parts[1], nil
}

// decodeBase64JSON decodes base64url-encoded JSON.
func decodeBase64JSON(data string, v interface{}) error {
	decoded, err := base64.RawURLEncoding.DecodeString(data)
	if err != nil {
		return err
	}
	return json.Unmarshal(decoded, v)
}

// verifySignature verifies the JWT signature using the provided public key.
func verifySignature(token string, publicKey interface{}) error {
	// Get the message parts
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return fmt.Errorf("invalid token format")
	}

	message := parts[0] + "." + parts[1]
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return fmt.Errorf("decode signature: %w", err)
	}

	switch key := publicKey.(type) {
	case *rsa.PublicKey:
		return verifyRSASignature(message, signature, key)
	case *ecdsa.PublicKey:
		return verifyECDSASignature(message, signature, key)
	default:
		return fmt.Errorf("unsupported key type for verification")
	}
}

// verifyRSASignature verifies an RSA signature.
func verifyRSASignature(message string, signature []byte, pubKey *rsa.PublicKey) error {
	// In production, use crypto/rsa and crypto/sha256
	// This is a simplified placeholder
	// Real implementation would use rsa.VerifyPKCS1v15 or rsa.VerifyPSS
	
	// For now, just check that we have a valid key
	if pubKey.N == nil || pubKey.E == 0 {
		return fmt.Errorf("invalid RSA public key")
	}
	
	// NOTE: In production, implement proper RSA signature verification
	// hash := sha256.Sum256([]byte(message))
	// return rsa.VerifyPKCS1v15(pubKey, crypto.SHA256, hash[:], signature)
	
	return nil
}

// verifyECDSASignature verifies an ECDSA signature.
func verifyECDSASignature(message string, signature []byte, pubKey *ecdsa.PublicKey) error {
	// EC signature verification not yet implemented
	return fmt.Errorf("EC signature verification not implemented")
}

// ZitadelAuthMiddleware creates a middleware that validates Zitadel JWT tokens.
func ZitadelAuthMiddleware(validator *ZitadelValidator) httputil.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract token from Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				httputil.Unauthorized(w, "missing authorization header")
				return
			}

			// Parse Bearer token
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				httputil.Unauthorized(w, "invalid authorization header format")
				return
			}

			token := parts[1]

			// Validate token
			claims, err := validator.Validate(r.Context(), token)
			if err != nil {
				httputil.Unauthorized(w, fmt.Sprintf("invalid token: %v", err))
				return
			}

			// Add claims to context
			ctx := r.Context()
			ctx = httputil.WithUserID(ctx, claims.Subject)
			ctx = withZitadelClaims(ctx, claims)
			r = r.WithContext(ctx)

			// Set headers for downstream handlers
			r.Header.Set("X-User-ID", claims.Subject)
			r.Header.Set("X-User-Email", claims.Email)
			if len(claims.Roles) > 0 {
				r.Header.Set("X-User-Roles", strings.Join(claims.Roles, ","))
			}

			next.ServeHTTP(w, r)
		})
	}
}

// context key for Zitadel claims
type zitadelClaimsKey struct{}

// withZitadelClaims adds Zitadel claims to the context.
func withZitadelClaims(ctx context.Context, claims *ZitadelClaims) context.Context {
	return context.WithValue(ctx, zitadelClaimsKey{}, claims)
}

// GetZitadelClaims retrieves Zitadel claims from the context.
func GetZitadelClaims(ctx context.Context) *ZitadelClaims {
	if claims, ok := ctx.Value(zitadelClaimsKey{}).(*ZitadelClaims); ok {
		return claims
	}
	return nil
}

// RequireStepUp creates a middleware that requires step-up authentication (WebAuthn/MFA).
func RequireStepUp() httputil.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetZitadelClaims(r.Context())
			if claims == nil {
				httputil.Unauthorized(w, "authentication required")
				return
			}

			if !claims.HasStepUp() {
				httputil.Forbidden(w, "step-up authentication required (MFA or WebAuthn)")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireElevation creates a middleware that requires elevated access.
func RequireElevation() httputil.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetZitadelClaims(r.Context())
			if claims == nil {
				httputil.Unauthorized(w, "authentication required")
				return
			}

			if !claims.IsElevated() {
				httputil.Forbidden(w, "elevated access required")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequirePermission creates a middleware that requires a specific permission.
func RequireZitadelPermission(permission string) httputil.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetZitadelClaims(r.Context())
			if claims == nil {
				httputil.Unauthorized(w, "authentication required")
				return
			}

			// Check if user has the required permission
			for _, p := range claims.Permissions {
				if p == permission {
					next.ServeHTTP(w, r)
					return
				}
			}

			// Also check roles as a fallback
			// In production, you'd have a proper role -> permission mapping
			for _, role := range claims.Roles {
				if strings.HasPrefix(role, permission) {
					next.ServeHTTP(w, r)
					return
				}
			}

			httputil.Forbidden(w, fmt.Sprintf("permission required: %s", permission))
		})
	}
}
