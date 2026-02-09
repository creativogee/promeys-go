package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/customer"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterCustomerRoutes registers customer routes.
func RegisterCustomerRoutes(
	mux *http.ServeMux,
	handler *customer.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	customer := httputil.Chain(protected, httputil.RequireCustomer())
	customerGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "customer", "get"))
	customerList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "customer", "list"))

	// --- Public ---
	mux.HandleFunc("POST /api/v1/customers/register", handler.Register)

	// --- Customer profile (requires customer auth) ---
	mux.Handle("GET /api/v1/customers/me", customer(http.HandlerFunc(handler.GetMe)))
	mux.Handle("PATCH /api/v1/customers/me", customer(http.HandlerFunc(handler.UpdateMe)))

	// --- Admin (requires customer:* permissions) ---
	mux.Handle("GET /api/v1/customers/{id}", customerGet(http.HandlerFunc(handler.GetByID)))
	mux.Handle("GET /api/v1/customers", customerList(http.HandlerFunc(handler.List)))

	// --- Admin customer subresources (use /admin/customers to avoid route conflicts) ---
	mux.Handle("GET /api/v1/admin/customers/{id}/wallets", customerGet(http.HandlerFunc(handler.GetCustomerWallets)))
	mux.Handle("GET /api/v1/admin/customers/{id}/activities", customerGet(http.HandlerFunc(handler.GetCustomerActivities)))
	mux.Handle("GET /api/v1/admin/customers/{id}/transactions", customerGet(http.HandlerFunc(handler.GetCustomerTransactions)))
	mux.Handle("GET /api/v1/admin/customers/{id}/360", customerGet(http.HandlerFunc(handler.GetCustomer360)))

	// --- KYC endpoints ---
	mux.Handle("GET /api/v1/admin/customers/{id}/kyc", customerGet(http.HandlerFunc(handler.GetKYCStatus)))
	mux.Handle("GET /api/v1/kyc/pending", customerList(http.HandlerFunc(handler.GetKYCPendingSummary)))
	mux.Handle("POST /api/v1/kyc/request-documents", customerGet(http.HandlerFunc(handler.RequestDocuments)))
}
