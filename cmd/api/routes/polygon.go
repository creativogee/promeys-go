package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/polygon"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterPolygonRoutes registers polygon routes.
func RegisterPolygonRoutes(
	mux *http.ServeMux,
	handler *polygon.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	business := httputil.Chain(protected, httputil.RequireBusiness())

	// --- Business routes (polygon management) ---
	mux.Handle("POST /api/v1/polygons", business(http.HandlerFunc(handler.CreatePolygon)))
	mux.Handle("GET /api/v1/polygons/me", business(http.HandlerFunc(handler.GetMyPolygon)))
	mux.Handle("GET /api/v1/polygons", business(http.HandlerFunc(handler.ListPolygons)))
	mux.Handle("GET /api/v1/polygons/{id}", business(http.HandlerFunc(handler.GetPolygon)))
	mux.Handle("PATCH /api/v1/polygons/{id}", business(http.HandlerFunc(handler.UpdatePolygon)))
	mux.Handle("DELETE /api/v1/polygons/{id}", business(http.HandlerFunc(handler.DeletePolygon)))
	mux.Handle("POST /api/v1/polygons/verifications", business(http.HandlerFunc(handler.RequestVerification)))
	polygonVerificationsList := httputil.Chain(protected, httputil.RequireBusinessOrPermission(permChecker, "polygon", "list"))
	mux.Handle("GET /api/v1/polygons/verifications", polygonVerificationsList(http.HandlerFunc(handler.ListVerifications)))

	// --- Admin routes (approvals, verification management, pricing) ---
	polygonList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "polygon", "list"))
	polygonGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "polygon", "get"))
	polygonCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "polygon", "create"))
	polygonUpdate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "polygon", "update"))
	polygonDelete := httputil.Chain(protected, httputil.RequirePermission(permChecker, "polygon", "delete"))

	// Approval management
	mux.Handle("GET /api/v1/polygons/approvals", polygonList(http.HandlerFunc(handler.ListApprovals)))
	mux.Handle("GET /api/v1/polygons/approvals/{id}", polygonGet(http.HandlerFunc(handler.GetApproval)))
	mux.Handle("POST /api/v1/polygons/approvals/{id}/process", polygonUpdate(http.HandlerFunc(handler.ProcessApproval)))

	// Verification management (assign, submit remain admin-only)
	mux.Handle("POST /api/v1/polygons/verifications/{id}/assign", polygonUpdate(http.HandlerFunc(handler.AssignVerificationAgent)))
	mux.Handle("POST /api/v1/polygons/verifications/{id}/submit", polygonUpdate(http.HandlerFunc(handler.SubmitVerification)))

	// Pricing configuration
	mux.Handle("POST /api/v1/polygons/pricing", polygonCreate(http.HandlerFunc(handler.CreatePricingConfig)))
	mux.Handle("GET /api/v1/polygons/pricing", polygonList(http.HandlerFunc(handler.ListPricingConfigs)))
	mux.Handle("GET /api/v1/polygons/pricing/{id}", polygonGet(http.HandlerFunc(handler.GetPricingConfig)))
	mux.Handle("PATCH /api/v1/polygons/pricing/{id}", polygonUpdate(http.HandlerFunc(handler.UpdatePricingConfig)))
	mux.Handle("DELETE /api/v1/polygons/pricing/{id}", polygonDelete(http.HandlerFunc(handler.DeactivatePricingConfig)))
}
