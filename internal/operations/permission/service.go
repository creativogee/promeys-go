package permission

import (
	"context"
	"errors"
	"fmt"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/promeys/promeys-go/internal/platform/redis"
)

const (
	permissionCachePrefix = "admin:permissions"
	permissionCacheTTL    = 1 * time.Hour
)

// Service provides permission management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
	cache  *redis.Cache
}

// NewService creates a new permission service.
func NewService(db *postgres.DB, logger *zap.Logger, redisClient *redis.Client) *Service {
	return &Service{
		db:     db,
		logger: logger,
		cache:  redis.NewCache(redisClient, permissionCachePrefix),
	}
}

// Create creates a new permission.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Permission, error) {
	id := idgen.New()

	perm, err := s.create(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("create permission: %w", err)
	}

	s.logger.Info("permission created",
		zap.String("permission_id", perm.ID),
		zap.String("name", perm.Name),
	)

	return perm, nil
}

// Get retrieves a permission by ID.
func (s *Service) Get(ctx context.Context, id string) (*Permission, error) {
	perm, err := s.getByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get permission: %w", err)
	}
	return perm, nil
}

// List retrieves a paginated list of permissions.
func (s *Service) List(ctx context.Context, filter Filter) ([]Permission, int64, error) {
	permissions, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list permissions: %w", err)
	}
	return permissions, total, nil
}

// Update updates a permission's description.
func (s *Service) Update(ctx context.Context, id string, params UpdateParams) (*Permission, error) {
	perm, err := s.update(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update permission: %w", err)
	}

	s.logger.Info("permission updated",
		zap.String("permission_id", perm.ID),
	)

	return perm, nil
}

// Delete removes a permission.
func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.delete(ctx, id); err != nil {
		return fmt.Errorf("delete permission: %w", err)
	}

	s.logger.Info("permission deleted",
		zap.String("permission_id", id),
	)

	return nil
}

// GetAdminPermissions fetches all permissions for an admin, using cache.
func (s *Service) GetAdminPermissions(ctx context.Context, adminID string) ([]Permission, error) {
	cacheKey := adminID

	// Try cache first
	var cached []Permission
	if err := s.cache.Get(ctx, cacheKey, &cached); err == nil {
		return cached, nil
	}

	// Cache miss — fetch from DB
	permissions, err := s.getAdminPermissions(ctx, adminID)
	if err != nil {
		return nil, fmt.Errorf("get admin permissions: %w", err)
	}

	// Store in cache (best effort)
	if permissions == nil {
		permissions = []Permission{}
	}
	_ = s.cache.Set(ctx, cacheKey, permissions, permissionCacheTTL)

	return permissions, nil
}

// HasPermission checks if an admin has a specific permission.
// Supports wildcard matching: resource "*" matches all resources, action "*" matches all actions.
func (s *Service) HasPermission(ctx context.Context, adminID, resource, action string) (bool, error) {
	permissions, err := s.GetAdminPermissions(ctx, adminID)
	if err != nil {
		return false, err
	}

	for _, p := range permissions {
		// System-level wildcard: resource "@" or "*" grants all
		if p.Resource == ResourceSystem || p.Resource == ResourceAll {
			return true, nil
		}

		// Check resource match
		resourceMatch := string(p.Resource) == resource || p.Resource == ResourceAll
		// Check action match
		actionMatch := string(p.Action) == action || p.Action == ActionAll

		if resourceMatch && actionMatch {
			return true, nil
		}
	}

	return false, nil
}

// InvalidateAdminPermissions clears the permission cache for an admin.
func (s *Service) InvalidateAdminPermissions(ctx context.Context, adminID string) error {
	return s.cache.Delete(ctx, adminID)
}

// InvalidateAdminPermissionsByRole clears permission cache for all admins that have a given role.
func (s *Service) InvalidateAdminPermissionsByRole(ctx context.Context, roleID string) error {
	query := `SELECT admin_id FROM admin_role WHERE role_id = $1`

	rows, err := s.db.QueryContext(ctx, query, roleID)
	if err != nil {
		return fmt.Errorf("get admins by role: %w", err)
	}
	defer rows.Close()

	var errs []error
	for rows.Next() {
		var adminID string
		if err := rows.Scan(&adminID); err != nil {
			errs = append(errs, err)
			continue
		}
		if err := s.InvalidateAdminPermissions(ctx, adminID); err != nil {
			errs = append(errs, err)
		}
	}

	if err := rows.Err(); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}
