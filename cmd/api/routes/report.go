package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/report"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterReportRoutes registers report-related routes.
func RegisterReportRoutes(
	mux *http.ServeMux,
	reportHandler *report.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// All report endpoints require admin with finance permissions
	financeGet := httputil.Chain(protected,
		httputil.RequirePermission(permChecker, "finance", "get"))
	financeCreate := httputil.Chain(protected,
		httputil.RequirePermission(permChecker, "finance", "create"))

	// Generate report
	mux.Handle("POST /api/v1/reports",
		financeCreate(http.HandlerFunc(reportHandler.GenerateReport)))

	// List/Get reports
	mux.Handle("GET /api/v1/reports",
		financeGet(http.HandlerFunc(reportHandler.ListReports)))
	mux.Handle("GET /api/v1/reports/{id}",
		financeGet(http.HandlerFunc(reportHandler.GetReport)))
	// Use /lookup/ to avoid conflict with /{id} pattern
	mux.Handle("GET /api/v1/reports/lookup/reference/{reference}",
		financeGet(http.HandlerFunc(reportHandler.GetReportByReference)))

	// Direct report queries
	mux.Handle("GET /api/v1/reports/trial-balance",
		financeGet(http.HandlerFunc(reportHandler.GetTrialBalance)))
	mux.Handle("GET /api/v1/reports/balance-sheet",
		financeGet(http.HandlerFunc(reportHandler.GetBalanceSheet)))
	mux.Handle("GET /api/v1/reports/income-statement",
		financeGet(http.HandlerFunc(reportHandler.GetIncomeStatement)))
	mux.Handle("GET /api/v1/reports/transaction-volume",
		financeGet(http.HandlerFunc(reportHandler.GetTransactionVolume)))
}
