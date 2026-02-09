package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/ledger"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterLedgerRoutes registers ledger routes (admin only).
func RegisterLedgerRoutes(
	mux *http.ServeMux,
	handler *ledger.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Admin ledger routes (requires ledger:* permissions)
	ledgerGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "ledger", "get"))
	ledgerList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "ledger", "list"))

	mux.Handle("GET /api/v1/ledgers/gl", ledgerList(http.HandlerFunc(handler.ListGL)))
	mux.Handle("GET /api/v1/ledgers/gl/{code}", ledgerGet(http.HandlerFunc(handler.GetGLAccount)))
	mux.Handle("GET /api/v1/ledgers/trial-balance", ledgerGet(http.HandlerFunc(handler.GetTrialBalance)))
	mux.Handle("GET /api/v1/ledgers/balance-sheet", ledgerGet(http.HandlerFunc(handler.GetBalanceSheet)))
	mux.Handle("GET /api/v1/ledgers/income-statement", ledgerGet(http.HandlerFunc(handler.GetIncomeStatement)))
}
