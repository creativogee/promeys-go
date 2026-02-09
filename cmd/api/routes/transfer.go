package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/transfer"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterTransferRoutes registers transfer routes.
func RegisterTransferRoutes(mux *http.ServeMux, handler *transfer.Handler, protected httputil.Middleware) {
	transferCreate := httputil.Chain(protected, httputil.RequireIdempotencyKey())

	mux.Handle("POST /api/v1/transfers", transferCreate(http.HandlerFunc(handler.CreateTransfer)))
	// Account lookup - Nigerian banking flow: confirm recipient before transfer. Promeys (001) internal; external via NIBSS (TODO: cache).
	mux.Handle("POST /api/v1/accounts/lookup", protected(http.HandlerFunc(handler.LookupAccount)))
}
