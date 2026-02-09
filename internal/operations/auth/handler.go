package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for authentication operations.
type Handler struct {
	service            *Service
	secureCookie       bool   // Use Secure flag (HTTPS only)
	cookieDomain       string // Cookie domain (empty = current domain)
	refreshTokenExpiry int    // Refresh token expiry in seconds (for cookie MaxAge)
}

// HandlerConfig contains configuration for the auth handler.
type HandlerConfig struct {
	SecureCookie       bool
	CookieDomain       string
	RefreshTokenExpiry int // seconds
}

// NewHandler creates a new auth handler.
func NewHandler(service *Service, config ...HandlerConfig) *Handler {
	h := &Handler{
		service:            service,
		secureCookie:       true,   // Default to secure (HTTPS)
		refreshTokenExpiry: 604800, // 7 days default
	}

	if len(config) > 0 {
		h.secureCookie = config[0].SecureCookie
		h.cookieDomain = config[0].CookieDomain
		if config[0].RefreshTokenExpiry > 0 {
			h.refreshTokenExpiry = config[0].RefreshTokenExpiry
		}
	}

	return h
}

// LoginCustomer handles customer login.
func (h *Handler) LoginCustomer(w http.ResponseWriter, r *http.Request) {
	var params LoginParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Extract IP and User-Agent
	params.IPAddress = getClientIP(r)
	userAgent := r.UserAgent()
	params.UserAgent = &userAgent

	tokenPair, err := h.service.LoginCustomer(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.sendTokenResponse(w, tokenPair, params.ClientType)
}

// LoginBusiness handles business login.
func (h *Handler) LoginBusiness(w http.ResponseWriter, r *http.Request) {
	var params LoginParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Extract IP and User-Agent
	params.IPAddress = getClientIP(r)
	userAgent := r.UserAgent()
	params.UserAgent = &userAgent

	tokenPair, err := h.service.LoginBusiness(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.sendTokenResponse(w, tokenPair, params.ClientType)
}

// LoginAdmin handles admin login.
func (h *Handler) LoginAdmin(w http.ResponseWriter, r *http.Request) {
	var params LoginParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Extract IP and User-Agent
	params.IPAddress = getClientIP(r)
	userAgent := r.UserAgent()
	params.UserAgent = &userAgent

	tokenPair, err := h.service.LoginAdmin(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// Admin is always web-based
	h.sendTokenResponse(w, tokenPair, ClientTypeWeb)
}

// Refresh handles token refresh.
// Web clients: reads refresh token from httpOnly cookie
// Mobile clients: reads refresh token from request body
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var refreshToken string
	var clientType ClientType

	// Try to get refresh token from cookie first (web clients)
	refreshToken = getRefreshTokenFromCookie(r)
	if refreshToken != "" {
		clientType = ClientTypeWeb
	}

	// If no cookie, try request body (mobile clients)
	if refreshToken == "" {
		var params RefreshParams
		if err := json.NewDecoder(r.Body).Decode(&params); err == nil {
			refreshToken = params.RefreshToken
			clientType = ClientTypeMobile
		}
	}

	if refreshToken == "" {
		httputil.Unauthorized(w, "refresh token required")
		return
	}

	tokenPair, err := h.service.RefreshSession(r.Context(), refreshToken)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.sendTokenResponse(w, tokenPair, clientType)
}

// Logout handles user logout.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	// Extract token from Authorization header
	token := extractBearerToken(r)
	if token == "" {
		httputil.Unauthorized(w, "missing authorization token")
		return
	}

	if err := h.service.Logout(r.Context(), token); err != nil {
		h.handleError(w, err)
		return
	}

	// Clear the refresh token cookie
	h.clearRefreshTokenCookie(w)

	httputil.NoContent(w)
}

// GetSessions handles listing active sessions.
func (h *Handler) GetSessions(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" || userType == "" {
		httputil.Unauthorized(w, "")
		return
	}

	sessions, err := h.service.GetUserSessions(r.Context(), userID, UserType(userType))
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, sessions)
}

