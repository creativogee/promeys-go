package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// --- Database Audit Log Repository Methods ---

// listDatabaseAuditLogs lists database audit log entries with optional filtering.
func (s *Service) listDatabaseAuditLogs(ctx context.Context, filter DatabaseAuditFilter) ([]DatabaseAuditLog, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	if filter.TableName != nil {
		conditions = append(conditions, fmt.Sprintf("table_name = $%d", argIndex))
		args = append(args, *filter.TableName)
		argIndex++
	}
	if filter.Operation != nil {
		conditions = append(conditions, fmt.Sprintf("operation = $%d", argIndex))
		args = append(args, *filter.Operation)
		argIndex++
	}
	if filter.RecordID != nil {
		conditions = append(conditions, fmt.Sprintf("record_id = $%d", argIndex))
		args = append(args, *filter.RecordID)
		argIndex++
	}
	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIndex))
		args = append(args, *filter.FromDate)
		argIndex++
	}
	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIndex))
		args = append(args, *filter.ToDate)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count query
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM change_log %s`, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Data query
	query := fmt.Sprintf(`
		SELECT id, table_name, operation, record_id, old_data, new_data, changed_fields,
			user_name, application_name, client_ip, checksum, created_at
		FROM change_log
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []DatabaseAuditLog
	for rows.Next() {
		log, err := scanDatabaseAuditLog(rows)
		if err != nil {
			return nil, 0, err
		}
		logs = append(logs, *log)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

// getDatabaseAuditLog retrieves a single database audit log entry.
func (s *Service) getDatabaseAuditLog(ctx context.Context, id int64) (*DatabaseAuditLog, error) {
	query := `
		SELECT id, table_name, operation, record_id, old_data, new_data, changed_fields,
			user_name, application_name, client_ip, checksum, created_at
		FROM change_log
		WHERE id = $1
	`

	row := s.db.QueryRowContext(ctx, query, id)

	var log DatabaseAuditLog
	var recordID, userName, applicationName, clientIP, checksum sql.NullString
	var oldData, newData, changedFields []byte

	err := row.Scan(
		&log.ID, &log.TableName, &log.Operation, &recordID, &oldData, &newData, &changedFields,
		&userName, &applicationName, &clientIP, &checksum, &log.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if recordID.Valid {
		log.RecordID = &recordID.String
	}
	log.OldData = oldData
	log.NewData = newData
	log.ChangedFields = changedFields
	if userName.Valid {
		log.UserName = &userName.String
	}
	if applicationName.Valid {
		log.ApplicationName = &applicationName.String
	}
	if clientIP.Valid {
		log.ClientIP = &clientIP.String
	}
	if checksum.Valid {
		log.Checksum = &checksum.String
	}

	return &log, nil
}

// listDatabaseAuditLogsByRecord retrieves all audit logs for a specific record.
func (s *Service) listDatabaseAuditLogsByRecord(ctx context.Context, tableName, recordID string) ([]DatabaseAuditLog, error) {
	query := `
		SELECT id, table_name, operation, record_id, old_data, new_data, changed_fields,
			user_name, application_name, client_ip, checksum, created_at
		FROM change_log
		WHERE table_name = $1 AND record_id = $2
		ORDER BY created_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query, tableName, recordID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []DatabaseAuditLog
	for rows.Next() {
		log, err := scanDatabaseAuditLog(rows)
		if err != nil {
			return nil, err
		}
		logs = append(logs, *log)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return logs, nil
}

// scanDatabaseAuditLog scans a database audit log from a row.
func scanDatabaseAuditLog(rows *sql.Rows) (*DatabaseAuditLog, error) {
	var log DatabaseAuditLog
	var recordID, userName, applicationName, clientIP, checksum sql.NullString
	var oldData, newData, changedFields []byte

	err := rows.Scan(
		&log.ID, &log.TableName, &log.Operation, &recordID, &oldData, &newData, &changedFields,
		&userName, &applicationName, &clientIP, &checksum, &log.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if recordID.Valid {
		log.RecordID = &recordID.String
	}
	log.OldData = oldData
	log.NewData = newData
	log.ChangedFields = changedFields
	if userName.Valid {
		log.UserName = &userName.String
	}
	if applicationName.Valid {
		log.ApplicationName = &applicationName.String
	}
	if clientIP.Valid {
		log.ClientIP = &clientIP.String
	}
	if checksum.Valid {
		log.Checksum = &checksum.String
	}

	return &log, nil
}

// --- Application Audit Log Repository Methods ---

// createAppAuditLog creates an application audit log entry.
func (s *Service) createAppAuditLog(ctx context.Context, params CreateAppAuditParams) error {
	var metadataJSON []byte
	if params.Metadata != nil {
		var err error
		metadataJSON, err = json.Marshal(params.Metadata)
		if err != nil {
			return fmt.Errorf("marshal metadata: %w", err)
		}
	}

	query := `
		INSERT INTO activity_log (
			action, severity, actor_id, actor_type, target_id, target_type,
			description, ip_address, user_agent, request_id, metadata
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err := s.db.ExecContext(ctx, query,
		params.Action, params.Severity, params.ActorID, params.ActorType,
		params.TargetID, params.TargetType, params.Description,
		params.IPAddress, params.UserAgent, params.RequestID, metadataJSON,
	)

	return err
}

// listAppAuditLogs lists application audit log entries with optional filtering.
func (s *Service) listAppAuditLogs(ctx context.Context, filter AppAuditFilter) ([]AppAuditLog, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	if filter.Action != nil {
		conditions = append(conditions, fmt.Sprintf("action = $%d", argIndex))
		args = append(args, *filter.Action)
		argIndex++
	}
	if filter.Severity != nil {
		conditions = append(conditions, fmt.Sprintf("severity = $%d", argIndex))
		args = append(args, *filter.Severity)
		argIndex++
	}
	if filter.ActorID != nil {
		conditions = append(conditions, fmt.Sprintf("actor_id = $%d", argIndex))
		args = append(args, *filter.ActorID)
		argIndex++
	}
	if filter.ActorType != nil {
		conditions = append(conditions, fmt.Sprintf("actor_type = $%d", argIndex))
		args = append(args, *filter.ActorType)
		argIndex++
	}
	if filter.TargetID != nil {
		conditions = append(conditions, fmt.Sprintf("target_id = $%d", argIndex))
		args = append(args, *filter.TargetID)
		argIndex++
	}
	if filter.TargetType != nil {
		conditions = append(conditions, fmt.Sprintf("target_type = $%d", argIndex))
		args = append(args, *filter.TargetType)
		argIndex++
	}
	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIndex))
		args = append(args, *filter.FromDate)
		argIndex++
	}
	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIndex))
		args = append(args, *filter.ToDate)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count query
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM activity_log %s`, whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Data query
	query := fmt.Sprintf(`
		SELECT id, action, severity, actor_id, actor_type, target_id, target_type,
			description, ip_address, user_agent, request_id, metadata, created_at
		FROM activity_log
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []AppAuditLog
	for rows.Next() {
		log, err := scanAppAuditLog(rows)
		if err != nil {
			return nil, 0, err
		}
		logs = append(logs, *log)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

// getAppAuditLog retrieves a single application audit log entry.
func (s *Service) getAppAuditLog(ctx context.Context, id int64) (*AppAuditLog, error) {
	query := `
		SELECT id, action, severity, actor_id, actor_type, target_id, target_type,
			description, ip_address, user_agent, request_id, metadata, created_at
		FROM activity_log
		WHERE id = $1
	`

	row := s.db.QueryRowContext(ctx, query, id)

	var log AppAuditLog
	var actorID, actorType, targetID, targetType sql.NullString
	var ipAddress, userAgent, requestID sql.NullString
	var metadata []byte

	err := row.Scan(
		&log.ID, &log.Action, &log.Severity, &actorID, &actorType, &targetID, &targetType,
		&log.Description, &ipAddress, &userAgent, &requestID, &metadata, &log.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if actorID.Valid {
		log.ActorID = &actorID.String
	}
	if actorType.Valid {
		log.ActorType = &actorType.String
	}
	if targetID.Valid {
		log.TargetID = &targetID.String
	}
	if targetType.Valid {
		log.TargetType = &targetType.String
	}
	if ipAddress.Valid {
		log.IPAddress = &ipAddress.String
	}
	if userAgent.Valid {
		log.UserAgent = &userAgent.String
	}
	if requestID.Valid {
		log.RequestID = &requestID.String
	}
	log.Metadata = metadata

	return &log, nil
}

// scanAppAuditLog scans an application audit log from a row.
func scanAppAuditLog(rows *sql.Rows) (*AppAuditLog, error) {
	var log AppAuditLog
	var actorID, actorType, targetID, targetType sql.NullString
	var ipAddress, userAgent, requestID sql.NullString
	var metadata []byte

	err := rows.Scan(
		&log.ID, &log.Action, &log.Severity, &actorID, &actorType, &targetID, &targetType,
		&log.Description, &ipAddress, &userAgent, &requestID, &metadata, &log.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if actorID.Valid {
		log.ActorID = &actorID.String
	}
	if actorType.Valid {
		log.ActorType = &actorType.String
	}
	if targetID.Valid {
		log.TargetID = &targetID.String
	}
	if targetType.Valid {
		log.TargetType = &targetType.String
	}
	if ipAddress.Valid {
		log.IPAddress = &ipAddress.String
	}
	if userAgent.Valid {
		log.UserAgent = &userAgent.String
	}
	if requestID.Valid {
		log.RequestID = &requestID.String
	}
	log.Metadata = metadata

	return &log, nil
}
