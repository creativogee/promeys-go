package schedule

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for schedule operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new schedule handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// createRequest represents the request body for creating a schedule.
type createRequest struct {
	Category   string           `json:"category"`
	Trigger    string           `json:"trigger"`
	Frequency  *string          `json:"frequency,omitempty"`
	DayOfWeek  *int             `json:"day_of_week,omitempty"`
	DayOfMonth *int             `json:"day_of_month,omitempty"`
	TimeOfDay  *string          `json:"time_of_day,omitempty"`
	Config     *json.RawMessage `json:"config,omitempty"`
}

// updateRequest represents the request body for updating a schedule.
type updateRequest struct {
	Frequency  *string          `json:"frequency,omitempty"`
	DayOfWeek  *int             `json:"day_of_week,omitempty"`
	DayOfMonth *int             `json:"day_of_month,omitempty"`
	TimeOfDay  *string          `json:"time_of_day,omitempty"`
	Config     *json.RawMessage `json:"config,omitempty"`
	Version    int              `json:"version"`
}

// CreateCustomerSchedule handles creating a schedule for a customer.
// POST /api/v1/customers/schedules
func (h *Handler) CreateCustomerSchedule(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var req createRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.Category == "" {
		httputil.BadRequest(w, "category is required")
		return
	}
	if req.Trigger == "" {
		httputil.BadRequest(w, "trigger is required")
		return
	}

	params := CreateParams{
		OwnerID:    userID,
		OwnerType:  OwnerTypeCustomer,
		Category:   req.Category,
		Trigger:    ScheduleTrigger(req.Trigger),
		DayOfWeek:  req.DayOfWeek,
		DayOfMonth: req.DayOfMonth,
		TimeOfDay:  req.TimeOfDay,
	}

	if req.Frequency != nil {
		freq := ScheduleFrequency(*req.Frequency)
		params.Frequency = &freq
	}
	if req.Config != nil {
		params.Config = *req.Config
	}

	schedule, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, schedule)
}

// ListCustomerSchedules handles listing schedules for a customer.
// GET /api/v1/customers/schedules
func (h *Handler) ListCustomerSchedules(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultFilter()
	h.parseFilterParams(r, &filter)

	schedules, total, err := h.service.ListCustomerSchedules(r.Context(), userID, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, schedules, filter.Page, filter.Limit(), total)
}

// GetCustomerSchedule handles getting a customer's schedule.
// GET /api/v1/customers/schedules/{id}
func (h *Handler) GetCustomerSchedule(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id, err := h.parseScheduleID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid schedule ID")
		return
	}

	schedule, err := h.service.Get(r.Context(), id, OwnerTypeCustomer)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// Verify ownership
	if schedule.OwnerID != userID {
		httputil.NotFound(w, "schedule not found")
		return
	}

	httputil.Success(w, schedule)
}

// UpdateCustomerSchedule handles updating a customer's schedule.
// PATCH /api/v1/customers/schedules/{id}
func (h *Handler) UpdateCustomerSchedule(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id, err := h.parseScheduleID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid schedule ID")
		return
	}

	// Verify ownership first
	existing, err := h.service.Get(r.Context(), id, OwnerTypeCustomer)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if existing.OwnerID != userID {
		httputil.NotFound(w, "schedule not found")
		return
	}

	var req updateRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	params := UpdateParams{
		DayOfWeek:  req.DayOfWeek,
		DayOfMonth: req.DayOfMonth,
		TimeOfDay:  req.TimeOfDay,
		Version:    req.Version,
	}
	if req.Frequency != nil {
		freq := ScheduleFrequency(*req.Frequency)
		params.Frequency = &freq
	}
	if req.Config != nil {
		params.Config = *req.Config
	}

	schedule, err := h.service.Update(r.Context(), id, OwnerTypeCustomer, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, schedule)
}

// PauseCustomerSchedule handles pausing a customer's schedule.
// POST /api/v1/customers/schedules/{id}/pause
func (h *Handler) PauseCustomerSchedule(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id, err := h.parseScheduleID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid schedule ID")
		return
	}

	// Verify ownership
	schedule, err := h.service.Get(r.Context(), id, OwnerTypeCustomer)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if schedule.OwnerID != userID {
		httputil.NotFound(w, "schedule not found")
		return
	}

	if err := h.service.Pause(r.Context(), id, OwnerTypeCustomer); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "schedule paused"})
}

// ResumeCustomerSchedule handles resuming a customer's schedule.
// POST /api/v1/customers/schedules/{id}/resume
func (h *Handler) ResumeCustomerSchedule(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id, err := h.parseScheduleID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid schedule ID")
		return
	}

	// Verify ownership
	schedule, err := h.service.Get(r.Context(), id, OwnerTypeCustomer)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if schedule.OwnerID != userID {
		httputil.NotFound(w, "schedule not found")
		return
	}

	if err := h.service.Resume(r.Context(), id, OwnerTypeCustomer); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "schedule resumed"})
}

