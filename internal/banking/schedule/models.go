package schedule

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// ScheduleStatus represents the status of a schedule.
type ScheduleStatus string

const (
	ScheduleStatusActive ScheduleStatus = "active"
	ScheduleStatusPaused ScheduleStatus = "paused"
)

// ScheduleTrigger represents the trigger type for a schedule.
type ScheduleTrigger string

const (
	ScheduleTriggerCron        ScheduleTrigger = "cron"
	ScheduleTriggerTransaction ScheduleTrigger = "transaction"
	ScheduleTriggerBalance     ScheduleTrigger = "balance"
	ScheduleTriggerManual      ScheduleTrigger = "manual"
)

// ScheduleFrequency represents the frequency of a cron schedule.
type ScheduleFrequency string

const (
	ScheduleFrequencyDaily   ScheduleFrequency = "daily"
	ScheduleFrequencyWeekly  ScheduleFrequency = "weekly"
	ScheduleFrequencyMonthly ScheduleFrequency = "monthly"
)

// OwnerType represents the type of schedule owner.
type OwnerType string

const (
	OwnerTypeCustomer OwnerType = "customer"
	OwnerTypeBusiness OwnerType = "business"
)

// ExecutionStatus represents the status of a schedule execution.
type ExecutionStatus string

const (
	ExecutionStatusPending   ExecutionStatus = "pending"
	ExecutionStatusRunning   ExecutionStatus = "running"
	ExecutionStatusCompleted ExecutionStatus = "completed"
	ExecutionStatusFailed    ExecutionStatus = "failed"
)

// Schedule represents a recurring/scheduled transaction.
type Schedule struct {
	ID              int64              `json:"id"`
	OwnerID         string             `json:"owner_id"`
	OwnerType       OwnerType          `json:"owner_type"`
	Category        string             `json:"category"`
	Status          ScheduleStatus     `json:"status"`
	Trigger         ScheduleTrigger    `json:"trigger"`
	Frequency       *ScheduleFrequency `json:"frequency,omitempty"`
	DayOfWeek       *int               `json:"day_of_week,omitempty"`
	DayOfMonth      *int               `json:"day_of_month,omitempty"`
	TimeOfDay       *string            `json:"time_of_day,omitempty"`
	NextExecutionAt *time.Time         `json:"next_execution_at,omitempty"`
	LastExecutionAt *time.Time         `json:"last_execution_at,omitempty"`
	Config          json.RawMessage    `json:"config,omitempty"`
	Version         int                `json:"version"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`
	DeletedAt       *time.Time         `json:"deleted_at,omitempty"`
}

// Execution represents a single execution of a schedule.
type Execution struct {
	ID            int64           `json:"id"`
	ScheduleID    int64           `json:"schedule_id"`
	TransactionID *string         `json:"transaction_id,omitempty"`
	ExecutionTime time.Time       `json:"execution_time"`
	Amount        decimal.Decimal `json:"amount"`
	Status        ExecutionStatus `json:"status"`
	FailureReason *string         `json:"failure_reason,omitempty"`
	Attempts      int             `json:"attempts"`
	CompletedAt   *time.Time      `json:"completed_at,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
}

// CreateParams contains parameters for creating a schedule.
type CreateParams struct {
	OwnerID    string             `json:"owner_id" validate:"required"`
	OwnerType  OwnerType          `json:"owner_type" validate:"required,oneof=customer business"`
	Category   string             `json:"category" validate:"required"`
	Trigger    ScheduleTrigger    `json:"trigger" validate:"required,oneof=cron transaction balance manual"`
	Frequency  *ScheduleFrequency `json:"frequency,omitempty"`
	DayOfWeek  *int               `json:"day_of_week,omitempty"`
	DayOfMonth *int               `json:"day_of_month,omitempty"`
	TimeOfDay  *string            `json:"time_of_day,omitempty"`
	Config     json.RawMessage    `json:"config,omitempty"`
}

// UpdateParams contains parameters for updating a schedule.
type UpdateParams struct {
	Frequency  *ScheduleFrequency `json:"frequency,omitempty"`
	DayOfWeek  *int               `json:"day_of_week,omitempty"`
	DayOfMonth *int               `json:"day_of_month,omitempty"`
	TimeOfDay  *string            `json:"time_of_day,omitempty"`
	Config     json.RawMessage    `json:"config,omitempty"`
	Version    int                `json:"version" validate:"required"`
}

// Filter contains filters for listing schedules.
type Filter struct {
	OwnerID   *string          `json:"owner_id,omitempty"`
	OwnerType *OwnerType       `json:"owner_type,omitempty"`
	Category  *string          `json:"category,omitempty"`
	Status    *ScheduleStatus  `json:"status,omitempty"`
	Trigger   *ScheduleTrigger `json:"trigger,omitempty"`
	Page      int              `json:"page"`
	PerPage   int              `json:"per_page"`
}

// DefaultFilter returns a filter with default pagination values.
func DefaultFilter() Filter {
	return Filter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f Filter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f Filter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// ExecutionFilter contains filters for listing executions.
type ExecutionFilter struct {
	ScheduleID *int64           `json:"schedule_id,omitempty"`
	Status     *ExecutionStatus `json:"status,omitempty"`
	FromDate   *time.Time       `json:"from_date,omitempty"`
	ToDate     *time.Time       `json:"to_date,omitempty"`
	Page       int              `json:"page"`
	PerPage    int              `json:"per_page"`
}

// DefaultExecutionFilter returns a filter with default pagination values.
func DefaultExecutionFilter() ExecutionFilter {
	return ExecutionFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f ExecutionFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f ExecutionFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}
