package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/fee"
	"github.com/promeys/promeys-go/internal/banking/token"
	"github.com/promeys/promeys-go/internal/operations/admin"
	"github.com/promeys/promeys-go/internal/operations/auth"
	"github.com/promeys/promeys-go/internal/operations/permission"
	"github.com/promeys/promeys-go/internal/operations/role"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterAdminRoutes registers admin, role, permission, fee config, and token admin routes.
func RegisterAdminRoutes(
	mux *http.ServeMux,
	adminHandler *admin.Handler,
	roleHandler *role.Handler,
	permissionHandler *permission.Handler,
	feeHandler *fee.Handler,
	tokenHandler *token.Handler,
	authHandler *auth.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Admin login (public)
	mux.HandleFunc("POST /api/v1/admins/login", authHandler.LoginAdmin)

	// --- Admin CRUD (requires admin:* permissions) ---
	adminCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "admin", "create"))
	adminList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "admin", "list"))
	adminGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "admin", "get"))
	adminUpdate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "admin", "update"))
	adminDelete := httputil.Chain(protected, httputil.RequirePermission(permChecker, "admin", "delete"))

	mux.Handle("POST /api/v1/admins", adminCreate(http.HandlerFunc(adminHandler.CreateAdmin)))
	mux.Handle("GET /api/v1/admins", adminList(http.HandlerFunc(adminHandler.ListAdmins)))
	mux.Handle("GET /api/v1/admins/{id}", adminGet(http.HandlerFunc(adminHandler.GetAdmin)))
	mux.Handle("PATCH /api/v1/admins/{id}", adminUpdate(http.HandlerFunc(adminHandler.UpdateAdmin)))
	mux.Handle("DELETE /api/v1/admins/{id}", adminDelete(http.HandlerFunc(adminHandler.DeleteAdmin)))

	// --- Role management (requires role:* permissions) ---
	// Note: Uses /api/v1/roles/ to avoid conflict with /api/v1/admins/{id}
	roleCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "role", "create"))
	roleList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "role", "list"))
	roleGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "role", "get"))
	roleUpdate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "role", "update"))
	roleDelete := httputil.Chain(protected, httputil.RequirePermission(permChecker, "role", "delete"))

	mux.Handle("POST /api/v1/roles", roleCreate(http.HandlerFunc(roleHandler.CreateRole)))
	mux.Handle("GET /api/v1/roles", roleList(http.HandlerFunc(roleHandler.ListRoles)))
	mux.Handle("GET /api/v1/roles/{id}", roleGet(http.HandlerFunc(roleHandler.GetRole)))
	mux.Handle("PATCH /api/v1/roles/{id}", roleUpdate(http.HandlerFunc(roleHandler.UpdateRole)))
	mux.Handle("DELETE /api/v1/roles/{id}", roleDelete(http.HandlerFunc(roleHandler.DeleteRole)))

	// Role-permission management
	mux.Handle("GET /api/v1/roles/{id}/permissions", roleGet(http.HandlerFunc(roleHandler.GetRolePermissions)))
	mux.Handle("POST /api/v1/roles/{roleId}/permissions", roleUpdate(http.HandlerFunc(roleHandler.AssignPermission)))
	mux.Handle("DELETE /api/v1/roles/{roleId}/permissions/{permissionId}", roleUpdate(http.HandlerFunc(roleHandler.UnassignPermission)))

	// Admin-role assignment
	mux.Handle("GET /api/v1/admins/{adminId}/roles", adminGet(http.HandlerFunc(roleHandler.GetAdminRoles)))
	mux.Handle("POST /api/v1/admins/{adminId}/roles", adminUpdate(http.HandlerFunc(roleHandler.AssignRole)))
	mux.Handle("DELETE /api/v1/admins/{adminId}/roles/{roleId}", adminUpdate(http.HandlerFunc(roleHandler.UnassignRole)))

	// --- Permission management (requires permission:* permissions) ---
	// Note: Uses /api/v1/permissions/ to avoid conflict with /api/v1/admins/{adminId}/roles
	permissionCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "permission", "create"))
	permissionList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "permission", "list"))
	permissionGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "permission", "get"))
	permissionUpdate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "permission", "update"))
	permissionDelete := httputil.Chain(protected, httputil.RequirePermission(permChecker, "permission", "delete"))

	mux.Handle("POST /api/v1/permissions", permissionCreate(http.HandlerFunc(permissionHandler.CreatePermission)))
	mux.Handle("GET /api/v1/permissions", permissionList(http.HandlerFunc(permissionHandler.ListPermissions)))
	mux.Handle("GET /api/v1/permissions/{id}", permissionGet(http.HandlerFunc(permissionHandler.GetPermission)))
	mux.Handle("PATCH /api/v1/permissions/{id}", permissionUpdate(http.HandlerFunc(permissionHandler.UpdatePermission)))
	mux.Handle("DELETE /api/v1/permissions/{id}", permissionDelete(http.HandlerFunc(permissionHandler.DeletePermission)))

	// --- Fee config management (requires finance:* permissions) ---
	financeCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "finance", "create"))
	financeList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "finance", "list"))
	financeGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "finance", "get"))
	financeUpdate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "finance", "update"))
	financeDelete := httputil.Chain(protected, httputil.RequirePermission(permChecker, "finance", "delete"))

	mux.Handle("POST /api/v1/fee-configs", financeCreate(http.HandlerFunc(feeHandler.CreateFeeConfig)))
	mux.Handle("GET /api/v1/fee-configs", financeList(http.HandlerFunc(feeHandler.ListFeeConfigs)))
	mux.Handle("GET /api/v1/fee-configs/{id}", protected(http.HandlerFunc(feeHandler.GetFeeConfig)))
	mux.Handle("PATCH /api/v1/fee-configs/{id}", financeUpdate(http.HandlerFunc(feeHandler.UpdateFeeConfig)))
	mux.Handle("DELETE /api/v1/fee-configs/{id}", financeDelete(http.HandlerFunc(feeHandler.DeleteFeeConfig)))
	mux.Handle("GET /api/v1/fee-configs/{id}/history", financeGet(http.HandlerFunc(feeHandler.GetFeeConfigHistory)))

	// Fee calculation (shared, authenticated)
	mux.Handle("POST /api/v1/fees/calculate",
		protected(http.HandlerFunc(feeHandler.CalculateFee)))

	// Geo Pay zone pricing (read-only snapshot; not finance admin CRUD)
	mux.Handle("GET /api/v1/fees/geo-zone",
		protected(http.HandlerFunc(feeHandler.GetGeoZoneFeeConfig)))

	// --- Token admin operations (requires token:admin permission) ---
	tokenAdmin := httputil.Chain(protected, httputil.RequirePermission(permChecker, "token", "admin"))
	mux.Handle("POST /api/v1/admin/tokens/{id}/revoke", tokenAdmin(http.HandlerFunc(tokenHandler.RevokeToken)))
}
