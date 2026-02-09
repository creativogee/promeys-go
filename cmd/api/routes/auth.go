package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/auth"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterAuthRoutes registers authentication routes.
func RegisterAuthRoutes(mux *http.ServeMux, handler *auth.Handler, protected httputil.Middleware) {
	// Public routes (login/refresh/verification/recovery)
	mux.HandleFunc("POST /api/v1/customers/login", handler.LoginCustomer)
	mux.HandleFunc("POST /api/v1/businesses/login", handler.LoginBusiness)
	mux.HandleFunc("POST /api/v1/auth/refresh", handler.Refresh)

	// Email verification (public - requires authenticated user)
	mux.Handle("POST /api/v1/auth/verify-email/request", protected(http.HandlerFunc(handler.RequestEmailVerification)))
	mux.HandleFunc("POST /api/v1/auth/verify-email/confirm", handler.VerifyEmail)

	// Password reset (public)
	mux.HandleFunc("POST /api/v1/auth/password-reset/request", handler.RequestPasswordReset)
	mux.HandleFunc("POST /api/v1/auth/password-reset/confirm", handler.ResetPassword)

	// OTP (public - for verification and reset flows)
	mux.Handle("POST /api/v1/auth/otp/request", protected(http.HandlerFunc(handler.RequestOTP)))
	mux.HandleFunc("POST /api/v1/auth/otp/verify", handler.VerifyOTP)

	// Protected shared routes (require authentication of any type)
	mux.Handle("POST /api/v1/auth/logout", protected(http.HandlerFunc(handler.Logout)))
	mux.Handle("GET /api/v1/auth/sessions", protected(http.HandlerFunc(handler.GetSessions)))
	mux.Handle("DELETE /api/v1/auth/sessions/{id}", protected(http.HandlerFunc(handler.RevokeSession)))
}
