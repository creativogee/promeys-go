package notification

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go.uber.org/zap"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for notification operations.
type Handler struct {
	service *Service
	logger  *zap.Logger
}

// NewHandler creates a new notification handler.
func NewHandler(service *Service, logger *zap.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

// ListNotifications handles listing notifications.
func (h *Handler) ListNotifications(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultFilter()

	// Auto-populate recipient filters from auth context
	filter.RecipientID = &userID
	rt := RecipientType(userType)
	filter.RecipientType = &rt

	// Default channel to in_app for this endpoint
	if r.URL.Query().Get("channel") == "" {
		channel := ChannelInApp
		filter.Channel = &channel
	} else {
		channel := Channel(r.URL.Query().Get("channel"))
		filter.Channel = &channel
	}

	// Parse other query parameters
	if v := r.URL.Query().Get("status"); v != "" {
		status := Status(v)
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

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	notifications, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, notifications, filter.Page, filter.Limit(), total)
}

// GetNotification handles getting a specific notification.
func (h *Handler) GetNotification(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	notificationID := r.PathValue("id")
	if notificationID == "" {
		httputil.BadRequest(w, "notification id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), notificationID, userID, userType); err != nil {
		h.handleError(w, err)
		return
	}

	notification, err := h.service.Get(r.Context(), notificationID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, notification)
}

// UpdateNotification handles updating a notification status.
func (h *Handler) UpdateNotification(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	notificationID := r.PathValue("id")
	if notificationID == "" {
		httputil.BadRequest(w, "notification id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), notificationID, userID, userType); err != nil {
		h.handleError(w, err)
		return
	}

	var params UpdateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	notification, err := h.service.Update(r.Context(), notificationID, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, notification)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotificationNotFound):
		httputil.NotFound(w, "notification not found")
	case errors.Is(err, ErrTemplateNotFound):
		httputil.NotFound(w, "notification template not found")
	case errors.Is(err, ErrNotificationNotOwned):
		httputil.NotFound(w, "notification not found")
	default:
		httputil.PanicInternalError(err)
	}
}

// StreamNotifications handles SSE streaming of notifications.
// Clients connect via EventSource and receive real-time notifications as they are created.
func (h *Handler) StreamNotifications(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	// Parse query parameters
	filter := DefaultStreamFilter()
	filter.RecipientID = &userID
	rt := RecipientType(userType)
	filter.RecipientType = &rt

	// Parse channel (default is already in_app)
	if v := r.URL.Query().Get("channel"); v != "" {
		channel := Channel(v)
		filter.Channel = &channel
	}

	// Parse since cursor (RFC3339 timestamp)
	if v := r.URL.Query().Get("since"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.Since = &t
		}
	}

	// Parse since_id for tie-breaking
	if v := r.URL.Query().Get("since_id"); v != "" {
		filter.SinceID = &v
	}

	// Parse limit with bounds
	if v := r.URL.Query().Get("limit"); v != "" {
		if l, err := strconv.Atoi(v); err == nil && l > 0 && l <= 100 {
			filter.Limit = l
		}
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // Disable nginx buffering

	// Flush headers immediately
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	// Create a ResponseController for flushing
	flusher := http.NewResponseController(w)

	// Send initial connected event
	if err := h.writeSSEEvent(w, "connected", "", map[string]interface{}{
		"message": "SSE connection established",
		"timestamp": time.Now().UTC(),
	}); err != nil {
		h.logger.Error("failed to write connected event", zap.Error(err))
		return
	}
	flusher.Flush()

	// Set up heartbeat ticker
	heartbeatTicker := time.NewTicker(30 * time.Second)
	defer heartbeatTicker.Stop()

	// Create a done channel for coordinating shutdown
	done := make(chan struct{})
	defer close(done)

	// Monitor for client disconnect in a goroutine
	go func() {
		select {
		case <-r.Context().Done():
			// Client disconnected
		case <-done:
			// Handler finished
		}
	}()

	// Stream loop
	pollInterval := 2 * time.Second
	pollTicker := time.NewTicker(pollInterval)
	defer pollTicker.Stop()

	// Track cursor position
	var cursorTime *time.Time
	var cursorID *string

	for {
		select {
		case <-r.Context().Done():
			return // Client disconnected

		case <-heartbeatTicker.C:
			// Send heartbeat comment
			if _, err := fmt.Fprintf(w, ": keep-alive\n\n"); err != nil {
				return // Connection broken
			}
			flusher.Flush()

		case <-pollTicker.C:
			// Fetch and emit notifications
			streamFilter := filter
			if cursorTime != nil {
				streamFilter.Since = cursorTime
			}
			if cursorID != nil {
				streamFilter.SinceID = cursorID
			}

			notifications, err := h.service.stream(r.Context(), streamFilter)
			if err != nil {
				h.logger.Error("stream fetch error", zap.Error(err))
				continue // Continue polling despite errors
			}

			// Emit each notification
			for _, n := range notifications {
				data, err := json.Marshal(n)
				if err != nil {
					h.logger.Error("failed to marshal notification", zap.Error(err))
					continue
				}

				if err := h.writeSSEEvent(w, "notification", n.ID, data); err != nil {
					return // Connection broken
				}
				flusher.Flush()

				// Update cursor
				t := n.CreatedAt
				cursorTime = &t
				cursorID = &n.ID
			}
		}
	}
}

// writeSSEEvent writes a properly formatted SSE event to the response.
func (h *Handler) writeSSEEvent(w http.ResponseWriter, eventType, eventID string, data interface{}) error {
	// Write event ID if provided
	if eventID != "" {
		if _, err := fmt.Fprintf(w, "id: %s\n", eventID); err != nil {
			return err
		}
	}

	// Write event type
	if _, err := fmt.Fprintf(w, "event: %s\n", eventType); err != nil {
		return err
	}

	// Write data
	switch d := data.(type) {
	case []byte:
		if _, err := fmt.Fprintf(w, "data: %s\n", d); err != nil {
			return err
		}
	case string:
		if _, err := fmt.Fprintf(w, "data: %s\n", d); err != nil {
			return err
		}
	default:
		jsonData, err := json.Marshal(d)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "data: %s\n", jsonData); err != nil {
			return err
		}
	}

	// Empty line to mark end of event
	if _, err := fmt.Fprint(w, "\n"); err != nil {
		return err
	}

	return nil
}

