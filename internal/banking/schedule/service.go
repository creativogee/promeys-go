package schedule

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides schedule management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new schedule service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// Create creates a new schedule.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Schedule, error) {
	// Validate parameters
	if err := s.validateCreateParams(params); err != nil {
		return nil, err
	}

	// Calculate next execution time for cron schedules
	var nextExecution *time.Time
	if params.Trigger == ScheduleTriggerCron && params.Frequency != nil {
		next := s.calculateNextExecution(params.Frequency, params.DayOfWeek, params.DayOfMonth, params.TimeOfDay)
		nextExecution = &next
	}

	schedule, err := s.createSchedule(ctx, params, nextExecution)
	if err != nil {
		return nil, fmt.Errorf("create schedule: %w", err)
	}

	s.logger.Info("schedule created",
		zap.Int64("id", schedule.ID),
		zap.String("owner_id", params.OwnerID),
		zap.String("owner_type", string(params.OwnerType)),
		zap.String("category", params.Category),
		zap.String("trigger", string(params.Trigger)),
	)

	return schedule, nil
}

// Get retrieves a schedule by ID.
func (s *Service) Get(ctx context.Context, id int64, ownerType OwnerType) (*Schedule, error) {
	schedule, err := s.getScheduleByID(ctx, id, ownerType)
	if err != nil {
		return nil, fmt.Errorf("get schedule: %w", err)
	}
	return schedule, nil
}

// List lists schedules with filters.
func (s *Service) List(ctx context.Context, filter Filter) ([]Schedule, int64, error) {
	schedules, total, err := s.listSchedules(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list schedules: %w", err)
	}
	return schedules, total, nil
}

// ListCustomerSchedules lists schedules for a customer.
func (s *Service) ListCustomerSchedules(ctx context.Context, customerID string, filter Filter) ([]Schedule, int64, error) {
	filter.OwnerID = &customerID
	ownerType := OwnerTypeCustomer
	filter.OwnerType = &ownerType

	schedules, total, err := s.listSchedules(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list customer schedules: %w", err)
	}
	return schedules, total, nil
}

// ListBusinessSchedules lists schedules for a business.
func (s *Service) ListBusinessSchedules(ctx context.Context, businessID string, filter Filter) ([]Schedule, int64, error) {
	filter.OwnerID = &businessID
	ownerType := OwnerTypeBusiness
	filter.OwnerType = &ownerType

	schedules, total, err := s.listSchedules(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list business schedules: %w", err)
	}
	return schedules, total, nil
}

// Update updates a schedule.
func (s *Service) Update(ctx context.Context, id int64, ownerType OwnerType, params UpdateParams) (*Schedule, error) {
	// Validate parameters
	if params.DayOfWeek != nil {
		if *params.DayOfWeek < 0 || *params.DayOfWeek > 6 {
			return nil, ErrInvalidDayOfWeek
		}
	}
	if params.DayOfMonth != nil {
		if *params.DayOfMonth < 1 || *params.DayOfMonth > 31 {
			return nil, ErrInvalidDayOfMonth
		}
	}
	if params.TimeOfDay != nil {
		if !isValidTimeOfDay(*params.TimeOfDay) {
			return nil, ErrInvalidTimeOfDay
		}
	}

	schedule, err := s.updateSchedule(ctx, id, ownerType, params)
	if err != nil {
		return nil, fmt.Errorf("update schedule: %w", err)
	}

	// Recalculate next execution if frequency parameters changed
	if schedule.Trigger == ScheduleTriggerCron && schedule.Frequency != nil {
		next := s.calculateNextExecution(schedule.Frequency, schedule.DayOfWeek, schedule.DayOfMonth, schedule.TimeOfDay)
		if err := s.updateNextExecution(ctx, id, ownerType, &next); err != nil {
			return nil, fmt.Errorf("update next execution: %w", err)
		}
		schedule.NextExecutionAt = &next
	}

	s.logger.Info("schedule updated",
		zap.Int64("id", id),
		zap.Int("version", schedule.Version),
	)

	return schedule, nil
}

// Pause pauses an active schedule.
func (s *Service) Pause(ctx context.Context, id int64, ownerType OwnerType) error {
	schedule, err := s.getScheduleByID(ctx, id, ownerType)
	if err != nil {
		return fmt.Errorf("get schedule: %w", err)
	}

	if schedule.Status == ScheduleStatusPaused {
		return ErrAlreadyPaused
	}

	if err := s.updateStatus(ctx, id, ownerType, ScheduleStatusPaused); err != nil {
		return fmt.Errorf("pause schedule: %w", err)
	}

	s.logger.Info("schedule paused",
		zap.Int64("id", id),
	)

	return nil
}

// Resume resumes a paused schedule.
func (s *Service) Resume(ctx context.Context, id int64, ownerType OwnerType) error {
	schedule, err := s.getScheduleByID(ctx, id, ownerType)
	if err != nil {
		return fmt.Errorf("get schedule: %w", err)
	}

	if schedule.Status == ScheduleStatusActive {
		return ErrAlreadyActive
	}

	if err := s.updateStatus(ctx, id, ownerType, ScheduleStatusActive); err != nil {
		return fmt.Errorf("resume schedule: %w", err)
	}

	// Recalculate next execution for cron schedules
	if schedule.Trigger == ScheduleTriggerCron && schedule.Frequency != nil {
		next := s.calculateNextExecution(schedule.Frequency, schedule.DayOfWeek, schedule.DayOfMonth, schedule.TimeOfDay)
		if err := s.updateNextExecution(ctx, id, ownerType, &next); err != nil {
			return fmt.Errorf("update next execution: %w", err)
		}
	}

	s.logger.Info("schedule resumed",
		zap.Int64("id", id),
	)

	return nil
}

