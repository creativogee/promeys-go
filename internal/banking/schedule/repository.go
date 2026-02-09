package schedule

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// createSchedule creates a new schedule.
func (s *Service) createSchedule(ctx context.Context, params CreateParams, nextExecution *time.Time) (*Schedule, error) {
	ownerCol := s.getOwnerColumn(params.OwnerType)

	query := fmt.Sprintf(`
		INSERT INTO schedule (
			%s, category, status, trigger, frequency,
			day_of_week, day_of_month, time_of_day,
			next_execution_at, config, version
		) VALUES ($1, $2, 'active', $3, $4, $5, $6, $7, $8, $9, 1)
		RETURNING id, %s, category, status, trigger, frequency,
			day_of_week, day_of_month, time_of_day,
			next_execution_at, last_execution_at, config, version,
			created_at, updated_at, deleted_at
	`, ownerCol, ownerCol)

	var sch Schedule
	err := s.db.QueryRowContext(ctx, query,
		params.OwnerID,
		params.Category,
		params.Trigger,
		params.Frequency,
		params.DayOfWeek,
		params.DayOfMonth,
		params.TimeOfDay,
		nextExecution,
		params.Config,
	).Scan(
		&sch.ID,
		&sch.OwnerID,
		&sch.Category,
		&sch.Status,
		&sch.Trigger,
		&sch.Frequency,
		&sch.DayOfWeek,
		&sch.DayOfMonth,
		&sch.TimeOfDay,
		&sch.NextExecutionAt,
		&sch.LastExecutionAt,
		&sch.Config,
		&sch.Version,
		&sch.CreatedAt,
		&sch.UpdatedAt,
		&sch.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	sch.OwnerType = params.OwnerType
	return &sch, nil
}

// getScheduleByID retrieves a schedule by ID.
func (s *Service) getScheduleByID(ctx context.Context, id int64, ownerType OwnerType) (*Schedule, error) {
	ownerCol := s.getOwnerColumn(ownerType)

	query := fmt.Sprintf(`
		SELECT id, %s, category, status, trigger, frequency,
			day_of_week, day_of_month, time_of_day,
			next_execution_at, last_execution_at, config, version,
			created_at, updated_at, deleted_at
		FROM schedule
		WHERE id = $1 AND %s IS NOT NULL AND deleted_at IS NULL
	`, ownerCol, ownerCol)

	var sch Schedule
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&sch.ID,
		&sch.OwnerID,
		&sch.Category,
		&sch.Status,
		&sch.Trigger,
		&sch.Frequency,
		&sch.DayOfWeek,
		&sch.DayOfMonth,
		&sch.TimeOfDay,
		&sch.NextExecutionAt,
		&sch.LastExecutionAt,
		&sch.Config,
		&sch.Version,
		&sch.CreatedAt,
		&sch.UpdatedAt,
		&sch.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	sch.OwnerType = ownerType
	return &sch, nil
}

// listSchedules lists schedules with filters.
func (s *Service) listSchedules(ctx context.Context, filter Filter) ([]Schedule, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	// Always exclude deleted
	conditions = append(conditions, "deleted_at IS NULL")

	if filter.OwnerID != nil && filter.OwnerType != nil {
		ownerCol := s.getOwnerColumn(*filter.OwnerType)
		conditions = append(conditions, fmt.Sprintf("%s = $%d", ownerCol, argIndex))
		args = append(args, *filter.OwnerID)
		argIndex++
	}

	if filter.Category != nil {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argIndex))
		args = append(args, *filter.Category)
		argIndex++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}

	if filter.Trigger != nil {
		conditions = append(conditions, fmt.Sprintf("trigger = $%d", argIndex))
		args = append(args, *filter.Trigger)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM schedule %s", whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []Schedule{}, 0, nil
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, customer_id, business_id, category, status, trigger, frequency,
			day_of_week, day_of_month, time_of_day,
			next_execution_at, last_execution_at, config, version,
			created_at, updated_at, deleted_at
		FROM schedule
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

	var schedules []Schedule
	for rows.Next() {
		var sch Schedule
		var customerID, businessID sql.NullString
		if err := rows.Scan(
			&sch.ID,
			&customerID,
			&businessID,
			&sch.Category,
			&sch.Status,
			&sch.Trigger,
			&sch.Frequency,
			&sch.DayOfWeek,
			&sch.DayOfMonth,
			&sch.TimeOfDay,
			&sch.NextExecutionAt,
			&sch.LastExecutionAt,
			&sch.Config,
			&sch.Version,
			&sch.CreatedAt,
			&sch.UpdatedAt,
			&sch.DeletedAt,
		); err != nil {
			return nil, 0, err
		}

		if customerID.Valid {
			sch.OwnerID = customerID.String
			sch.OwnerType = OwnerTypeCustomer
		} else if businessID.Valid {
			sch.OwnerID = businessID.String
			sch.OwnerType = OwnerTypeBusiness
		}

		schedules = append(schedules, sch)
	}

	return schedules, total, rows.Err()
}

