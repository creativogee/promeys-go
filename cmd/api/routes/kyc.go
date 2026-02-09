package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/kyc"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterKYCRoutes registers KYC routes.
func RegisterKYCRoutes(
	mux *http.ServeMux,
	kycHandler *kyc.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Public
	mux.HandleFunc("GET /api/v1/kyc/requirements/{tier}", kycHandler.GetTierRequirements)

	// Customer-only middleware
	customer := httputil.Chain(protected, httputil.RequireCustomer())

	// Authenticated
	mux.Handle("GET /api/v1/kyc/status", protected(http.HandlerFunc(kycHandler.GetStatus)))
	mux.Handle("POST /api/v1/kyc/submit", customer(http.HandlerFunc(kycHandler.SubmitKYC)))
	mux.Handle("POST /api/v1/kyc/consent", customer(http.HandlerFunc(kycHandler.SubmitConsent)))
	mux.Handle("GET /api/v1/kyc/limits/daily", protected(http.HandlerFunc(kycHandler.GetDailyLimits)))

	// Admin KYC Review Queue - requires compliance permissions
	kycReviewRead := httputil.Chain(protected, httputil.RequirePermission(permChecker, "compliance", "read"))
	kycReviewWrite := httputil.Chain(protected, httputil.RequirePermission(permChecker, "compliance", "write"))

	mux.Handle("GET /api/v1/kyc/review-queue", kycReviewRead(http.HandlerFunc(kycHandler.GetKYCReviewQueue)))
	mux.Handle("GET /api/v1/kyc/review-queue/{id}", kycReviewRead(http.HandlerFunc(kycHandler.GetKYCReview)))
	mux.Handle("POST /api/v1/kyc/review-queue/{id}/assign", kycReviewWrite(http.HandlerFunc(kycHandler.AssignKYCReview)))
	mux.Handle("POST /api/v1/kyc/review-queue/{id}/approve", kycReviewWrite(http.HandlerFunc(kycHandler.ApproveKYC)))
	mux.Handle("POST /api/v1/kyc/review-queue/{id}/reject", kycReviewWrite(http.HandlerFunc(kycHandler.RejectKYC)))
}
