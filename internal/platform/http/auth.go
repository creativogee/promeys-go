package http

import (
	"context"
	"net/http"
	"strings"
)

// AuthValidator is the interface for validating authentication tokens.
type AuthValidator interface {
	// ValidateSessionForHTTP validates an access token and returns user info.
	// This method is specifically for HTTP middleware to avoid circular imports.
	ValidateSessionForHTTP(ctx context.Context, accessToken string) (*SessionInfo, error)
}

// SessionInfo represents information about a validated session.
type SessionInfo struct {
	SessionID string
	UserID    string
	UserType  string
	DeviceID  string
}

// BearerFallbackFromQuery sets Authorization from a query parameter when the header is empty.
// Browsers' EventSource cannot send custom headers, so the console passes access_token on /api/v1/sse/connect.
func BearerFallbackFromQuery(queryParam string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") == "" {
				if t := r.URL.Query().Get(queryParam); t != "" {
					r.Header.Set("Authorization", "Bearer "+t)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// AuthMiddleware extracts and validates JWT from Authorization header.
func AuthMiddleware(validator AuthValidator) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract token from Authorization header
			token := extractBearerToken(r)
			if token == "" {
				Unauthorized(w, "missing authorization token")
				return
			}

			// Validate token
			sessionInfo, err := validator.ValidateSessionForHTTP(r.Context(), token)
			if err != nil {
				Unauthorized(w, "invalid or expired token")
				return
			}

			// Add user info to context
			ctx := context.WithValue(r.Context(), UserIDKey, sessionInfo.UserID)
			ctx = context.WithValue(ctx, UserTypeKey, sessionInfo.UserType)
			ctx = context.WithValue(ctx, SessionIDKey, sessionInfo.SessionID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuthMiddleware extracts and validates JWT but doesn't require it.
// Useful for endpoints that work with or without authentication.
func OptionalAuthMiddleware(validator AuthValidator) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract token from Authorization header
			token := extractBearerToken(r)
			if token != "" {
				// Try to validate token
				sessionInfo, err := validator.ValidateSessionForHTTP(r.Context(), token)
				if err == nil {
					// Add user info to context
					ctx := context.WithValue(r.Context(), UserIDKey, sessionInfo.UserID)
					ctx = context.WithValue(ctx, UserTypeKey, sessionInfo.UserType)
					ctx = context.WithValue(ctx, SessionIDKey, sessionInfo.SessionID)
					r = r.WithContext(ctx)
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireUserType ensures the authenticated user is of specific type(s).
func RequireUserType(userTypes ...string) Middleware {
	typeSet := make(map[string]bool)
	for _, t := range userTypes {
		typeSet[t] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userType := GetUserType(r.Context())
			if userType == "" {
				Unauthorized(w, "")
				return
			}

			if !typeSet[userType] {
				Forbidden(w, "access denied for this user type")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireCustomer ensures the authenticated user is a customer.
func RequireCustomer() Middleware {
	return RequireUserType("customer")
}

// RequireBusiness ensures the authenticated user is a business.
func RequireBusiness() Middleware {
	return RequireUserType("business")
}

// RequireAdmin ensures the authenticated user is an admin.
func RequireAdmin() Middleware {
	return RequireUserType("admin")
}

// SessionIDKey is the context key for session ID.
const SessionIDKey ContextKey = "session_id"

// GetSessionID gets the session ID from context.
func GetSessionID(ctx context.Context) string {
	if id, ok := ctx.Value(SessionIDKey).(string); ok {
		return id
	}
	return ""
}

// PermissionChecker checks if an admin has a specific permission.
type PermissionChecker interface {
	HasPermission(ctx context.Context, adminID, resource, action string) (bool, error)
}

// RequirePermission ensures the admin has the required resource:action permission.
func RequirePermission(checker PermissionChecker, resource, action string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userType := GetUserType(r.Context())
			if userType != "admin" {
				Forbidden(w, "admin access required")
				return
			}

			userID := GetUserID(r.Context())
			ok, err := checker.HasPermission(r.Context(), userID, resource, action)
			if err != nil || !ok {
				Forbidden(w, "insufficient permissions")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireBusinessOrPermission allows business users (any) or admin users with the given permission.
// Used for endpoints that serve different data based on user type (e.g. business sees own data, admin sees all).
func RequireBusinessOrPermission(checker PermissionChecker, resource, action string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userType := GetUserType(r.Context())
			if userType == "" {
				Unauthorized(w, "")
				return
			}

			if userType == "business" {
				next.ServeHTTP(w, r)
				return
			}

			if userType == "admin" {
				userID := GetUserID(r.Context())
				ok, err := checker.HasPermission(r.Context(), userID, resource, action)
				if err != nil || !ok {
					Forbidden(w, "insufficient permissions")
					return
				}
				next.ServeHTTP(w, r)
				return
			}

			Forbidden(w, "access denied for this user type")
		})
	}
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
