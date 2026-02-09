package admin

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// create inserts a new admin into the database.
// Password is hashed automatically by the DB trigger trg_admin_hash_password.
func (s *Service) create(ctx context.Context, id string, params CreateParams) (*Admin, error) {
	query := `
		INSERT INTO admin (id, email, password)
		VALUES ($1, $2, $3)
		RETURNING id, email, is_active, first_name, last_name, phone_number,
			last_login_at, failed_login_attempts, locked_until, password_changed_at,
			metadata, created_at, updated_at
	`

	var a Admin
	err := s.db.QueryRowContext(ctx, query, id, params.Email, params.Password).Scan(
		&a.ID,
		&a.Email,
		&a.IsActive,
		&a.FirstName,
		&a.LastName,
		&a.PhoneNumber,
		&a.LastLoginAt,
		&a.FailedLoginAttempts,
		&a.LockedUntil,
		&a.PasswordChangedAt,
		&a.Metadata,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.ConstraintName == "admin_email_key" {
				return nil, ErrAlreadyExists
			}
		}
		return nil, err
	}

	return &a, nil
}

// getByID retrieves an admin by ID (excludes password).
func (s *Service) getByID(ctx context.Context, id string) (*Admin, error) {
	query := `
		SELECT id, email, is_active, first_name, last_name, phone_number,
			last_login_at, failed_login_attempts, locked_until, password_changed_at,
			metadata, created_at, updated_at
		FROM admin
		WHERE id = $1
	`

	var a Admin
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&a.ID,
		&a.Email,
		&a.IsActive,
		&a.FirstName,
		&a.LastName,
		&a.PhoneNumber,
		&a.LastLoginAt,
		&a.FailedLoginAttempts,
		&a.LockedUntil,
		&a.PasswordChangedAt,
		&a.Metadata,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &a, nil
}

// getByEmail retrieves an admin by email (includes password for auth).
func (s *Service) getByEmail(ctx context.Context, email string) (*Admin, error) {
	query := `
		SELECT id, email, password, is_active, first_name, last_name, phone_number,
			last_login_at, failed_login_attempts, locked_until, password_changed_at,
			metadata, created_at, updated_at
		FROM admin
		WHERE email = $1
	`

	var a Admin
	err := s.db.QueryRowContext(ctx, query, email).Scan(
		&a.ID,
		&a.Email,
		&a.Password,
		&a.IsActive,
		&a.FirstName,
		&a.LastName,
		&a.PhoneNumber,
		&a.LastLoginAt,
		&a.FailedLoginAttempts,
		&a.LockedUntil,
		&a.PasswordChangedAt,
		&a.Metadata,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &a, nil
}

// list retrieves a paginated list of admins.
func (s *Service) list(ctx context.Context, filter Filter) ([]Admin, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.Email != nil && *filter.Email != "" {
		conditions = append(conditions, fmt.Sprintf("email ILIKE $%d", argIdx))
		args = append(args, "%"+*filter.Email+"%")
		argIdx++
	}

	if filter.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *filter.IsActive)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM admin " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, email, is_active, first_name, last_name, phone_number,
			last_login_at, failed_login_attempts, locked_until, password_changed_at,
			metadata, created_at, updated_at
		FROM admin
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

	admins := []Admin{}
	for rows.Next() {
		var a Admin
		if err := rows.Scan(
			&a.ID,
			&a.Email,
			&a.IsActive,
			&a.FirstName,
			&a.LastName,
			&a.PhoneNumber,
			&a.LastLoginAt,
			&a.FailedLoginAttempts,
			&a.LockedUntil,
			&a.PasswordChangedAt,
			&a.Metadata,
			&a.CreatedAt,
			&a.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		admins = append(admins, a)
	}

	return admins, total, rows.Err()
}

// update updates an admin's profile.
func (s *Service) update(ctx context.Context, id string, params UpdateParams) (*Admin, error) {
	query := `
		UPDATE admin
		SET first_name = COALESCE($2, first_name),
			last_name = COALESCE($3, last_name),
			phone_number = COALESCE($4, phone_number),
			is_active = COALESCE($5, is_active),
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, email, is_active, first_name, last_name, phone_number,
			last_login_at, failed_login_attempts, locked_until, password_changed_at,
			metadata, created_at, updated_at
	`

	var a Admin
	err := s.db.QueryRowContext(ctx, query,
		id,
		params.FirstName,
		params.LastName,
		params.PhoneNumber,
		params.IsActive,
	).Scan(
		&a.ID,
		&a.Email,
		&a.IsActive,
		&a.FirstName,
		&a.LastName,
		&a.PhoneNumber,
		&a.LastLoginAt,
		&a.FailedLoginAttempts,
		&a.LockedUntil,
		&a.PasswordChangedAt,
		&a.Metadata,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &a, nil
}

// deleteAdmin removes an admin from the database.
func (s *Service) deleteAdmin(ctx context.Context, id string) error {
	query := `DELETE FROM admin WHERE id = $1`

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

// comparePassword uses the database function to verify password.
func (s *Service) comparePassword(ctx context.Context, adminID, password string) (bool, error) {
	query := `
		SELECT compare_password($1, password)
		FROM admin
		WHERE id = $2
	`

	var valid bool
	err := s.db.QueryRowContext(ctx, query, password, adminID).Scan(&valid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return valid, nil
}

// updateLastLogin updates the last_login_at timestamp for an admin.
func (s *Service) updateLastLogin(ctx context.Context, id string) error {
	query := `UPDATE admin SET last_login_at = NOW(), updated_at = NOW() WHERE id = $1`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}

// incrementFailedLogin increments the failed_login_attempts counter.
// Locks the account for 30 minutes after 5 failed attempts.
func (s *Service) incrementFailedLogin(ctx context.Context, id string) error {
	query := `
		UPDATE admin
		SET failed_login_attempts = failed_login_attempts + 1,
			locked_until = CASE
				WHEN failed_login_attempts + 1 >= 5 THEN NOW() + INTERVAL '30 minutes'
				ELSE locked_until
			END,
			updated_at = NOW()
		WHERE id = $1
	`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}

// resetFailedLogin resets the failed_login_attempts counter on successful login.
func (s *Service) resetFailedLogin(ctx context.Context, id string) error {
	query := `
		UPDATE admin
		SET failed_login_attempts = 0,
			locked_until = NULL,
			updated_at = NOW()
		WHERE id = $1
	`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}