// CancelCustomerSchedule handles cancelling a customer's schedule.
// DELETE /api/v1/customers/schedules/{id}
func (h *Handler) CancelCustomerSchedule(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id, err := h.parseScheduleID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid schedule ID")
		return
	}

	// Verify ownership
	schedule, err := h.service.Get(r.Context(), id, OwnerTypeCustomer)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if schedule.OwnerID != userID {
		httputil.NotFound(w, "schedule not found")
		return
	}

	if err := h.service.Cancel(r.Context(), id, OwnerTypeCustomer); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "schedule cancelled"})
}

// ListCustomerScheduleExecutions handles listing executions for a customer's schedule.
// GET /api/v1/customers/schedules/{id}/executions
func (h *Handler) ListCustomerScheduleExecutions(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id, err := h.parseScheduleID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid schedule ID")
		return
	}

	// Verify ownership
	schedule, err := h.service.Get(r.Context(), id, OwnerTypeCustomer)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if schedule.OwnerID != userID {
		httputil.NotFound(w, "schedule not found")
		return
	}

	filter := DefaultExecutionFilter()
	h.parseExecutionFilterParams(r, &filter)

	executions, total, err := h.service.ListExecutions(r.Context(), id, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, executions, filter.Page, filter.Limit(), total)
}

// Business schedule handlers

// CreateBusinessSchedule handles creating a schedule for a business.
// POST /api/v1/businesses/schedules
func (h *Handler) CreateBusinessSchedule(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var req createRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.Category == "" {
		httputil.BadRequest(w, "category is required")
		return
	}
	if req.Trigger == "" {
		httputil.BadRequest(w, "trigger is required")
		return
	}

	params := CreateParams{
		OwnerID:    userID,
		OwnerType:  OwnerTypeBusiness,
		Category:   req.Category,
		Trigger:    ScheduleTrigger(req.Trigger),
		DayOfWeek:  req.DayOfWeek,
		DayOfMonth: req.DayOfMonth,
		TimeOfDay:  req.TimeOfDay,
	}

	if req.Frequency != nil {
		freq := ScheduleFrequency(*req.Frequency)
		params.Frequency = &freq
	}
	if req.Config != nil {
		params.Config = *req.Config
	}

	schedule, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, schedule)
}

// ListBusinessSchedules handles listing schedules for a business.
// GET /api/v1/businesses/schedules
func (h *Handler) ListBusinessSchedules(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultFilter()
	h.parseFilterParams(r, &filter)

	schedules, total, err := h.service.ListBusinessSchedules(r.Context(), userID, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, schedules, filter.Page, filter.Limit(), total)
}

// GetBusinessSchedule handles getting a business's schedule.
// GET /api/v1/businesses/schedules/{id}
func (h *Handler) GetBusinessSchedule(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id, err := h.parseScheduleID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid schedule ID")
		return
	}

	schedule, err := h.service.Get(r.Context(), id, OwnerTypeBusiness)
	if err != nil {
		h.handleError(w, err)
		return
	}

	if schedule.OwnerID != userID {
		httputil.NotFound(w, "schedule not found")
		return
	}

	httputil.Success(w, schedule)
}

// UpdateBusinessSchedule handles updating a business's schedule.
// PATCH /api/v1/businesses/schedules/{id}
func (h *Handler) UpdateBusinessSchedule(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id, err := h.parseScheduleID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid schedule ID")
		return
	}

	// Verify ownership
	existing, err := h.service.Get(r.Context(), id, OwnerTypeBusiness)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if existing.OwnerID != userID {
		httputil.NotFound(w, "schedule not found")
		return
	}

	var req updateRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	params := UpdateParams{
		DayOfWeek:  req.DayOfWeek,
		DayOfMonth: req.DayOfMonth,
		TimeOfDay:  req.TimeOfDay,
		Version:    req.Version,
	}
	if req.Frequency != nil {
		freq := ScheduleFrequency(*req.Frequency)
		params.Frequency = &freq
	}
	if req.Config != nil {
		params.Config = *req.Config
	}

	schedule, err := h.service.Update(r.Context(), id, OwnerTypeBusiness, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, schedule)
}

// PauseBusinessSchedule handles pausing a business's schedule.
// POST /api/v1/businesses/schedules/{id}/pause
func (h *Handler) PauseBusinessSchedule(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id, err := h.parseScheduleID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid schedule ID")
		return
	}

	schedule, err := h.service.Get(r.Context(), id, OwnerTypeBusiness)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if schedule.OwnerID != userID {
		httputil.NotFound(w, "schedule not found")
		return
	}

	if err := h.service.Pause(r.Context(), id, OwnerTypeBusiness); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "schedule paused"})
}

