package actionrequest

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// repository methods (private on Service)

// create inserts a new action request.
func (s *Service) create(ctx context.Context, params CreateParams) (*ActionRequest, error) {
	// Calculate SLA breach time
	slaBreachAt := "NULL"
	if params.SLAMinutes > 0 {
		slaBreachAt = fmt.Sprintf("NOW() + INTERVAL '%d minutes'", params.SLAMinutes)
	}

	query := `
		INSERT INTO action_request (
			request_id, action_id, module, description, risk_class,
			maker_id, maker_email, maker_roles, submitted_at, step_up_verified,
			target_type, target_id, before_state, after_state,
			reason_code, reason_text, request_ip, request_id_header, user_agent,
			sla_minutes, sla_breach_at, status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, NOW(), $9,
			$10, $11, $12, $13,
			$14, $15, $16, $17, $18,
			$19, ` + slaBreachAt + `, 'pending', NOW(), NOW()
		)
		RETURNING id, request_id, action_id, module, description, risk_class,
			maker_id, maker_email, maker_roles, submitted_at, step_up_verified,
			checker_id, checker_email, checker_roles, decided_at,
			target_type, target_id, before_state, after_state,
			reason_code, reason_text, request_ip, request_id_header, user_agent,
			sla_minutes, sla_breach_at, escalated_to, escalated_at,
			status, failure_reason,
			effect_applied, effect_applied_at, effect_error,
			metadata, created_at, updated_at
	`

	makerRolesJSON, _ := json.Marshal(params.MakerRoles)

	var req ActionRequest
	var checkerID, checkerEmail sql.NullString
	var checkerRoles []byte
	var decidedAt sql.NullTime
	var targetID, slaBreachAtOut, escalatedTo, failureReason, effectError sql.NullString
	var escalatedAt, effectAppliedAt sql.NullTime
	var effectApplied bool
	var metadata []byte

	err := s.db.QueryRowContext(ctx, query,
		params.RequestID,
		params.ActionID,
		params.Module,
		params.Description,
		params.RiskClass,
		params.MakerID,
		params.MakerEmail,
		makerRolesJSON,
		params.StepUpVerified,
		params.TargetType,
		params.TargetID,
		params.BeforeState,
		params.AfterState,
		params.ReasonCode,
		params.ReasonText,
		params.RequestIP,
		params.RequestIDHeader,
		params.UserAgent,
		params.SLAMinutes,
	).Scan(
		&req.ID,
		&req.RequestID,
		&req.ActionID,
		&req.Module,
		&req.Description,
		&req.RiskClass,
		&req.MakerID,
		&req.MakerEmail,
		&checkerRoles,
		&req.SubmittedAt,
		&req.StepUpVerified,
		&checkerID,
		&checkerEmail,
		&checkerRoles,
		&decidedAt,
		&req.TargetType,
		&targetID,
		&req.BeforeState,
		&req.AfterState,
		&req.ReasonCode,
		&req.ReasonText,
		&req.RequestIP,
		&req.RequestID,
		&req.UserAgent,
		&req.SLAMinutes,
		&slaBreachAtOut,
		&escalatedTo,
		&escalatedAt,
		&req.Status,
		&failureReason,
		&effectApplied,
		&effectAppliedAt,
		&effectError,
		&metadata,
		&req.CreatedAt,
		&req.UpdatedAt,
	)

	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			return nil, ErrDuplicateRequestID
		}
		return nil, fmt.Errorf("insert action request: %w", err)
	}

	// Set nullable fields
	if checkerID.Valid {
		req.CheckerID = &checkerID.String
	}
	if checkerEmail.Valid {
		req.CheckerEmail = &checkerEmail.String
	}
	if decidedAt.Valid {
		req.DecidedAt = &decidedAt.Time
	}
	if targetID.Valid {
		req.TargetID = &targetID.String
	}
	if slaBreachAtOut.Valid {
		if t, err := parseTimestamp(slaBreachAtOut.String); err == nil {
			req.SLABreachAt = &t
		}
	}
	if escalatedTo.Valid {
		req.EscalatedTo = &escalatedTo.String
	}
	if escalatedAt.Valid {
		req.EscalatedAt = &escalatedAt.Time
	}
	if failureReason.Valid {
		req.FailureReason = &failureReason.String
	}
	req.EffectApplied = effectApplied
	if effectAppliedAt.Valid {
		req.EffectAppliedAt = &effectAppliedAt.Time
	}
	if effectError.Valid {
		req.EffectError = &effectError.String
	}
	if len(checkerRoles) > 0 {
		json.Unmarshal(checkerRoles, &req.CheckerRoles)
	}
	if len(metadata) > 0 {
		req.Metadata = metadata
	}

	return &req, nil
}

