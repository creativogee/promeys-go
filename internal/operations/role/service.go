package role

import (
	"context"
	"fmt"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/operations/permission"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides role management functionality.
type Service struct {
	db                *postgres.DB
	logger            *zap.Logger
	permissionService *permission.Service
}

// NewService creates a new role service.
func NewService(db *postgres.DB, logger *zap.Logger, permissionService *permission.Service) *Service {
	return &Service{
		db:                db,
		logger:            logger,
		permissionService: permissionService,
	}
}

// Create creates a new role.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Role, error) {
	id := idgen.New()

	role, err := s.create(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("create role: %w", err)
	}

	s.logger.Info("role created",
		zap.String("role_id", role.ID),
		zap.String("name", role.Name),
	)

	return role, nil
}

// Get retrieves a role by ID.
func (s *Service) Get(ctx context.Context, id string) (*Role, error) {
	role, err := s.getByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get role: %w", err)
	}
	return role, nil
}

// List retrieves a paginated list of roles.
func (s *Service) List(ctx context.Context, filter Filter) ([]Role, int64, error) {
	roles, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list roles: %w", err)
	}
	return roles, total, nil
}

// Update updates a role.
func (s *Service) Update(ctx context.Context, id string, params UpdateParams) (*Role, error) {
	role, err := s.update(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update role: %w", err)
	}

	s.logger.Info("role updated",
		zap.String("role_id", role.ID),
	)

	return role, nil
}

// Delete removes a role.
func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.deleteRole(ctx, id); err != nil {
		return fmt.Errorf("delete role: %w", err)
	}

	s.logger.Info("role deleted",
		zap.String("role_id", id),
	)

	return nil
}

// GetRolePermissions retrieves permissions assigned to a role.
func (s *Service) GetRolePermissions(ctx context.Context, roleID string) ([]permission.Permission, error) {
	permissions, err := s.getRolePermissions(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("get role permissions: %w", err)
	}
	return permissions, nil
}

// AssignPermission assigns a permission to a role and invalidates affected admin caches.
func (s *Service) AssignPermission(ctx context.Context, params AssignPermissionParams) error {
	if err := s.assignPermission(ctx, params.RoleID, params.PermissionID); err != nil {
		return fmt.Errorf("assign permission: %w", err)
	}

	// Invalidate permission cache for all admins with this role
	_ = s.permissionService.InvalidateAdminPermissionsByRole(ctx, params.RoleID)

	s.logger.Info("permission assigned to role",
		zap.String("role_id", params.RoleID),
		zap.String("permission_id", params.PermissionID),
	)

	return nil
}

// UnassignPermission removes a permission from a role and invalidates affected admin caches.
func (s *Service) UnassignPermission(ctx context.Context, roleID, permissionID string) error {
	if err := s.unassignPermission(ctx, roleID, permissionID); err != nil {
		return fmt.Errorf("unassign permission: %w", err)
	}

	// Invalidate permission cache for all admins with this role
	_ = s.permissionService.InvalidateAdminPermissionsByRole(ctx, roleID)

	s.logger.Info("permission unassigned from role",
		zap.String("role_id", roleID),
		zap.String("permission_id", permissionID),
	)

	return nil
}

// GetAdminRoles retrieves roles assigned to an admin.
func (s *Service) GetAdminRoles(ctx context.Context, adminID string) ([]Role, error) {
	roles, err := s.getAdminRoles(ctx, adminID)
	if err != nil {
		return nil, fmt.Errorf("get admin roles: %w", err)
	}
	return roles, nil
}

// AssignRole assigns a role to an admin and invalidates their permission cache.
func (s *Service) AssignRole(ctx context.Context, params AssignRoleParams) error {
	if err := s.assignRole(ctx, params.AdminID, params.RoleID); err != nil {
		return fmt.Errorf("assign role: %w", err)
	}

	// Invalidate admin's permission cache
	_ = s.permissionService.InvalidateAdminPermissions(ctx, params.AdminID)

	s.logger.Info("role assigned to admin",
		zap.String("admin_id", params.AdminID),
		zap.String("role_id", params.RoleID),
	)

	return nil
}

// UnassignRole removes a role from an admin and invalidates their permission cache.
func (s *Service) UnassignRole(ctx context.Context, adminID, roleID string) error {
	if err := s.unassignRole(ctx, adminID, roleID); err != nil {
		return fmt.Errorf("unassign role: %w", err)
	}

	// Invalidate admin's permission cache
	_ = s.permissionService.InvalidateAdminPermissions(ctx, adminID)

	s.logger.Info("role unassigned from admin",
		zap.String("admin_id", adminID),
		zap.String("role_id", roleID),
	)

	return nil
}
