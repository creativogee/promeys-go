package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/risk"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterRiskRoutes registers risk management routes.
func RegisterRiskRoutes(
	mux *http.ServeMux,
	handler *risk.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Risk limits - requires risk:read and risk:write permissions
	riskRead := httputil.Chain(protected, httputil.RequirePermission(permChecker, "risk", "read"))
	riskWrite := httputil.Chain(protected, httputil.RequirePermission(permChecker, "risk", "write"))

	// List and create risk limits
	mux.Handle("GET /api/v1/risk/limits", riskRead(http.HandlerFunc(handler.ListRiskLimits)))
	mux.Handle("POST /api/v1/risk/limits", riskWrite(http.HandlerFunc(handler.CreateRiskLimit)))

	// Individual risk limit operations
	mux.Handle("GET /api/v1/risk/limits/{id}", riskRead(http.HandlerFunc(handler.GetRiskLimit)))
	mux.Handle("PATCH /api/v1/risk/limits/{id}", riskWrite(http.HandlerFunc(handler.UpdateRiskLimit)))
	mux.Handle("DELETE /api/v1/risk/limits/{id}", riskWrite(http.HandlerFunc(handler.DeleteRiskLimit)))

	// Customer risk assessment
	mux.Handle("GET /api/v1/risk/customer/{id}/assessment", riskRead(http.HandlerFunc(handler.GetCustomerRiskAssessment)))
}
