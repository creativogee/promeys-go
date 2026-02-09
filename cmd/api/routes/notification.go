package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/notification"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterNotificationRoutes registers notification routes.
func RegisterNotificationRoutes(
	mux *http.ServeMux,
	notificationHandler *notification.Handler,
	protected httputil.Middleware,
) {
	mux.Handle("GET /api/v1/notifications",
		protected(http.HandlerFunc(notificationHandler.ListNotifications)))

	mux.Handle("GET /api/v1/notifications/{id}",
		protected(http.HandlerFunc(notificationHandler.GetNotification)))

	mux.Handle("PUT /api/v1/notifications/{id}",
		protected(http.HandlerFunc(notificationHandler.UpdateNotification)))

	mux.Handle("GET /api/v1/notifications/stream",
		protected(http.HandlerFunc(notificationHandler.StreamNotifications)))

	// Push token routes
	mux.Handle("POST /api/v1/push-tokens",
		protected(http.HandlerFunc(notificationHandler.RegisterPushToken)))

	mux.Handle("DELETE /api/v1/push-tokens",
		protected(http.HandlerFunc(notificationHandler.UnregisterPushToken)))

	mux.Handle("GET /api/v1/push-tokens",
		protected(http.HandlerFunc(notificationHandler.ListPushTokens)))
}
