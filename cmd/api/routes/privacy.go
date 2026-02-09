package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/privacy"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterPrivacyRoutes registers NDPR/privacy routes.
func RegisterPrivacyRoutes(
	mux *http.ServeMux,
	handler *privacy.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// DSR routes - requires privacy:read permission
	dsrRead := httputil.Chain(protected, httputil.RequirePermission(permChecker, "privacy", "read"))
	dsrWrite := httputil.Chain(protected, httputil.RequirePermission(permChecker, "privacy", "write"))

	mux.Handle("GET /api/v1/privacy/dsr", dsrRead(http.HandlerFunc(handler.ListDSRRequests)))
	mux.Handle("GET /api/v1/privacy/dsr/{id}", dsrRead(http.HandlerFunc(handler.GetDSRRequest)))
	mux.Handle("POST /api/v1/privacy/dsr", dsrWrite(http.HandlerFunc(handler.CreateDSR)))
	mux.Handle("POST /api/v1/privacy/dsr/{id}/assign", dsrWrite(http.HandlerFunc(handler.AssignDSR)))
	mux.Handle("POST /api/v1/privacy/dsr/{id}/fulfill", dsrWrite(http.HandlerFunc(handler.FulfillDSR)))

	// Privacy dashboard stats
	mux.Handle("GET /api/v1/privacy/stats", dsrRead(http.HandlerFunc(handler.GetDashboardStats)))

	// Consent routes - requires privacy:read/write
	mux.Handle("GET /api/v1/privacy/consents/{customer_id}", dsrRead(http.HandlerFunc(handler.ListConsents)))
	mux.Handle("POST /api/v1/privacy/consents/{customer_id}/{consent_type}", dsrWrite(http.HandlerFunc(handler.UpdateConsent)))

	// Data breach routes - requires privacy:read/write
	mux.Handle("GET /api/v1/privacy/data-breaches", dsrRead(http.HandlerFunc(handler.ListDataBreaches)))
	mux.Handle("GET /api/v1/privacy/data-breaches/{id}", dsrRead(http.HandlerFunc(handler.GetDataBreach)))
	mux.Handle("POST /api/v1/privacy/data-breaches", dsrWrite(http.HandlerFunc(handler.CreateDataBreach)))
	mux.Handle("POST /api/v1/privacy/data-breaches/{id}/report-ndpc", dsrWrite(http.HandlerFunc(handler.ReportToNDPC)))
	mux.Handle("POST /api/v1/privacy/data-breaches/{id}/report-customers", dsrWrite(http.HandlerFunc(handler.ReportToCustomers)))

	// Published privacy policy pointer (env + object storage), read-only
	mux.Handle("GET /api/v1/privacy/privacy-policy", dsrRead(http.HandlerFunc(handler.GetPublishedPrivacyPolicy)))
}
