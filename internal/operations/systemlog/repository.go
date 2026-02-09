package systemlog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
)

// create inserts a new log entry into the database.
func (s *Service) create(ctx context.Context, params CreateLogParams) (*Log, error) {
	id := idgen.New()

	query := `
		INSERT INTO system_log (
			id, type, severity, message, resource_type, resource_id,
			resource_action, user_id, user_type, business_id, country,
			ip_address, user_agent, status, duration_ms, metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16
		)
		RETURNING id, type, severity, message, resource_type, resource_id,
			resource_action, user_id, user_type, business_id, country,
			ip_address, user_agent, status, duration_ms, metadata, created_at
	`

	var log Log
	err := s.db.QueryRowContext(ctx, query,
		id,
		params.Type,
		params.Severity,
		params.Message,
		params.ResourceType,
		params.ResourceID,
		params.ResourceAction,
		params.UserID,
		params.UserType,
		params.BusinessID,
		params.Country,
		params.IPAddress,
		params.UserAgent,
		params.Status,
		params.DurationMs,
		params.Metadata,
	).Scan(
		&log.ID,
		&log.Type,
		&log.Severity,
		&log.Message,
		&log.ResourceType,
		&log.ResourceID,
		&log.ResourceAction,
		&log.UserID,
		&log.UserType,
		&log.BusinessID,
		&log.Country,
		&log.IPAddress,
		&log.UserAgent,
		&log.Status,
		&log.DurationMs,
		&log.Metadata,
		&log.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &log, nil
}

// get retrieves a log entry by ID.
func (s *Service) get(ctx context.Context, id string) (*Log, error) {
	query := `
		SELECT id, type, severity, message, resource_type, resource_id,
			resource_action, user_id, user_type, business_id, country,
			ip_address, user_agent, status, duration_ms, metadata, created_at
		FROM system_log
		WHERE id = $1
	`

	var log Log
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&log.ID,
		&log.Type,
		&log.Severity,
		&log.Message,
		&log.ResourceType,
		&log.ResourceID,
		&log.ResourceAction,
		&log.UserID,
		&log.UserType,
		&log.BusinessID,
		&log.Country,
		&log.IPAddress,
		&log.UserAgent,
		&log.Status,
		&log.DurationMs,
		&log.Metadata,
		&log.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLogNotFound
		}
		return nil, err
	}

	return &log, nil
}

// list retrieves a paginated list of log entries.
func (s *Service) list(ctx context.Context, filter Filter) ([]Log, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.Type != nil {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argIdx))
		args = append(args, *filter.Type)
		argIdx++
	}

	if filter.Severity != nil {
		conditions = append(conditions, fmt.Sprintf("severity = $%d", argIdx))
		args = append(args, *filter.Severity)
		argIdx++
	}

	if filter.UserID != nil {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", argIdx))
		args = append(args, *filter.UserID)
		argIdx++
	}

	if filter.BusinessID != nil {
		conditions = append(conditions, fmt.Sprintf("business_id = $%d", argIdx))
		args = append(args, *filter.BusinessID)
		argIdx++
	}

	if filter.Country != nil {
		conditions = append(conditions, fmt.Sprintf("country = $%d", argIdx))
		args = append(args, *filter.Country)
		argIdx++
	}

	if filter.ResourceType != nil {
		conditions = append(conditions, fmt.Sprintf("resource_type = $%d", argIdx))
		args = append(args, *filter.ResourceType)
		argIdx++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}

	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIdx))
		args = append(args, *filter.FromDate)
		argIdx++
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIdx))
		args = append(args, *filter.ToDate)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM system_log " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, type, severity, message, resource_type, resource_id,
			resource_action, user_id, user_type, business_id, country,
			ip_address, user_agent, status, duration_ms, metadata, created_at
		FROM system_log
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

	var logs []Log
	for rows.Next() {
		var log Log
		if err := rows.Scan(
			&log.ID,
			&log.Type,
			&log.Severity,
			&log.Message,
			&log.ResourceType,
			&log.ResourceID,
			&log.ResourceAction,
			&log.UserID,
			&log.UserType,
			&log.BusinessID,
			&log.Country,
			&log.IPAddress,
			&log.UserAgent,
			&log.Status,
			&log.DurationMs,
			&log.Metadata,
			&log.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		logs = append(logs, log)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}
