package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/compliance"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterComplianceRoutes registers compliance and risk routes.
func RegisterComplianceRoutes(
	mux *http.ServeMux,
	handler *compliance.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// AML routes - requires compliance:read permission
	amlRead := httputil.Chain(protected, httputil.RequirePermission(permChecker, "compliance", "read"))
	amlWrite := httputil.Chain(protected, httputil.RequirePermission(permChecker, "compliance", "write"))

	mux.Handle("GET /api/v1/aml/alerts", amlRead(http.HandlerFunc(handler.ListAMLAlerts)))
	mux.Handle("GET /api/v1/aml/alerts/{id}", amlRead(http.HandlerFunc(handler.GetAMLAlert)))
	mux.Handle("POST /api/v1/aml/alerts/{id}/assign", amlWrite(http.HandlerFunc(handler.AssignAMLAlert)))
	mux.Handle("POST /api/v1/aml/alerts/{id}/resolve", amlWrite(http.HandlerFunc(handler.ResolveAMLAlert)))

	// Sanctions routes - requires compliance:read permission
	sanctionsRead := httputil.Chain(protected, httputil.RequirePermission(permChecker, "compliance", "read"))
	sanctionsWrite := httputil.Chain(protected, httputil.RequirePermission(permChecker, "compliance", "write"))

	mux.Handle("GET /api/v1/compliance/sanctions-hits", sanctionsRead(http.HandlerFunc(handler.ListSanctionsHits)))
	mux.Handle("GET /api/v1/compliance/sanctions-hits/{id}", sanctionsRead(http.HandlerFunc(handler.GetSanctionsHit)))
	mux.Handle("POST /api/v1/compliance/sanctions-hits/{id}/clear", sanctionsWrite(http.HandlerFunc(handler.ClearSanctionsHit)))

	// Fraud alert routes - requires risk:read permission
	fraudRead := httputil.Chain(protected, httputil.RequirePermission(permChecker, "risk", "read"))
	fraudWrite := httputil.Chain(protected, httputil.RequirePermission(permChecker, "risk", "write"))

	mux.Handle("GET /api/v1/risk/fraud-queue", fraudRead(http.HandlerFunc(handler.ListFraudAlerts)))
	mux.Handle("GET /api/v1/risk/fraud-queue/{id}", fraudRead(http.HandlerFunc(handler.GetFraudAlert)))
	mux.Handle("POST /api/v1/risk/fraud-queue/{id}/assign", fraudWrite(http.HandlerFunc(handler.AssignFraudAlert)))
	mux.Handle("POST /api/v1/risk/fraud-queue/{id}/resolve", fraudWrite(http.HandlerFunc(handler.ResolveFraudAlert)))

	// Compliance stats - requires compliance:read permission
	mux.Handle("GET /api/v1/compliance/stats", amlRead(http.HandlerFunc(handler.GetComplianceStats)))

	// Escalate endpoints
	mux.Handle("POST /api/v1/aml/alerts/{id}/escalate", amlWrite(http.HandlerFunc(handler.EscalateAMLAlert)))
	mux.Handle("POST /api/v1/compliance/sanctions-hits/{id}/escalate", sanctionsWrite(http.HandlerFunc(handler.EscalateSanctionsHit)))

	// AML rules
	mux.Handle("GET /api/v1/aml/rules", amlRead(http.HandlerFunc(handler.ListAMLRules)))

	// PEP matches
	mux.Handle("GET /api/v1/compliance/pep-matches", amlRead(http.HandlerFunc(handler.ListPEPMatches)))

	// Compliance cases - requires compliance:read and compliance:write permissions
	mux.Handle("GET /api/v1/compliance/cases", amlRead(http.HandlerFunc(handler.ListComplianceCases)))
	mux.Handle("POST /api/v1/compliance/cases", amlWrite(http.HandlerFunc(handler.CreateComplianceCase)))
	mux.Handle("GET /api/v1/compliance/cases/{id}", amlRead(http.HandlerFunc(handler.GetComplianceCase)))
	mux.Handle("PATCH /api/v1/compliance/cases/{id}", amlWrite(http.HandlerFunc(handler.UpdateComplianceCase)))

	// STR records - requires compliance:read and compliance:write permissions
	mux.Handle("GET /api/v1/compliance/strs", amlRead(http.HandlerFunc(handler.ListSTRRecords)))
	mux.Handle("POST /api/v1/compliance/strs", amlWrite(http.HandlerFunc(handler.CreateSTRRecord)))
	mux.Handle("GET /api/v1/compliance/strs/{id}", amlRead(http.HandlerFunc(handler.GetSTRRecord)))
	mux.Handle("POST /api/v1/compliance/strs/{id}/submit", amlWrite(http.HandlerFunc(handler.SubmitSTR)))
	mux.Handle("POST /api/v1/compliance/strs/{id}/close", amlWrite(http.HandlerFunc(handler.CloseSTR)))
}
