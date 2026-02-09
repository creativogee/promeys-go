package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/plan"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterPlanRoutes registers all plan-related routes.
func RegisterPlanRoutes(
	mux *http.ServeMux,
	planHandler *plan.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Public endpoints
	mux.HandleFunc("GET /api/v1/plans", planHandler.ListActivePlans)
	mux.HandleFunc("GET /api/v1/plans/{code}", planHandler.GetPlanByCode)

	// Admin endpoints for plan management (CUD operations)
	// Note: GET /api/v1/plans handles listing - use ?status=all for admins to see inactive
	financeCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "finance", "create"))
	financeUpdate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "finance", "update"))
	financeDelete := httputil.Chain(protected, httputil.RequirePermission(permChecker, "finance", "delete"))

	mux.Handle("POST /api/v1/plans", financeCreate(http.HandlerFunc(planHandler.CreatePlan)))
	mux.Handle("PATCH /api/v1/plans/{id}", financeUpdate(http.HandlerFunc(planHandler.UpdatePlan)))
	mux.Handle("DELETE /api/v1/plans/{id}", financeDelete(http.HandlerFunc(planHandler.DeletePlan)))
}
