package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/exchange"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterExchangeRoutes registers exchange rate routes.
func RegisterExchangeRoutes(
	mux *http.ServeMux,
	handler *exchange.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Admin routes (requires exchange:* permissions)
	exchangeCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "exchange", "create"))
	exchangeList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "exchange", "list"))
	exchangeGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "exchange", "get"))
	exchangeUpdate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "exchange", "update"))
	exchangeDelete := httputil.Chain(protected, httputil.RequirePermission(permChecker, "exchange", "delete"))

	mux.Handle("POST /api/v1/exchange-rates", exchangeCreate(http.HandlerFunc(handler.Create)))
	mux.Handle("GET /api/v1/exchange-rates", exchangeList(http.HandlerFunc(handler.List)))
	mux.Handle("GET /api/v1/exchange-rates/{id}", exchangeGet(http.HandlerFunc(handler.GetByID)))
	mux.Handle("PATCH /api/v1/exchange-rates/{id}", exchangeUpdate(http.HandlerFunc(handler.Update)))
	mux.Handle("DELETE /api/v1/exchange-rates/{id}", exchangeDelete(http.HandlerFunc(handler.Delete)))

	// Shared routes (authenticated users can get latest rate)
	mux.Handle("GET /api/v1/exchange-rates/latest", protected(http.HandlerFunc(handler.GetLatestRate)))
}