// =====================================================
// Push Token Handler Methods
// =====================================================

// RegisterPushToken handles device push token registration.
func (h *Handler) RegisterPushToken(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var params RegisterPushTokenParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Set recipient from auth context
	params.RecipientID = userID
	params.RecipientType = RecipientType(userType)

	token, err := h.service.RegisterPushToken(r.Context(), params)
	if err != nil {
		h.handlePushTokenError(w, err)
		return
	}

	httputil.Success(w, token)
}

// UnregisterPushToken handles device push token unregistration.
func (h *Handler) UnregisterPushToken(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var params UnregisterPushTokenParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Set recipient from auth context
	params.RecipientID = userID
	params.RecipientType = userType

	if err := h.service.UnregisterPushToken(r.Context(), params); err != nil {
		h.handlePushTokenError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "push token unregistered"})
}

// ListPushTokens handles listing registered push tokens for the authenticated user.
func (h *Handler) ListPushTokens(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultPushTokenFilter()
	filter.RecipientID = &userID
	rt := RecipientType(userType)
	filter.RecipientType = &rt

	if v := r.URL.Query().Get("provider"); v != "" {
		p := PushProvider(v)
		filter.Provider = &p
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 50)

	tokens, total, err := h.service.ListPushTokens(r.Context(), filter)
	if err != nil {
		h.handlePushTokenError(w, err)
		return
	}

	httputil.Paginated(w, tokens, filter.Page, filter.Limit(), total)
}

// handlePushTokenError maps push token domain errors to HTTP responses.
func (h *Handler) handlePushTokenError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrPushTokenNotFound):
		httputil.NotFound(w, "push token not found")
	default:
		httputil.PanicInternalError(err)
	}
}
