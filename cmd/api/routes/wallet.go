package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/wallet"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterWalletRoutes registers wallet routes.
func RegisterWalletRoutes(mux *http.ServeMux, handler *wallet.Handler, protected httputil.Middleware, permChecker httputil.PermissionChecker) {
	customer := httputil.Chain(protected, httputil.RequireCustomer())
	business := httputil.Chain(protected, httputil.RequireBusiness())

	// --- Customer wallets ---
	mux.Handle("GET /api/v1/customers/wallets", customer(http.HandlerFunc(handler.GetCustomerWallets)))
	mux.Handle("GET /api/v1/customers/wallets/balance", customer(http.HandlerFunc(handler.GetCustomerBalance)))
	mux.Handle("GET /api/v1/customers/wallets/{currency}", customer(http.HandlerFunc(handler.GetCustomerWallet)))
	mux.Handle("GET /api/v1/customers/wallets/{currency}/ledger", customer(http.HandlerFunc(handler.GetCustomerLedger)))

	// --- Business wallets ---
	mux.Handle("GET /api/v1/businesses/wallets", business(http.HandlerFunc(handler.GetBusinessWallets)))
	mux.Handle("GET /api/v1/businesses/wallets/balance", business(http.HandlerFunc(handler.GetBusinessBalance)))
	mux.Handle("GET /api/v1/businesses/wallets/{currency}", business(http.HandlerFunc(handler.GetBusinessWallet)))
	mux.Handle("GET /api/v1/businesses/wallets/{currency}/ledger", business(http.HandlerFunc(handler.GetBusinessLedger)))

	// --- Admin wallet management (freeze/unfreeze) ---
	walletAdmin := httputil.Chain(protected, httputil.RequirePermission(permChecker, "wallet", "admin"))

	mux.Handle("POST /api/v1/customers/wallets/{currency}/freeze", walletAdmin(http.HandlerFunc(handler.FreezeCustomerWallet)))
	mux.Handle("POST /api/v1/customers/wallets/{currency}/unfreeze", walletAdmin(http.HandlerFunc(handler.UnfreezeCustomerWallet)))
	mux.Handle("POST /api/v1/businesses/wallets/{currency}/freeze", walletAdmin(http.HandlerFunc(handler.FreezeBusinessWallet)))
	mux.Handle("POST /api/v1/businesses/wallets/{currency}/unfreeze", walletAdmin(http.HandlerFunc(handler.UnfreezeBusinessWallet)))

	// --- Admin ledger entries feed ---
	walletList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "wallet", "list"))
	mux.Handle("GET /api/v1/admin/ledger-entries", walletList(http.HandlerFunc(handler.ListAllLedgerEntries)))

	// --- Admin wallet catalog ---
	mux.Handle("GET /api/v1/admin/wallets", walletList(http.HandlerFunc(handler.ListAllWallets)))
	mux.Handle("GET /api/v1/admin/wallets/{id}", walletList(http.HandlerFunc(handler.GetWalletByID)))
	mux.Handle("GET /api/v1/admin/wallets/{id}/transactions", walletList(http.HandlerFunc(handler.GetWalletTransactions)))
}
