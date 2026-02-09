package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/transaction"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterTransactionRoutes registers transaction routes.
func RegisterTransactionRoutes(mux *http.ServeMux, handler *transaction.Handler, protected httputil.Middleware, permChecker httputil.PermissionChecker) {
	customer := httputil.Chain(protected, httputil.RequireCustomer())
	business := httputil.Chain(protected, httputil.RequireBusiness())

	// --- Customer transactions ---
	mux.Handle("GET /api/v1/customers/transactions", customer(http.HandlerFunc(handler.ListCustomerTransactions)))
	mux.Handle("GET /api/v1/customers/transactions/{reference}", customer(http.HandlerFunc(handler.GetCustomerTransaction)))
	mux.Handle("GET /api/v1/customers/transactions/{reference}/history", customer(http.HandlerFunc(handler.GetTransactionHistory)))

	// --- Business transactions ---
	mux.Handle("GET /api/v1/businesses/transactions", business(http.HandlerFunc(handler.ListBusinessTransactions)))
	mux.Handle("GET /api/v1/businesses/transactions/{reference}", business(http.HandlerFunc(handler.GetBusinessTransaction)))
	mux.Handle("GET /api/v1/businesses/transactions/{reference}/history", business(http.HandlerFunc(handler.GetTransactionHistory)))

	// --- Admin/Shared transaction routes ---
	adminList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "transaction", "list"))
	
	// List all transactions (admin)
	mux.Handle("GET /api/v1/transactions", adminList(http.HandlerFunc(handler.ListAllTransactions)))
	
	// Get today's transaction count
	mux.Handle("GET /api/v1/transactions/today/count", adminList(http.HandlerFunc(handler.GetTodayTransactionCount)))
}
