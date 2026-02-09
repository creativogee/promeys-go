package role

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/promeys/promeys-go/internal/operations/permission"
)

// create inserts a new role into the database.
func (s *Service) create(ctx context.Context, id string, params CreateParams) (*Role, error) {
	query := `
		INSERT INTO role (id, name, description)
		VALUES ($1, $2, $3)
		RETURNING id, name, description, created_at, updated_at
	`

	var r Role
	err := s.db.QueryRowContext(ctx, query, id, params.Name, params.Description).Scan(
		&r.ID,
		&r.Name,
		&r.Description,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.ConstraintName == "role_name_key" {
				return nil, ErrAlreadyExists
			}
		}
		return nil, err
	}

	return &r, nil
}

// getByID retrieves a role by ID.
func (s *Service) getByID(ctx context.Context, id string) (*Role, error) {
	query := `
		SELECT id, name, description, created_at, updated_at
		FROM role
		WHERE id = $1
	`

	var r Role
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&r.ID,
		&r.Name,
		&r.Description,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &r, nil
}

// list retrieves a paginated list of roles.
func (s *Service) list(ctx context.Context, filter Filter) ([]Role, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.Name != nil && *filter.Name != "" {
		conditions = append(conditions, fmt.Sprintf("name ILIKE $%d", argIdx))
		args = append(args, "%"+*filter.Name+"%")
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM role " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, name, description, created_at, updated_at
		FROM role
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	roles := []Role{}
	for rows.Next() {
		var r Role
		if err := rows.Scan(
			&r.ID,
			&r.Name,
			&r.Description,
			&r.CreatedAt,
			&r.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		roles = append(roles, r)
	}

	return roles, total, rows.Err()
}

// update updates a role.
func (s *Service) update(ctx context.Context, id string, params UpdateParams) (*Role, error) {
	query := `
		UPDATE role
		SET name = COALESCE($2, name),
			description = COALESCE($3, description),
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, description, created_at, updated_at
	`

	var r Role
	err := s.db.QueryRowContext(ctx, query, id, params.Name, params.Description).Scan(
		&r.ID,
		&r.Name,
		&r.Description,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.ConstraintName == "role_name_key" {
				return nil, ErrAlreadyExists
			}
		}
		return nil, err
	}

	return &r, nil
}

// deleteRole removes a role from the database.
func (s *Service) deleteRole(ctx context.Context, id string) error {
	query := `DELETE FROM role WHERE id = $1`

	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

// getRolePermissions retrieves all permissions assigned to a role.
func (s *Service) getRolePermissions(ctx context.Context, roleID string) ([]permission.Permission, error) {
	query := `
		SELECT p.id, p.name, p.resource, p.action, p.description, p.created_at, p.updated_at
		FROM permission p
		INNER JOIN role_permission rp ON rp.permission_id = p.id
		WHERE rp.role_id = $1
		ORDER BY p.resource, p.action
	`

	rows, err := s.db.QueryContext(ctx, query, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	permissions := []permission.Permission{}
	for rows.Next() {
		var p permission.Permission
		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Resource,
			&p.Action,
			&p.Description,
			&p.CreatedAt,
			&p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		permissions = append(permissions, p)
	}

	return permissions, rows.Err()
}

// assignPermission assigns a permission to a role.
func (s *Service) assignPermission(ctx context.Context, roleID, permissionID string) error {
	query := `INSERT INTO role_permission (role_id, permission_id) VALUES ($1, $2)`

	_, err := s.db.ExecContext(ctx, query, roleID, permissionID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.ConstraintName {
			case "role_permission_pkey":
				return ErrPermissionAlreadyAssigned
			case "fk_role_permission_role":
				return ErrNotFound
			case "fk_role_permission_permission":
				return permission.ErrNotFound
			}
		}
		return err
	}

	return nil
}

// unassignPermission removes a permission from a role.
func (s *Service) unassignPermission(ctx context.Context, roleID, permissionID string) error {
	query := `DELETE FROM role_permission WHERE role_id = $1 AND permission_id = $2`

	result, err := s.db.ExecContext(ctx, query, roleID, permissionID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

// getAdminRoles retrieves all roles assigned to an admin.
func (s *Service) getAdminRoles(ctx context.Context, adminID string) ([]Role, error) {
	query := `
		SELECT r.id, r.name, r.description, r.created_at, r.updated_at
		FROM role r
		INNER JOIN admin_role ar ON ar.role_id = r.id
		WHERE ar.admin_id = $1
		ORDER BY r.name
	`

	rows, err := s.db.QueryContext(ctx, query, adminID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []Role
	for rows.Next() {
		var r Role
		if err := rows.Scan(
			&r.ID,
			&r.Name,
			&r.Description,
			&r.CreatedAt,
			&r.UpdatedAt,
		); err != nil {
			return nil, err
		}
		roles = append(roles, r)
	}

	return roles, rows.Err()
}

// assignRole assigns a role to an admin.
func (s *Service) assignRole(ctx context.Context, adminID, roleID string) error {
	query := `INSERT INTO admin_role (admin_id, role_id) VALUES ($1, $2)`

	_, err := s.db.ExecContext(ctx, query, adminID, roleID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.ConstraintName {
			case "admin_role_pkey":
				return ErrRoleAlreadyAssigned
			case "fk_admin_role_admin":
				return ErrNotFound
			case "fk_admin_role_role":
				return ErrNotFound
			}
		}
		return err
	}

	return nil
}

// unassignRole removes a role from an admin.
func (s *Service) unassignRole(ctx context.Context, adminID, roleID string) error {
	query := `DELETE FROM admin_role WHERE admin_id = $1 AND role_id = $2`

	result, err := s.db.ExecContext(ctx, query, adminID, roleID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrNotFound
	}

	return nil
}