// getByRequestID retrieves an action request by its request_id (UUID).
func (s *Service) getByRequestID(ctx context.Context, requestID string) (*ActionRequest, error) {
	query := `
		SELECT id, request_id, action_id, module, description, risk_class,
			maker_id, maker_email, maker_roles, submitted_at, step_up_verified,
			checker_id, checker_email, checker_roles, decided_at,
			target_type, target_id, before_state, after_state,
			reason_code, reason_text, request_ip, request_id_header, user_agent,
			sla_minutes, sla_breach_at, escalated_to, escalated_at,
			status, failure_reason,
			effect_applied, effect_applied_at, effect_error,
			metadata, created_at, updated_at
		FROM action_request
		WHERE request_id = $1
	`

	return s.scanRow(s.db.QueryRowContext(ctx, query, requestID))
}

// getByID retrieves an action request by its database ID.
func (s *Service) getByID(ctx context.Context, id int64) (*ActionRequest, error) {
	query := `
		SELECT id, request_id, action_id, module, description, risk_class,
			maker_id, maker_email, maker_roles, submitted_at, step_up_verified,
			checker_id, checker_email, checker_roles, decided_at,
			target_type, target_id, before_state, after_state,
			reason_code, reason_text, request_ip, request_id_header, user_agent,
			sla_minutes, sla_breach_at, escalated_to, escalated_at,
			status, failure_reason,
			effect_applied, effect_applied_at, effect_error,
			metadata, created_at, updated_at
		FROM action_request
		WHERE id = $1
	`

	return s.scanRow(s.db.QueryRowContext(ctx, query, id))
}

