package joint

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
)

// CreateJointParams contains internal parameters for creating a joint.
type CreateJointParams struct {
	Code       string
	Type       JointType
	ParentID   string
	ParentType string
	ExpiresAt  time.Time
	Metadata   []byte
}

// create inserts a new joint into the database.
func (s *Service) create(ctx context.Context, params CreateJointParams) (*Joint, error) {
	id := idgen.New()

	query := `
		INSERT INTO joint (
			id, code, type, parent_id, parent_type, status, expires_at, metadata
		) VALUES (
			$1, $2, $3, $4, $5, 'active', $6, $7
		)
		RETURNING id, code, type, parent_id, parent_type, child_id, child_type,
			status, expires_at, used_at, metadata, created_at, updated_at
	`

	var j Joint
	err := s.db.QueryRowContext(ctx, query,
		id,
		params.Code,
		params.Type,
		params.ParentID,
		params.ParentType,
		params.ExpiresAt,
		params.Metadata,
	).Scan(
		&j.ID,
		&j.Code,
		&j.Type,
		&j.ParentID,
		&j.ParentType,
		&j.ChildID,
		&j.ChildType,
		&j.Status,
		&j.ExpiresAt,
		&j.UsedAt,
		&j.Metadata,
		&j.CreatedAt,
		&j.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &j, nil
}

// get retrieves a joint by ID.
func (s *Service) get(ctx context.Context, id string) (*Joint, error) {
	query := `
		SELECT id, code, type, parent_id, parent_type, child_id, child_type,
			status, expires_at, used_at, metadata, created_at, updated_at
		FROM joint
		WHERE id = $1
	`

	var j Joint
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&j.ID,
		&j.Code,
		&j.Type,
		&j.ParentID,
		&j.ParentType,
		&j.ChildID,
		&j.ChildType,
		&j.Status,
		&j.ExpiresAt,
		&j.UsedAt,
		&j.Metadata,
		&j.CreatedAt,
		&j.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrJointNotFound
		}
		return nil, err
	}

	return &j, nil
}

// getByCode retrieves a joint by code.
func (s *Service) getByCode(ctx context.Context, code string) (*Joint, error) {
	query := `
		SELECT id, code, type, parent_id, parent_type, child_id, child_type,
			status, expires_at, used_at, metadata, created_at, updated_at
		FROM joint
		WHERE code = $1
	`

	var j Joint
	err := s.db.QueryRowContext(ctx, query, code).Scan(
		&j.ID,
		&j.Code,
		&j.Type,
		&j.ParentID,
		&j.ParentType,
		&j.ChildID,
		&j.ChildType,
		&j.Status,
		&j.ExpiresAt,
		&j.UsedAt,
		&j.Metadata,
		&j.CreatedAt,
		&j.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrJointNotFound
		}
		return nil, err
	}

	return &j, nil
}

// getActiveByParent retrieves active joint for a parent.
func (s *Service) getActiveByParent(ctx context.Context, parentID, parentType string) (*Joint, error) {
	query := `
		SELECT id, code, type, parent_id, parent_type, child_id, child_type,
			status, expires_at, used_at, metadata, created_at, updated_at
		FROM joint
		WHERE parent_id = $1 AND parent_type = $2 AND status = 'active' AND expires_at > NOW()
		ORDER BY created_at DESC
		LIMIT 1
	`

	var j Joint
	err := s.db.QueryRowContext(ctx, query, parentID, parentType).Scan(
		&j.ID,
		&j.Code,
		&j.Type,
		&j.ParentID,
		&j.ParentType,
		&j.ChildID,
		&j.ChildType,
		&j.Status,
		&j.ExpiresAt,
		&j.UsedAt,
		&j.Metadata,
		&j.CreatedAt,
		&j.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &j, nil
}

// list retrieves a paginated list of joints.
func (s *Service) list(ctx context.Context, filter Filter) ([]Joint, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.ParentID != nil {
		conditions = append(conditions, fmt.Sprintf("parent_id = $%d", argIdx))
		args = append(args, *filter.ParentID)
		argIdx++
	}

	if filter.ParentType != nil {
		conditions = append(conditions, fmt.Sprintf("parent_type = $%d", argIdx))
		args = append(args, *filter.ParentType)
		argIdx++
	}

	if filter.ChildID != nil {
		conditions = append(conditions, fmt.Sprintf("child_id = $%d", argIdx))
		args = append(args, *filter.ChildID)
		argIdx++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}

	if filter.Type != nil {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argIdx))
		args = append(args, *filter.Type)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM joint " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, code, type, parent_id, parent_type, child_id, child_type,
			status, expires_at, used_at, metadata, created_at, updated_at
		FROM joint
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

	var joints []Joint
	for rows.Next() {
		var j Joint
		if err := rows.Scan(
			&j.ID,
			&j.Code,
			&j.Type,
			&j.ParentID,
			&j.ParentType,
			&j.ChildID,
			&j.ChildType,
			&j.Status,
			&j.ExpiresAt,
			&j.UsedAt,
			&j.Metadata,
			&j.CreatedAt,
			&j.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		joints = append(joints, j)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return joints, total, nil
}

// markUsed marks a joint as used.
func (s *Service) markUsed(ctx context.Context, id, childID, childType string) (*Joint, error) {
	query := `
		UPDATE joint
		SET status = 'used', child_id = $1, child_type = $2, used_at = NOW(), updated_at = NOW()
		WHERE id = $3
		RETURNING id, code, type, parent_id, parent_type, child_id, child_type,
			status, expires_at, used_at, metadata, created_at, updated_at
	`

	var j Joint
	err := s.db.QueryRowContext(ctx, query, childID, childType, id).Scan(
		&j.ID,
		&j.Code,
		&j.Type,
		&j.ParentID,
		&j.ParentType,
		&j.ChildID,
		&j.ChildType,
		&j.Status,
		&j.ExpiresAt,
		&j.UsedAt,
		&j.Metadata,
		&j.CreatedAt,
		&j.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrJointNotFound
		}
		return nil, err
	}

	return &j, nil
}

// revoke marks a joint as revoked.
func (s *Service) revoke(ctx context.Context, id string) (*Joint, error) {
	query := `
		UPDATE joint
		SET status = 'revoked', updated_at = NOW()
		WHERE id = $1
		RETURNING id, code, type, parent_id, parent_type, child_id, child_type,
			status, expires_at, used_at, metadata, created_at, updated_at
	`

	var j Joint
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&j.ID,
		&j.Code,
		&j.Type,
		&j.ParentID,
		&j.ParentType,
		&j.ChildID,
		&j.ChildType,
		&j.Status,
		&j.ExpiresAt,
		&j.UsedAt,
		&j.Metadata,
		&j.CreatedAt,
		&j.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrJointNotFound
		}
		return nil, err
	}

	return &j, nil
}

// cleanupExpired marks expired joints.
func (s *Service) cleanupExpired(ctx context.Context) (int, error) {
	query := `
		UPDATE joint
		SET status = 'expired', updated_at = NOW()
		WHERE status = 'active' AND expires_at <= NOW()
	`

	result, err := s.db.ExecContext(ctx, query)
	if err != nil {
		return 0, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return int(rows), nil
}