// updateSchedule updates a schedule with optimistic locking.
func (s *Service) updateSchedule(ctx context.Context, id int64, ownerType OwnerType, params UpdateParams) (*Schedule, error) {
	ownerCol := s.getOwnerColumn(ownerType)

	query := fmt.Sprintf(`
		UPDATE schedule
		SET frequency = COALESCE($2, frequency),
			day_of_week = COALESCE($3, day_of_week),
			day_of_month = COALESCE($4, day_of_month),
			time_of_day = COALESCE($5, time_of_day),
			config = COALESCE($6, config),
			version = version + 1,
			updated_at = NOW()
		WHERE id = $1 AND %s IS NOT NULL AND deleted_at IS NULL AND version = $7
		RETURNING id, %s, category, status, trigger, frequency,
			day_of_week, day_of_month, time_of_day,
			next_execution_at, last_execution_at, config, version,
			created_at, updated_at, deleted_at
	`, ownerCol, ownerCol)

	var sch Schedule
	err := s.db.QueryRowContext(ctx, query,
		id,
		params.Frequency,
		params.DayOfWeek,
		params.DayOfMonth,
		params.TimeOfDay,
		params.Config,
		params.Version,
	).Scan(
		&sch.ID,
		&sch.OwnerID,
		&sch.Category,
		&sch.Status,
		&sch.Trigger,
		&sch.Frequency,
		&sch.DayOfWeek,
		&sch.DayOfMonth,
		&sch.TimeOfDay,
		&sch.NextExecutionAt,
		&sch.LastExecutionAt,
		&sch.Config,
		&sch.Version,
		&sch.CreatedAt,
		&sch.UpdatedAt,
		&sch.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Check if it's a version conflict or not found
			existing, getErr := s.getScheduleByID(ctx, id, ownerType)
			if getErr != nil {
				return nil, ErrNotFound
			}
			if existing.Version != params.Version {
				return nil, ErrVersionConflict
			}
			return nil, ErrNotFound
		}
		return nil, err
	}

	sch.OwnerType = ownerType
	return &sch, nil
}