// ResumeBusinessSchedule handles resuming a business's schedule.
// POST /api/v1/businesses/schedules/{id}/resume
func (h *Handler) ResumeBusinessSchedule(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id, err := h.parseScheduleID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid schedule ID")
		return
	}

	schedule, err := h.service.Get(r.Context(), id, OwnerTypeBusiness)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if schedule.OwnerID != userID {
		httputil.NotFound(w, "schedule not found")
		return
	}

	if err := h.service.Resume(r.Context(), id, OwnerTypeBusiness); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "schedule resumed"})
}

// CancelBusinessSchedule handles cancelling a business's schedule.
// DELETE /api/v1/businesses/schedules/{id}
func (h *Handler) CancelBusinessSchedule(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id, err := h.parseScheduleID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid schedule ID")
		return
	}

	schedule, err := h.service.Get(r.Context(), id, OwnerTypeBusiness)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if schedule.OwnerID != userID {
		httputil.NotFound(w, "schedule not found")
		return
	}

	if err := h.service.Cancel(r.Context(), id, OwnerTypeBusiness); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "schedule cancelled"})
}

// ListBusinessScheduleExecutions handles listing executions for a business's schedule.
// GET /api/v1/businesses/schedules/{id}/executions
func (h *Handler) ListBusinessScheduleExecutions(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id, err := h.parseScheduleID(r)
	if err != nil {
		httputil.BadRequest(w, "invalid schedule ID")
		return
	}

	schedule, err := h.service.Get(r.Context(), id, OwnerTypeBusiness)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if schedule.OwnerID != userID {
		httputil.NotFound(w, "schedule not found")
		return
	}

	filter := DefaultExecutionFilter()
	h.parseExecutionFilterParams(r, &filter)

	executions, total, err := h.service.ListExecutions(r.Context(), id, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, executions, filter.Page, filter.Limit(), total)
}

// Helper methods

func (h *Handler) parseScheduleID(r *http.Request) (int64, error) {
	idStr := r.PathValue("id")
	return strconv.ParseInt(idStr, 10, 64)
}

func (h *Handler) parseFilterParams(r *http.Request, filter *Filter) {
	if v := r.URL.Query().Get("category"); v != "" {
		filter.Category = &v
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := ScheduleStatus(v)
		filter.Status = &status
	}
	if v := r.URL.Query().Get("trigger"); v != "" {
		trigger := ScheduleTrigger(v)
		filter.Trigger = &trigger
	}
	if v := r.URL.Query().Get("page"); v != "" {
		if page, err := strconv.Atoi(v); err == nil && page > 0 {
			filter.Page = page
		}
	}
	if v := r.URL.Query().Get("per_page"); v != "" {
		if perPage, err := strconv.Atoi(v); err == nil && perPage > 0 {
			filter.PerPage = perPage
		}
	}
}

func (h *Handler) parseExecutionFilterParams(r *http.Request, filter *ExecutionFilter) {
	if v := r.URL.Query().Get("status"); v != "" {
		status := ExecutionStatus(v)
		filter.Status = &status
	}
	if v := r.URL.Query().Get("from_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.FromDate = &t
		}
	}
	if v := r.URL.Query().Get("to_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.ToDate = &t
		}
	}
	if v := r.URL.Query().Get("page"); v != "" {
		if page, err := strconv.Atoi(v); err == nil && page > 0 {
			filter.Page = page
		}
	}
	if v := r.URL.Query().Get("per_page"); v != "" {
		if perPage, err := strconv.Atoi(v); err == nil && perPage > 0 {
			filter.PerPage = perPage
		}
	}
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "schedule not found")
	case errors.Is(err, ErrInvalidFrequency):
		httputil.BadRequest(w, "invalid frequency configuration")
	case errors.Is(err, ErrInvalidTrigger):
		httputil.BadRequest(w, "invalid trigger type")
	case errors.Is(err, ErrAlreadyPaused):
		httputil.Conflict(w, "schedule already paused")
	case errors.Is(err, ErrAlreadyActive):
		httputil.Conflict(w, "schedule already active")
	case errors.Is(err, ErrVersionConflict):
		httputil.Conflict(w, "version conflict: schedule was modified")
	case errors.Is(err, ErrInvalidOwnerType):
		httputil.BadRequest(w, "invalid owner type")
	case errors.Is(err, ErrInvalidDayOfWeek):
		httputil.BadRequest(w, "day_of_week must be between 0 and 6")
	case errors.Is(err, ErrInvalidDayOfMonth):
		httputil.BadRequest(w, "day_of_month must be between 1 and 31")
	case errors.Is(err, ErrInvalidTimeOfDay):
		httputil.BadRequest(w, "time_of_day must be in HH:MM format")
	case errors.Is(err, ErrDeleted):
		httputil.NotFound(w, "schedule has been deleted")
	default:
		httputil.PanicInternalError(err)
	}
}
