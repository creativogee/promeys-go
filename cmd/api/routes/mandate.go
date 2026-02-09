package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/mandate"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterMandateRoutes registers mandate routes.
func RegisterMandateRoutes(
	mux *http.ServeMux,
	handler *mandate.Handler,
	protected httputil.Middleware,
) {
	customerAuth := httputil.Chain(protected, httputil.RequireCustomer())
	businessAuth := httputil.Chain(protected, httputil.RequireBusiness())

	// --- Customer mandates ---
	mux.Handle("POST /api/v1/customers/mandates", customerAuth(http.HandlerFunc(handler.CreateCustomerMandate)))
	mux.Handle("GET /api/v1/customers/mandates", customerAuth(http.HandlerFunc(handler.ListCustomerMandates)))
	mux.Handle("GET /api/v1/customers/mandates/{id}", customerAuth(http.HandlerFunc(handler.GetCustomerMandate)))
	mux.Handle("DELETE /api/v1/customers/mandates/{id}", customerAuth(http.HandlerFunc(handler.CancelCustomerMandate)))

	// --- Business mandates ---
	mux.Handle("POST /api/v1/businesses/mandates", businessAuth(http.HandlerFunc(handler.CreateBusinessMandate)))
	mux.Handle("GET /api/v1/businesses/mandates", businessAuth(http.HandlerFunc(handler.ListBusinessMandates)))
	mux.Handle("GET /api/v1/businesses/mandates/{id}", businessAuth(http.HandlerFunc(handler.GetBusinessMandate)))
	mux.Handle("DELETE /api/v1/businesses/mandates/{id}", businessAuth(http.HandlerFunc(handler.CancelBusinessMandate)))
}
