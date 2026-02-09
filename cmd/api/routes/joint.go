package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/operations/joint"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterJointRoutes registers all joint account linking routes.
func RegisterJointRoutes(
	mux *http.ServeMux,
	jointHandler *joint.Handler,
	protected httputil.Middleware,
) {
	// Business-only middleware
	business := httputil.Chain(protected, httputil.RequireBusiness())

	// Generate joint (business only)
	mux.Handle("POST /api/v1/joints", business(http.HandlerFunc(jointHandler.GenerateJoint)))

	// Use joint (authenticated)
	mux.Handle("POST /api/v1/joints/use", protected(http.HandlerFunc(jointHandler.UseJoint)))

	// Get active joint (business only)
	mux.Handle("GET /api/v1/joints/active", business(http.HandlerFunc(jointHandler.GetActiveJoint)))

	// Joint by code (authenticated)
	mux.Handle("GET /api/v1/joints/code/{code}", protected(http.HandlerFunc(jointHandler.GetJointByCode)))

	// Joint CRUD
	mux.Handle("GET /api/v1/joints", protected(http.HandlerFunc(jointHandler.ListJoints)))
	mux.Handle("GET /api/v1/joints/{id}", protected(http.HandlerFunc(jointHandler.GetJoint)))
	mux.Handle("DELETE /api/v1/joints/{id}", protected(http.HandlerFunc(jointHandler.RevokeJoint)))
}
