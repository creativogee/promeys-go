package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/funding"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterFundingRoutes registers funding routes.
func RegisterFundingRoutes(mux *http.ServeMux, handler *funding.Handler, protected httputil.Middleware) {
	customerInitiate := httputil.Chain(protected, httputil.RequireCustomer(), httputil.RequireIdempotencyKey())
	businessInitiate := httputil.Chain(protected, httputil.RequireBusiness(), httputil.RequireIdempotencyKey())
	customerFunding := httputil.Chain(protected, httputil.RequireCustomer())
	businessFunding := httputil.Chain(protected, httputil.RequireBusiness())

	// --- Customer funding ---
	mux.Handle("POST /api/v1/customers/funding/initiate", customerInitiate(http.HandlerFunc(handler.InitiateCustomerFunding)))
	mux.Handle("GET /api/v1/customers/funding/{reference}", customerFunding(http.HandlerFunc(handler.GetCustomerFundingDetails)))
	mux.Handle("GET /api/v1/customers/funding/{reference}/status", customerFunding(http.HandlerFunc(handler.GetCustomerFundingStatus)))

	// --- Business funding ---
	mux.Handle("POST /api/v1/businesses/funding/initiate", businessInitiate(http.HandlerFunc(handler.InitiateBusinessFunding)))
	mux.Handle("GET /api/v1/businesses/funding/{reference}", businessFunding(http.HandlerFunc(handler.GetBusinessFundingDetails)))
	mux.Handle("GET /api/v1/businesses/funding/{reference}/status", businessFunding(http.HandlerFunc(handler.GetBusinessFundingStatus)))

	// --- Settle funding (webhook or internal) ---
	// Does not require Idempotency-Key to allow webhook callbacks from payment providers
	mux.Handle("POST /api/v1/funding/{reference}/settle", protected(http.HandlerFunc(handler.SettleFunding)))

	// NOTE: Funding methods are registered in fundingmethod.go

	// --- SSE Streaming endpoints ---
	mux.Handle("GET /api/v1/customers/funding/{reference}/stream", customerFunding(http.HandlerFunc(handler.StreamCustomerFundingStatus)))
	mux.Handle("GET /api/v1/businesses/funding/{reference}/stream", businessFunding(http.HandlerFunc(handler.StreamBusinessFundingStatus)))
}
