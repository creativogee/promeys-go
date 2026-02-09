package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/points"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterPointsRoutes registers points routes (customer, business, and admin).
func RegisterPointsRoutes(
	mux *http.ServeMux,
	handler *points.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	customer := httputil.Chain(protected, httputil.RequireCustomer())
	business := httputil.Chain(protected, httputil.RequireBusiness())

	// --- Customer points ---
	mux.Handle("GET /api/v1/customers/points/balance", customer(http.HandlerFunc(handler.GetCustomerBalance)))
	mux.Handle("GET /api/v1/customers/points/transactions", customer(http.HandlerFunc(handler.ListCustomerTransactions)))
	mux.Handle("POST /api/v1/customers/points/redeem", customer(http.HandlerFunc(handler.RedeemCustomerPoints)))

	// --- Business points ---
	mux.Handle("GET /api/v1/businesses/points/balance", business(http.HandlerFunc(handler.GetBusinessBalance)))
	mux.Handle("GET /api/v1/businesses/points/transactions", business(http.HandlerFunc(handler.ListBusinessTransactions)))
	mux.Handle("POST /api/v1/businesses/points/redeem", business(http.HandlerFunc(handler.RedeemBusinessPoints)))

	// --- Admin points (requires points:* permissions) ---
	pointsCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "points", "create"))
	pointsList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "points", "list"))
	pointsGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "points", "get"))
	pointsUpdate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "points", "update"))

	mux.Handle("POST /api/v1/points/adjust", pointsUpdate(http.HandlerFunc(handler.AdjustPoints)))
	mux.Handle("POST /api/v1/points/rules", pointsCreate(http.HandlerFunc(handler.CreateRule)))
	mux.Handle("GET /api/v1/points/rules", pointsList(http.HandlerFunc(handler.ListRules)))
	mux.Handle("GET /api/v1/points/rules/{id}", pointsGet(http.HandlerFunc(handler.GetRule)))
	mux.Handle("PATCH /api/v1/points/rules/{id}", pointsUpdate(http.HandlerFunc(handler.UpdateRule)))
}