// updateStatus updates the status of a schedule.
func (s *Service) updateStatus(ctx context.Context, id int64, ownerType OwnerType, status ScheduleStatus) error {
	ownerCol := s.getOwnerColumn(ownerType)

	query := fmt.Sprintf(`
		UPDATE schedule
		SET status = $2, updated_at = NOW()
		WHERE id = $1 AND %s IS NOT NULL AND deleted_at IS NULL
	`, ownerCol)

	result, err := s.db.ExecContext(ctx, query, id, status)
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

// updateNextExecution updates the next execution time.
func (s *Service) updateNextExecution(ctx context.Context, id int64, ownerType OwnerType, nextExecution *time.Time) error {
	ownerCol := s.getOwnerColumn(ownerType)

	query := fmt.Sprintf(`
		UPDATE schedule
		SET next_execution_at = $2, updated_at = NOW()
		WHERE id = $1 AND %s IS NOT NULL AND deleted_at IS NULL
	`, ownerCol)

	_, err := s.db.ExecContext(ctx, query, id, nextExecution)
	return err
}

// updateExecutionTimes updates last and next execution times.
func (s *Service) updateExecutionTimes(ctx context.Context, id int64, ownerType OwnerType, lastExecution, nextExecution *time.Time) error {
	ownerCol := s.getOwnerColumn(ownerType)

	query := fmt.Sprintf(`
		UPDATE schedule
		SET last_execution_at = $2, next_execution_at = $3, updated_at = NOW()
		WHERE id = $1 AND %s IS NOT NULL AND deleted_at IS NULL
	`, ownerCol)

	_, err := s.db.ExecContext(ctx, query, id, lastExecution, nextExecution)
	return err
}

// softDeleteSchedule soft deletes a schedule.
func (s *Service) softDeleteSchedule(ctx context.Context, id int64, ownerType OwnerType) error {
	ownerCol := s.getOwnerColumn(ownerType)

	query := fmt.Sprintf(`
		UPDATE schedule
		SET deleted_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND %s IS NOT NULL AND deleted_at IS NULL
	`, ownerCol)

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

// getDueSchedules retrieves schedules that are due for execution.
func (s *Service) getDueSchedules(ctx context.Context) ([]Schedule, error) {
	query := `
		SELECT id, customer_id, business_id, category, status, trigger, frequency,
			day_of_week, day_of_month, time_of_day,
			next_execution_at, last_execution_at, config, version,
			created_at, updated_at, deleted_at
		FROM schedule
		WHERE trigger = 'cron'
			AND status = 'active'
			AND deleted_at IS NULL
			AND next_execution_at IS NOT NULL
			AND next_execution_at <= NOW()
		ORDER BY next_execution_at ASC
		LIMIT 100
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []Schedule
	for rows.Next() {
		var sch Schedule
		var customerID, businessID sql.NullString
		if err := rows.Scan(
			&sch.ID,
			&customerID,
			&businessID,
			&sch.Category,
			&sch.Status,
			&sch.Trigger,
			&sch.Frequency,
			&sch.DayOfWeek,
			&sch.DayOfMonth,
			&sch.TimeOfDay,
			&sch.NextExecutionAt,
			&sch.LastExecutionAt,
			&sch.Config,
			&sch.Version,
			&sch.CreatedAt,
			&sch.UpdatedAt,
			&sch.DeletedAt,
		); err != nil {
			return nil, err
		}

		if customerID.Valid {
			sch.OwnerID = customerID.String
			sch.OwnerType = OwnerTypeCustomer
		} else if businessID.Valid {
			sch.OwnerID = businessID.String
			sch.OwnerType = OwnerTypeBusiness
		}

		schedules = append(schedules, sch)
	}

	return schedules, rows.Err()
}

// createExecution creates an execution record.
func (s *Service) createExecution(ctx context.Context, exec *Execution) error {
	query := `
		INSERT INTO schedule_execution (
			schedule_id, reference, execution_time, amount,
			status, failure_reason, attempts
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	err := s.db.QueryRowContext(ctx, query,
		exec.ScheduleID,
		exec.TransactionID,
		exec.ExecutionTime,
		exec.Amount,
		exec.Status,
		exec.FailureReason,
		exec.Attempts,
	).Scan(&exec.ID, &exec.CreatedAt)

	return err
}

// updateExecution updates an execution record.
func (s *Service) updateExecution(ctx context.Context, id int64, status ExecutionStatus, failureReason *string) error {
	var completedAt *time.Time
	if status == ExecutionStatusCompleted || status == ExecutionStatusFailed {
		now := time.Now()
		completedAt = &now
	}

	query := `
		UPDATE schedule_execution
		SET status = $2, failure_reason = $3, completed_at = $4
		WHERE id = $1
	`

	result, err := s.db.ExecContext(ctx, query, id, status, failureReason, completedAt)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrExecutionNotFound
	}

	return nil
}

// listExecutions lists executions with filters.
func (s *Service) listExecutions(ctx context.Context, filter ExecutionFilter) ([]Execution, int64, error) {
	var conditions []string
	var args []any
	argIndex := 1

	if filter.ScheduleID != nil {
		conditions = append(conditions, fmt.Sprintf("schedule_id = $%d", argIndex))
		args = append(args, *filter.ScheduleID)
		argIndex++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}

	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("execution_time >= $%d", argIndex))
		args = append(args, *filter.FromDate)
		argIndex++
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("execution_time <= $%d", argIndex))
		args = append(args, *filter.ToDate)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM schedule_execution %s", whereClause)
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []Execution{}, 0, nil
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, schedule_id, reference, execution_time, amount,
			status, failure_reason, attempts, completed_at, created_at
		FROM schedule_execution
		%s
		ORDER BY execution_time DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var executions []Execution
	for rows.Next() {
		var exec Execution
		var amount decimal.NullDecimal
		if err := rows.Scan(
			&exec.ID,
			&exec.ScheduleID,
			&exec.TransactionID,
			&exec.ExecutionTime,
			&amount,
			&exec.Status,
			&exec.FailureReason,
			&exec.Attempts,
			&exec.CompletedAt,
			&exec.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		if amount.Valid {
			exec.Amount = amount.Decimal
		}
		executions = append(executions, exec)
	}

	return executions, total, rows.Err()
}

// Helper methods

func (s *Service) getOwnerColumn(ownerType OwnerType) string {
	if ownerType == OwnerTypeBusiness {
		return "business_id"
	}
	return "customer_id"
}
