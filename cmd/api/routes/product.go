package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/product"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterProductRoutes registers product routes.
func RegisterProductRoutes(
	mux *http.ServeMux,
	handler *product.Handler,
	protected httputil.Middleware,
) {
	business := httputil.Chain(protected, httputil.RequireBusiness())
	customer := httputil.Chain(protected, httputil.RequireCustomer())

	mux.Handle("GET /api/v1/customers/products", customer(http.HandlerFunc(handler.ListProductsForCustomer)))

	mux.Handle("POST /api/v1/products", business(http.HandlerFunc(handler.CreateProduct)))
	mux.Handle("GET /api/v1/products", business(http.HandlerFunc(handler.ListProducts)))
	mux.Handle("GET /api/v1/products/{id}", business(http.HandlerFunc(handler.GetProduct)))
	mux.Handle("PATCH /api/v1/products/{id}", business(http.HandlerFunc(handler.UpdateProduct)))
	mux.Handle("DELETE /api/v1/products/{id}", business(http.HandlerFunc(handler.DeleteProduct)))
	mux.Handle("POST /api/v1/products/{id}/restock", business(http.HandlerFunc(handler.RestockProduct)))
	mux.Handle("POST /api/v1/products/{id}/adjust", business(http.HandlerFunc(handler.AdjustProductQuantity)))
	mux.Handle("GET /api/v1/products/{id}/movements", business(http.HandlerFunc(handler.ListProductMovements)))
}
