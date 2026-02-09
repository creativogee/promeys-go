package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/inquiry"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterInquiryRoutes registers inquiry routes (shared: customers and businesses).
func RegisterInquiryRoutes(
	mux *http.ServeMux,
	h *inquiry.Handler,
	protected httputil.Middleware,
) {
	mux.Handle("POST /api/v1/inquiries", protected(http.HandlerFunc(h.Create)))
	mux.Handle("GET /api/v1/inquiries", protected(http.HandlerFunc(h.List)))
	mux.Handle("GET /api/v1/inquiries/{id}", protected(http.HandlerFunc(h.Get)))
	mux.Handle("PATCH /api/v1/inquiries/{id}", protected(http.HandlerFunc(h.Patch)))
}
