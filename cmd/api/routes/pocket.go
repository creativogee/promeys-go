package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/pocket"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterPocketRoutes registers pocket routes (customer only).
func RegisterPocketRoutes(mux *http.ServeMux, handler *pocket.Handler, protected httputil.Middleware) {
	customer := httputil.Chain(protected, httputil.RequireCustomer())

	mux.Handle("POST /api/v1/customers/pockets", customer(http.HandlerFunc(handler.Create)))
	mux.Handle("GET /api/v1/customers/pockets", customer(http.HandlerFunc(handler.List)))
	mux.Handle("GET /api/v1/customers/pockets/{id}", customer(http.HandlerFunc(handler.Get)))
	mux.Handle("PATCH /api/v1/customers/pockets/{id}", customer(http.HandlerFunc(handler.Update)))
	mux.Handle("GET /api/v1/customers/pockets/{id}/balance", customer(http.HandlerFunc(handler.GetBalance)))
	mux.Handle("POST /api/v1/customers/pockets/{id}/fund", customer(http.HandlerFunc(handler.Fund)))
	mux.Handle("POST /api/v1/customers/pockets/{id}/withdraw", customer(http.HandlerFunc(handler.Withdraw)))
	mux.Handle("POST /api/v1/customers/pockets/{id}/close", customer(http.HandlerFunc(handler.Close)))
	mux.Handle("DELETE /api/v1/customers/pockets/{id}", customer(http.HandlerFunc(handler.Delete)))
	mux.Handle("GET /api/v1/customers/pockets/{id}/ledger", customer(http.HandlerFunc(handler.GetLedger)))
}