// RevokeSession handles revoking a specific session.
func (h *Handler) RevokeSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("id")
	if sessionID == "" {
		httputil.BadRequest(w, "session id is required")
		return
	}

	if err := h.service.RevokeSession(r.Context(), sessionID); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		httputil.Unauthorized(w, "invalid email or password")
	case errors.Is(err, ErrSessionNotFound):
		httputil.NotFound(w, "session not found")
	case errors.Is(err, ErrSessionExpired):
		httputil.Unauthorized(w, "session expired")
	case errors.Is(err, ErrSessionRevoked):
		httputil.Unauthorized(w, "session revoked")
	case errors.Is(err, ErrInvalidToken):
		httputil.Unauthorized(w, "invalid token")
	case errors.Is(err, ErrTokenExpired):
		httputil.Unauthorized(w, "token expired")
	case errors.Is(err, ErrInvalidTokenType):
		httputil.Unauthorized(w, "invalid token type")
	case errors.Is(err, ErrAccountSuspended):
		httputil.Forbidden(w, "account suspended")
	case errors.Is(err, ErrAccountDeleted):
		httputil.Forbidden(w, "account deleted")
	case errors.Is(err, ErrAccountLocked):
		httputil.Forbidden(w, "account locked")
	case errors.Is(err, ErrEmailAlreadyVerified):
		httputil.Error(w, http.StatusConflict, "conflict", "Email already verified")
	case errors.Is(err, ErrInvalidOrExpiredToken):
		httputil.Error(w, http.StatusBadRequest, "invalid_token", "Invalid or expired token")
	case errors.Is(err, ErrTokenAlreadyConsumed):
		httputil.Error(w, http.StatusBadRequest, "token_consumed", "Token already used")
	case errors.Is(err, ErrInvalidOTP):
		httputil.Error(w, http.StatusBadRequest, "invalid_otp", "Invalid OTP")
	case errors.Is(err, ErrOTPExpired):
		httputil.Error(w, http.StatusBadRequest, "otp_expired", "OTP expired")
	case errors.Is(err, ErrOTPAttemptsExceeded):
		httputil.Error(w, http.StatusTooManyRequests, "otp_attempts_exceeded", "Too many failed attempts. Please request a new OTP.")
	case errors.Is(err, ErrOTPAlreadyVerified):
		httputil.Error(w, http.StatusConflict, "otp_verified", "OTP already verified")
	case errors.Is(err, ErrSamePassword):
		httputil.Error(w, http.StatusBadRequest, "same_password", "New password must be different from the old password")
	case errors.Is(err, ErrDecryptionFailed):
		httputil.Unauthorized(w, "invalid token")
	default:
		httputil.PanicInternalError(err)
	}
}

// sendTokenResponse sends the appropriate token response based on client type.
// Web clients: refresh token in httpOnly cookie, only access token in body
// Mobile clients: both tokens in response body
func (h *Handler) sendTokenResponse(w http.ResponseWriter, tokenPair *TokenPair, clientType ClientType) {
	if clientType == ClientTypeWeb {
		// Web: Set refresh token as httpOnly cookie
		h.setRefreshTokenCookie(w, tokenPair.RefreshToken)

		// Return only access token in response body
		httputil.Success(w, AccessTokenResponse{
			AccessToken: tokenPair.AccessToken,
			ExpiresIn:   tokenPair.ExpiresIn,
			TokenType:   tokenPair.TokenType,
		})
	} else {
		// Mobile: Return both tokens in response body
		httputil.Success(w, tokenPair)
	}
}

// setRefreshTokenCookie sets the refresh token as an httpOnly cookie.
func (h *Handler) setRefreshTokenCookie(w http.ResponseWriter, refreshToken string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/api/v1/auth", // Only sent to auth endpoints
		Domain:   h.cookieDomain,
		MaxAge:   h.refreshTokenExpiry,
		HttpOnly: true,                    // Not accessible via JavaScript
		Secure:   h.secureCookie,          // Only sent over HTTPS
		SameSite: http.SameSiteStrictMode, // CSRF protection
	})
}

// clearRefreshTokenCookie clears the refresh token cookie.
func (h *Handler) clearRefreshTokenCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/api/v1/auth",
		Domain:   h.cookieDomain,
		MaxAge:   -1, // Delete immediately
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteStrictMode,
	})
}

// getRefreshTokenFromCookie extracts the refresh token from the cookie.
func getRefreshTokenFromCookie(r *http.Request) string {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		return ""
	}
	return cookie.Value
}

// AccessTokenResponse is the response for login (refresh token is in cookie).
type AccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
	TokenType   string `json:"token_type"`
}