// Cancel soft deletes a schedule.
func (s *Service) Cancel(ctx context.Context, id int64, ownerType OwnerType) error {
	if err := s.softDeleteSchedule(ctx, id, ownerType); err != nil {
		return fmt.Errorf("cancel schedule: %w", err)
	}

	s.logger.Info("schedule cancelled",
		zap.Int64("id", id),
	)

	return nil
}

// GetDueSchedules retrieves schedules that are due for execution.
// Used by background worker.
func (s *Service) GetDueSchedules(ctx context.Context) ([]Schedule, error) {
	schedules, err := s.getDueSchedules(ctx)
	if err != nil {
		return nil, fmt.Errorf("get due schedules: %w", err)
	}
	return schedules, nil
}

// RecordExecution records a schedule execution.
func (s *Service) RecordExecution(ctx context.Context, execution *Execution) error {
	if err := s.createExecution(ctx, execution); err != nil {
		return fmt.Errorf("record execution: %w", err)
	}

	s.logger.Info("execution recorded",
		zap.Int64("schedule_id", execution.ScheduleID),
		zap.String("status", string(execution.Status)),
	)

	return nil
}

// UpdateExecution updates an execution record.
func (s *Service) UpdateExecution(ctx context.Context, id int64, status ExecutionStatus, failureReason *string) error {
	if err := s.updateExecution(ctx, id, status, failureReason); err != nil {
		return fmt.Errorf("update execution: %w", err)
	}
	return nil
}

// ListExecutions lists executions for a schedule.
func (s *Service) ListExecutions(ctx context.Context, scheduleID int64, filter ExecutionFilter) ([]Execution, int64, error) {
	filter.ScheduleID = &scheduleID
	executions, total, err := s.listExecutions(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list executions: %w", err)
	}
	return executions, total, nil
}

// MarkExecuted updates the last execution time and calculates next execution.
func (s *Service) MarkExecuted(ctx context.Context, id int64, ownerType OwnerType) error {
	schedule, err := s.getScheduleByID(ctx, id, ownerType)
	if err != nil {
		return fmt.Errorf("get schedule: %w", err)
	}

	now := time.Now()
	var nextExecution *time.Time

	if schedule.Trigger == ScheduleTriggerCron && schedule.Frequency != nil {
		next := s.calculateNextExecution(schedule.Frequency, schedule.DayOfWeek, schedule.DayOfMonth, schedule.TimeOfDay)
		nextExecution = &next
	}

	if err := s.updateExecutionTimes(ctx, id, ownerType, &now, nextExecution); err != nil {
		return fmt.Errorf("update execution times: %w", err)
	}

	return nil
}

// validateCreateParams validates create parameters.
func (s *Service) validateCreateParams(params CreateParams) error {
	if params.Trigger == ScheduleTriggerCron {
		if params.Frequency == nil {
			return ErrInvalidFrequency
		}

		switch *params.Frequency {
		case ScheduleFrequencyWeekly:
			if params.DayOfWeek == nil {
				return ErrInvalidDayOfWeek
			}
			if *params.DayOfWeek < 0 || *params.DayOfWeek > 6 {
				return ErrInvalidDayOfWeek
			}
		case ScheduleFrequencyMonthly:
			if params.DayOfMonth == nil {
				return ErrInvalidDayOfMonth
			}
			if *params.DayOfMonth < 1 || *params.DayOfMonth > 31 {
				return ErrInvalidDayOfMonth
			}
		}

		if params.TimeOfDay != nil && !isValidTimeOfDay(*params.TimeOfDay) {
			return ErrInvalidTimeOfDay
		}
	}

	return nil
}

// calculateNextExecution calculates the next execution time based on frequency.
func (s *Service) calculateNextExecution(frequency *ScheduleFrequency, dayOfWeek, dayOfMonth *int, timeOfDay *string) time.Time {
	now := time.Now()

	// Parse time of day
	hour, minute := 0, 0
	if timeOfDay != nil {
		fmt.Sscanf(*timeOfDay, "%d:%d", &hour, &minute)
	}

	switch *frequency {
	case ScheduleFrequencyDaily:
		next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
		if next.Before(now) {
			next = next.AddDate(0, 0, 1)
		}
		return next

	case ScheduleFrequencyWeekly:
		dow := 0
		if dayOfWeek != nil {
			dow = *dayOfWeek
		}

		next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
		daysUntil := (dow - int(now.Weekday()) + 7) % 7
		if daysUntil == 0 && next.Before(now) {
			daysUntil = 7
		}
		next = next.AddDate(0, 0, daysUntil)
		return next

	case ScheduleFrequencyMonthly:
		dom := 1
		if dayOfMonth != nil {
			dom = *dayOfMonth
		}

		next := time.Date(now.Year(), now.Month(), dom, hour, minute, 0, 0, now.Location())
		if next.Before(now) {
			next = next.AddDate(0, 1, 0)
		}
		return next
	}

	return now.AddDate(0, 0, 1)
}

// isValidTimeOfDay validates time in HH:MM format.
func isValidTimeOfDay(t string) bool {
	matched, _ := regexp.MatchString(`^([01]?[0-9]|2[0-3]):[0-5][0-9]$`, t)
	return matched
}
