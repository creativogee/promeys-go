package sse

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
	"go.uber.org/zap"
)

// Handler handles SSE HTTP requests.
type Handler struct {
	broker *Broker
	logger *zap.Logger
}

// NewHandler creates a new SSE handler.
func NewHandler(broker *Broker, logger *zap.Logger) *Handler {
	return &Handler{
		broker: broker,
		logger: logger,
	}
}

// Connect handles SSE connection requests.
// GET /api/v1/sse/connect?channels=system:health,queues:metrics
func (h *Handler) Connect(w http.ResponseWriter, r *http.Request) {
	// Get requested channels
	channelsParam := r.URL.Query().Get("channels")
	var channels []string
	if channelsParam != "" {
		channels = strings.Split(channelsParam, ",")
	}

	// If no channels specified, subscribe to default channels
	if len(channels) == 0 {
		channels = []string{"system:health", "queues:metrics"}
	}

	// Validate channels
	validChannels := filterValidChannels(channels)
	if len(validChannels) == 0 {
		httputil.BadRequest(w, "no valid channels specified")
		return
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Generate client ID
	clientID := uuid.New().String()

	// Add client to broker
	client := h.broker.AddClient(w, clientID, validChannels)

	// Send initial connection event
	fmt.Fprintf(w, "event: connected\n")
	fmt.Fprintf(w, "data: {\"client_id\": \"%s\", \"channels\": [", clientID)
	for i, ch := range validChannels {
		if i > 0 {
			fmt.Fprintf(w, ", ")
		}
		fmt.Fprintf(w, "\"%s\"", ch)
	}
	fmt.Fprintf(w, "]}\n\n")

	// Get flusher
	flusher, ok := w.(http.Flusher)
	if !ok {
		h.logger.Error("streaming not supported")
		return
	}
	flusher.Flush()

	h.logger.Info("sse connection established", zap.String("client_id", clientID), zap.Strings("channels", validChannels))

	// Keep connection alive until client disconnects
	for {
		select {
		case <-client.Done:
			h.logger.Info("sse connection closed", zap.String("client_id", clientID))
			return
		case <-r.Context().Done():
			h.broker.RemoveClient(clientID)
			h.logger.Info("sse connection closed by client", zap.String("client_id", clientID))
			return
		case <-time.After(30 * time.Second):
			// Timeout check - connection should be kept alive by heartbeat
		}
	}
}

// GetStats returns SSE connection statistics.
// GET /api/v1/sse/stats
func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats := map[string]interface{}{
		"active_connections": h.broker.ActiveConnections(),
		"channel_stats":      h.broker.GetChannelStats(),
	}

	httputil.Success(w, stats)
}

// Publish allows internal services to publish SSE messages.
// POST /api/v1/sse/publish (internal use)
func (h *Handler) Publish(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Channel string      `json:"channel"`
		Event   string      `json:"event"`
		Data    interface{} `json:"data"`
	}

	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.Channel == "" {
		httputil.BadRequest(w, "channel is required")
		return
	}

	h.broker.Broadcast(req.Channel, req.Event, req.Data)
	httputil.Success(w, map[string]string{"status": "published"})
}

// validChannels is the list of allowed SSE channels.
var validChannels = map[string]bool{
	"system:health":     true,
	"queues:metrics":    true,
	"audit:events":      true,
	"kpi:updates":       true,
	"alerts:system":     true,
	"transactions:flow": true,
	"customers:updates": true,
	"businesses:updates": true,
}

// filterValidChannels filters out invalid channel names.
func filterValidChannels(channels []string) []string {
	valid := make([]string, 0, len(channels))
	for _, ch := range channels {
		if validChannels[ch] {
			valid = append(valid, ch)
		}
	}
	return valid
}
