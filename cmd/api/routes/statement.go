package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/statement"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterStatementRoutes registers statement routes (customer and business separated).
func RegisterStatementRoutes(mux *http.ServeMux, handler *statement.Handler, protected httputil.Middleware) {
	customer := httputil.Chain(protected, httputil.RequireCustomer())
	business := httputil.Chain(protected, httputil.RequireBusiness())

	// --- Customer statements ---
	mux.Handle("POST /api/v1/customers/statements", customer(http.HandlerFunc(handler.GenerateCustomerStatement)))
	mux.Handle("GET /api/v1/customers/statements", customer(http.HandlerFunc(handler.ListCustomerStatements)))
	mux.Handle("GET /api/v1/customers/statements/{id}", customer(http.HandlerFunc(handler.GetCustomerStatement)))
	mux.Handle("GET /api/v1/customers/statements/{id}/lines", customer(http.HandlerFunc(handler.GetCustomerStatementLines)))
	mux.Handle("GET /api/v1/customers/statements/{id}/detail", customer(http.HandlerFunc(handler.GetCustomerStatementDetail)))

	// --- Business statements ---
	mux.Handle("POST /api/v1/businesses/statements", business(http.HandlerFunc(handler.GenerateBusinessStatement)))
	mux.Handle("GET /api/v1/businesses/statements", business(http.HandlerFunc(handler.ListBusinessStatements)))
	mux.Handle("GET /api/v1/businesses/statements/{id}", business(http.HandlerFunc(handler.GetBusinessStatement)))
	mux.Handle("GET /api/v1/businesses/statements/{id}/lines", business(http.HandlerFunc(handler.GetBusinessStatementLines)))
	mux.Handle("GET /api/v1/businesses/statements/{id}/detail", business(http.HandlerFunc(handler.GetBusinessStatementDetail)))
}
