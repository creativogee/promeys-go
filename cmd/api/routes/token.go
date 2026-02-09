package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/token"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterTokenRoutes registers token-related routes.
func RegisterTokenRoutes(
	mux *http.ServeMux,
	handler *token.Handler,
	auth httputil.Middleware,
) {
	customer := httputil.Chain(auth, httputil.RequireCustomer())

	// --- Token generation (customer only) ---
	mux.Handle("POST /api/v1/tokens", customer(http.HandlerFunc(handler.GenerateToken)))

	// --- Token operations (authenticated) ---
	mux.Handle("POST /api/v1/tokens/redeem", auth(http.HandlerFunc(handler.RedeemToken)))
	mux.Handle("GET /api/v1/search/tokens", auth(http.HandlerFunc(handler.SearchToken)))

	// --- Token CRUD ---
	mux.Handle("GET /api/v1/tokens", auth(http.HandlerFunc(handler.ListTokens)))
	mux.Handle("GET /api/v1/tokens/{id}", auth(http.HandlerFunc(handler.GetToken)))
	mux.Handle("DELETE /api/v1/tokens/{id}", auth(http.HandlerFunc(handler.CancelToken)))
	mux.Handle("GET /api/v1/tokens/{id}/requests", auth(http.HandlerFunc(handler.ListRequests)))
	mux.Handle("GET /api/v1/tokens/{id}/history", auth(http.HandlerFunc(handler.GetHistory)))

	// --- Token requests ---
	mux.Handle("POST /api/v1/token-requests/{id}/action", auth(http.HandlerFunc(handler.ActionRequest)))
	mux.Handle("GET /api/v1/token-requests/{id}", auth(http.HandlerFunc(handler.GetRequest)))

	// --- SSE Streaming endpoints ---
	mux.Handle("GET /api/v1/tokens/{id}/stream", auth(http.HandlerFunc(handler.StreamTokenStatus)))
	mux.Handle("GET /api/v1/tokens/stream", auth(http.HandlerFunc(handler.StreamTokenStatus))) // For streaming by code query param
}
