package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/subscription"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterSubscriptionRoutes registers subscription-related routes.
func RegisterSubscriptionRoutes(
	mux *http.ServeMux,
	subscriptionHandler *subscription.Handler,
	protected httputil.Middleware,
) {
	// Business-only middleware
	business := httputil.Chain(protected, httputil.RequireBusiness())

	// Subscriptions (business only)
	mux.Handle("POST /api/v1/businesses/subscriptions", business(http.HandlerFunc(subscriptionHandler.Subscribe)))
	mux.Handle("GET /api/v1/businesses/subscriptions", business(http.HandlerFunc(subscriptionHandler.ListSubscriptions)))
	mux.Handle("GET /api/v1/businesses/subscriptions/{id}", business(http.HandlerFunc(subscriptionHandler.GetSubscription)))
	mux.Handle("PATCH /api/v1/businesses/subscriptions/{id}", business(http.HandlerFunc(subscriptionHandler.UpdateSubscription)))
	mux.Handle("DELETE /api/v1/businesses/subscriptions/{id}", business(http.HandlerFunc(subscriptionHandler.CancelSubscription)))
	mux.Handle("GET /api/v1/businesses/subscriptions/{id}/estimate", business(http.HandlerFunc(subscriptionHandler.GetInvoiceEstimate)))

	// Invoices (business only)
	mux.Handle("GET /api/v1/businesses/invoices/upcoming", business(http.HandlerFunc(subscriptionHandler.GetUpcomingInvoice)))
	mux.Handle("GET /api/v1/businesses/invoices", business(http.HandlerFunc(subscriptionHandler.ListInvoices)))
	mux.Handle("GET /api/v1/businesses/invoices/{id}", business(http.HandlerFunc(subscriptionHandler.GetInvoice)))
}
