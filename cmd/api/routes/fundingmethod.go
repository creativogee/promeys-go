package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/fundingmethod"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterFundingMethodRoutes registers all funding method routes.
func RegisterFundingMethodRoutes(
	mux *http.ServeMux,
	handler *fundingmethod.Handler,
	protected httputil.Middleware,
) {
	customer := httputil.Chain(protected, httputil.RequireCustomer())
	business := httputil.Chain(protected, httputil.RequireBusiness())

	// --- Customer funding methods ---
	mux.Handle("POST /api/v1/customers/funding-methods", customer(http.HandlerFunc(handler.CreateCustomerFundingMethod)))
	mux.Handle("GET /api/v1/customers/funding-methods", customer(http.HandlerFunc(handler.ListCustomerFundingMethods)))
	mux.Handle("GET /api/v1/customers/funding-methods/{id}", customer(http.HandlerFunc(handler.GetCustomerFundingMethod)))
	mux.Handle("PATCH /api/v1/customers/funding-methods/{id}", customer(http.HandlerFunc(handler.UpdateCustomerFundingMethod)))
	mux.Handle("DELETE /api/v1/customers/funding-methods/{id}", customer(http.HandlerFunc(handler.DeleteCustomerFundingMethod)))
	mux.Handle("POST /api/v1/customers/funding-methods/{id}/default", customer(http.HandlerFunc(handler.SetCustomerDefaultFundingMethod)))

	// --- Business funding methods ---
	mux.Handle("POST /api/v1/businesses/funding-methods", business(http.HandlerFunc(handler.CreateBusinessFundingMethod)))
	mux.Handle("GET /api/v1/businesses/funding-methods", business(http.HandlerFunc(handler.ListBusinessFundingMethods)))
	mux.Handle("GET /api/v1/businesses/funding-methods/{id}", business(http.HandlerFunc(handler.GetBusinessFundingMethod)))
	mux.Handle("PATCH /api/v1/businesses/funding-methods/{id}", business(http.HandlerFunc(handler.UpdateBusinessFundingMethod)))
	mux.Handle("DELETE /api/v1/businesses/funding-methods/{id}", business(http.HandlerFunc(handler.DeleteBusinessFundingMethod)))
	mux.Handle("POST /api/v1/businesses/funding-methods/{id}/default", business(http.HandlerFunc(handler.SetBusinessDefaultFundingMethod)))
}