// list retrieves action requests with filtering.
func (s *Service) list(ctx context.Context, filter Filter) ([]ActionRequest, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}
	if filter.ActionID != nil {
		conditions = append(conditions, fmt.Sprintf("action_id = $%d", argIndex))
		args = append(args, *filter.ActionID)
		argIndex++
	}
	if filter.Module != nil {
		conditions = append(conditions, fmt.Sprintf("module = $%d", argIndex))
		args = append(args, *filter.Module)
		argIndex++
	}
	if filter.MakerID != nil {
		conditions = append(conditions, fmt.Sprintf("maker_id = $%d", argIndex))
		args = append(args, *filter.MakerID)
		argIndex++
	}
	if filter.CheckerID != nil {
		conditions = append(conditions, fmt.Sprintf("checker_id = $%d", argIndex))
		args = append(args, *filter.CheckerID)
		argIndex++
	}
	if filter.TargetType != nil {
		conditions = append(conditions, fmt.Sprintf("target_type = $%d", argIndex))
		args = append(args, *filter.TargetType)
		argIndex++
	}
	if filter.TargetID != nil {
		conditions = append(conditions, fmt.Sprintf("target_id = $%d", argIndex))
		args = append(args, *filter.TargetID)
		argIndex++
	}
	if filter.RiskClass != nil {
		conditions = append(conditions, fmt.Sprintf("risk_class = $%d", argIndex))
		args = append(args, *filter.RiskClass)
		argIndex++
	}
	if filter.SLABreachedOnly != nil && *filter.SLABreachedOnly {
		conditions = append(conditions, "sla_breach_at <= NOW() AND status = 'pending'")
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

	// Filter by roles that can check (for approval queue)
	if len(filter.AssignedToRoles) > 0 {
		// This is a simplified version - in production, you'd join with a policy table
		// For now, we just filter by pending status
		conditions = append(conditions, "status = 'pending'")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count query
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM action_request %s", whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count action requests: %w", err)
	}

	if total == 0 {
		return []ActionRequest{}, 0, nil
	}

	// Data query
	query := fmt.Sprintf(`
		SELECT id, request_id, action_id, module, description, risk_class,
			maker_id, maker_email, maker_roles, submitted_at, step_up_verified,
			checker_id, checker_email, checker_roles, decided_at,
			target_type, target_id, before_state, after_state,
			reason_code, reason_text, request_ip, request_id_header, user_agent,
			sla_minutes, sla_breach_at, escalated_to, escalated_at,
			status, failure_reason,
			effect_applied, effect_applied_at, effect_error,
			metadata, created_at, updated_at
		FROM action_request
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("query action requests: %w", err)
	}
	defer rows.Close()

	var requests []ActionRequest
	for rows.Next() {
		req, err := s.scanRow(rows)
		if err != nil {
			return nil, 0, err
		}
		requests = append(requests, *req)
	}

	return requests, total, rows.Err()
}

// approve updates an action request to approved status.
func (s *Service) approve(ctx context.Context, requestID string, params ApproveParams) (*ActionRequest, error) {
	checkerRolesJSON, _ := json.Marshal(params.CheckerRoles)

	query := `
		UPDATE action_request
		SET status = 'approved',
			checker_id = $2,
			checker_email = $3,
			checker_roles = $4,
			decided_at = NOW(),
			updated_at = NOW()
		WHERE request_id = $1
		RETURNING id, request_id, action_id, module, description, risk_class,
			maker_id, maker_email, maker_roles, submitted_at, step_up_verified,
			checker_id, checker_email, checker_roles, decided_at,
			target_type, target_id, before_state, after_state,
			reason_code, reason_text, request_ip, request_id_header, user_agent,
			sla_minutes, sla_breach_at, escalated_to, escalated_at,
			status, failure_reason,
			effect_applied, effect_applied_at, effect_error,
			metadata, created_at, updated_at
	`

	return s.scanRow(s.db.QueryRowContext(ctx, query, requestID, params.CheckerID, params.CheckerEmail, checkerRolesJSON))
}

// decline updates an action request to declined status.
func (s *Service) decline(ctx context.Context, requestID string, params DeclineParams) (*ActionRequest, error) {
	checkerRolesJSON, _ := json.Marshal(params.CheckerRoles)

	query := `
		UPDATE action_request
		SET status = 'declined',
			checker_id = $2,
			checker_email = $3,
			checker_roles = $4,
			decided_at = NOW(),
			failure_reason = $5,
			updated_at = NOW()
		WHERE request_id = $1
		RETURNING id, request_id, action_id, module, description, risk_class,
			maker_id, maker_email, maker_roles, submitted_at, step_up_verified,
			checker_id, checker_email, checker_roles, decided_at,
			target_type, target_id, before_state, after_state,
			reason_code, reason_text, request_ip, request_id_header, user_agent,
			sla_minutes, sla_breach_at, escalated_to, escalated_at,
			status, failure_reason,
			effect_applied, effect_applied_at, effect_error,
			metadata, created_at, updated_at
	`

	return s.scanRow(s.db.QueryRowContext(ctx, query, requestID, params.CheckerID, params.CheckerEmail, checkerRolesJSON, params.DeclineReason))
}

// cancel cancels an action request (only by maker, only if pending).
func (s *Service) cancel(ctx context.Context, requestID string, makerID string) (*ActionRequest, error) {
	query := `
		UPDATE action_request
		SET status = 'cancelled',
			updated_at = NOW()
		WHERE request_id = $1 AND maker_id = $2 AND status = 'pending'
		RETURNING id, request_id, action_id, module, description, risk_class,
			maker_id, maker_email, maker_roles, submitted_at, step_up_verified,
			checker_id, checker_email, checker_roles, decided_at,
			target_type, target_id, before_state, after_state,
			reason_code, reason_text, request_ip, request_id_header, user_agent,
			sla_minutes, sla_breach_at, escalated_to, escalated_at,
			status, failure_reason,
			effect_applied, effect_applied_at, effect_error,
			metadata, created_at, updated_at
	`

	return s.scanRow(s.db.QueryRowContext(ctx, query, requestID, makerID))
}

// markEffectApplied records that the action effect has been applied.
func (s *Service) markEffectApplied(ctx context.Context, requestID string, success bool, errMsg *string) (*ActionRequest, error) {
	query := `
		UPDATE action_request
		SET effect_applied = $2,
			effect_applied_at = CASE WHEN $2 THEN NOW() ELSE NULL END,
			effect_error = $3,
			updated_at = NOW()
		WHERE request_id = $1
		RETURNING id, request_id, action_id, module, description, risk_class,
			maker_id, maker_email, maker_roles, submitted_at, step_up_verified,
			checker_id, checker_email, checker_roles, decided_at,
			target_type, target_id, before_state, after_state,
			reason_code, reason_text, request_ip, request_id_header, user_agent,
			sla_minutes, sla_breach_at, escalated_to, escalated_at,
			status, failure_reason,
			effect_applied, effect_applied_at, effect_error,
			metadata, created_at, updated_at
	`

	return s.scanRow(s.db.QueryRowContext(ctx, query, requestID, success, errMsg))
}

// scanRow scans a single row into an ActionRequest.
func (s *Service) scanRow(scanner interface {
	Scan(...any) error
}) (*ActionRequest, error) {
	var req ActionRequest
	var checkerID, checkerEmail, targetID, slaBreachAt, escalatedTo, failureReason, effectError sql.NullString
	var decidedAt, escalatedAt, effectAppliedAt sql.NullTime
	var makerRoles, checkerRoles []byte
	var effectApplied bool
	var metadata []byte

	err := scanner.Scan(
		&req.ID,
		&req.RequestID,
		&req.ActionID,
		&req.Module,
		&req.Description,
		&req.RiskClass,
		&req.MakerID,
		&req.MakerEmail,
		&makerRoles,
		&req.SubmittedAt,
		&req.StepUpVerified,
		&checkerID,
		&checkerEmail,
		&checkerRoles,
		&decidedAt,
		&req.TargetType,
		&targetID,
		&req.BeforeState,
		&req.AfterState,
		&req.ReasonCode,
		&req.ReasonText,
		&req.RequestIP,
		&req.RequestID,
		&req.UserAgent,
		&req.SLAMinutes,
		&slaBreachAt,
		&escalatedTo,
		&escalatedAt,
		&req.Status,
		&failureReason,
		&effectApplied,
		&effectAppliedAt,
		&effectError,
		&metadata,
		&req.CreatedAt,
		&req.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("scan action request: %w", err)
	}

	// Set nullable fields
	if checkerID.Valid {
		req.CheckerID = &checkerID.String
	}
	if checkerEmail.Valid {
		req.CheckerEmail = &checkerEmail.String
	}
	if decidedAt.Valid {
		req.DecidedAt = &decidedAt.Time
	}
	if targetID.Valid {
		req.TargetID = &targetID.String
	}
	if slaBreachAt.Valid {
		if t, err := parseTimestamp(slaBreachAt.String); err == nil {
			req.SLABreachAt = &t
		}
	}
	if escalatedTo.Valid {
		req.EscalatedTo = &escalatedTo.String
	}
	if escalatedAt.Valid {
		req.EscalatedAt = &escalatedAt.Time
	}
	if failureReason.Valid {
		req.FailureReason = &failureReason.String
	}
	req.EffectApplied = effectApplied
	if effectAppliedAt.Valid {
		req.EffectAppliedAt = &effectAppliedAt.Time
	}
	if effectError.Valid {
		req.EffectError = &effectError.String
	}
	if len(makerRoles) > 0 {
		json.Unmarshal(makerRoles, &req.MakerRoles)
	}
	if len(checkerRoles) > 0 {
		json.Unmarshal(checkerRoles, &req.CheckerRoles)
	}
	if len(metadata) > 0 {
		req.Metadata = metadata
	}

	return &req, nil
}

// parseTimestamp is a helper to parse timestamp strings.
func parseTimestamp(s string) (time.Time, error) {
	// Try various PostgreSQL timestamp formats
	formats := []string{
		"2006-01-02 15:04:05.999999-07",
		"2006-01-02 15:04:05.999999-07:00",
		"2006-01-02 15:04:05-07",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05",
		time.RFC3339,
		time.RFC3339Nano,
	}

	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse timestamp: %s", s)
}