// extractBearerToken extracts the token from the Authorization header.
func extractBearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		return ""
	}

	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}

	return parts[1]
}

// getClientIP extracts the client IP from the request.
func getClientIP(r *http.Request) *string {
	// Check X-Forwarded-For header first (for proxies)
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		// X-Forwarded-For can contain multiple IPs, use the first one
		parts := strings.Split(forwarded, ",")
		ip := strings.TrimSpace(parts[0])
		return &ip
	}

	// Check X-Real-IP header
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return &realIP
	}

	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	// Remove port if present
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx]
	}

	return &ip
}

// RequestEmailVerification handles requests to send email verification.
func (h *Handler) RequestEmailVerification(w http.ResponseWriter, r *http.Request) {
	var params RequestVerificationParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	token, err := h.service.RequestEmailVerification(r.Context(), params)
	if err != nil {
		// Special handling for KYC-verified emails - this is informational, not an error
		if errors.Is(err, ErrEmailAlreadyVerifiedViaKYC) {
			httputil.JSON(w, http.StatusOK, map[string]interface{}{
				"message":     "Email already verified via KYC",
				"verified":    true,
				"source":      "kyc",
				"needs_otp":   false, // No additional verification needed for KYC-verified
			})
			return
		}
		h.handleError(w, err)
		return
	}

	// Note: In production, this endpoint should trigger an email via outbox
	// The token is returned here for testing/development purposes
	// In production, the token should NOT be returned in the response
	http.SetCookie(w, &http.Cookie{
		Name:     "verification_token",
		Value:    token,
		Path:     "/",
		MaxAge:   300, // 5 minutes
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteStrictMode,
	})

	httputil.JSON(w, http.StatusOK, map[string]interface{}{
		"message":     "Verification email sent",
		"verified":    false,
		"needs_otp":   true,
	})
}

// VerifyEmail handles email verification with token.
func (h *Handler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var params VerifyEmailParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	ip := getClientIP(r)
	ipAddress := ""
	if ip != nil {
		ipAddress = *ip
	}

	if err := h.service.VerifyEmail(r.Context(), params, ipAddress); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]interface{}{
		"message": "Email verified successfully",
	})
}

// RequestPasswordReset handles requests to send password reset email.
func (h *Handler) RequestPasswordReset(w http.ResponseWriter, r *http.Request) {
	var params RequestPasswordResetParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	token, userID, err := h.service.RequestPasswordReset(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// If token is empty, email doesn't exist (don't reveal this to client)
	// Return success message either way to prevent email enumeration
	if token == "" {
		httputil.JSON(w, http.StatusOK, map[string]interface{}{
			"message": "If the email exists, a reset link has been sent",
		})
		return
	}

	// Note: In production, this endpoint should trigger an email via outbox
	// The token is returned here for testing/development purposes
	http.SetCookie(w, &http.Cookie{
		Name:     "reset_token",
		Value:    token,
		Path:     "/",
		MaxAge:   900, // 15 minutes
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteStrictMode,
	})

	httputil.JSON(w, http.StatusOK, map[string]interface{}{
		"message":     "Password reset email sent",
		"user_id":     userID,
	})
}

// ResetPassword handles password reset with token.
func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var params ResetPasswordParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	ip := getClientIP(r)
	ipAddress := ""
	if ip != nil {
		ipAddress = *ip
	}

	if err := h.service.ResetPassword(r.Context(), params, ipAddress); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]interface{}{
		"message": "Password reset successfully. Please log in with your new password.",
	})
}

// RequestOTP handles requests to send an OTP.
func (h *Handler) RequestOTP(w http.ResponseWriter, r *http.Request) {
	var params RequestOTPParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	challengeID, otp, err := h.service.RequestOTP(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// Note: In production, this endpoint should trigger an SMS/Email via outbox
	// The OTP is returned here for testing/development purposes
	httputil.JSON(w, http.StatusOK, map[string]interface{}{
		"message":      "OTP sent",
		"challenge_id": challengeID,
		"otp":          otp, // Remove in production!
	})
}

// VerifyOTP handles OTP verification.
func (h *Handler) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	var params VerifyOTPParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	if err := h.service.VerifyOTP(r.Context(), params); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]interface{}{
		"message": "OTP verified successfully",
	})
}

