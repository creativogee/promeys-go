package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/schedule"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterScheduleRoutes registers schedule routes (customer and business separated).
func RegisterScheduleRoutes(mux *http.ServeMux, handler *schedule.Handler, protected httputil.Middleware) {
	customer := httputil.Chain(protected, httputil.RequireCustomer())
	business := httputil.Chain(protected, httputil.RequireBusiness())

	// --- Customer schedules ---
	mux.Handle("POST /api/v1/customers/schedules", customer(http.HandlerFunc(handler.CreateCustomerSchedule)))
	mux.Handle("GET /api/v1/customers/schedules", customer(http.HandlerFunc(handler.ListCustomerSchedules)))
	mux.Handle("GET /api/v1/customers/schedules/{id}", customer(http.HandlerFunc(handler.GetCustomerSchedule)))
	mux.Handle("PATCH /api/v1/customers/schedules/{id}", customer(http.HandlerFunc(handler.UpdateCustomerSchedule)))
	mux.Handle("POST /api/v1/customers/schedules/{id}/pause", customer(http.HandlerFunc(handler.PauseCustomerSchedule)))
	mux.Handle("POST /api/v1/customers/schedules/{id}/resume", customer(http.HandlerFunc(handler.ResumeCustomerSchedule)))
	mux.Handle("POST /api/v1/customers/schedules/{id}/cancel", customer(http.HandlerFunc(handler.CancelCustomerSchedule)))
	mux.Handle("GET /api/v1/customers/schedules/{id}/executions", customer(http.HandlerFunc(handler.ListCustomerScheduleExecutions)))

	// --- Business schedules ---
	mux.Handle("POST /api/v1/businesses/schedules", business(http.HandlerFunc(handler.CreateBusinessSchedule)))
	mux.Handle("GET /api/v1/businesses/schedules", business(http.HandlerFunc(handler.ListBusinessSchedules)))
	mux.Handle("GET /api/v1/businesses/schedules/{id}", business(http.HandlerFunc(handler.GetBusinessSchedule)))
	mux.Handle("PATCH /api/v1/businesses/schedules/{id}", business(http.HandlerFunc(handler.UpdateBusinessSchedule)))
	mux.Handle("POST /api/v1/businesses/schedules/{id}/pause", business(http.HandlerFunc(handler.PauseBusinessSchedule)))
	mux.Handle("POST /api/v1/businesses/schedules/{id}/resume", business(http.HandlerFunc(handler.ResumeBusinessSchedule)))
	mux.Handle("POST /api/v1/businesses/schedules/{id}/cancel", business(http.HandlerFunc(handler.CancelBusinessSchedule)))
	mux.Handle("GET /api/v1/businesses/schedules/{id}/executions", business(http.HandlerFunc(handler.ListBusinessScheduleExecutions)))
}
