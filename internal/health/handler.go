package health

import (
	"net/http"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler provides HTTP handlers for health endpoints.
type Handler struct {
	service *Service
}

// NewHandler creates a new health handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetSystemHealth returns the system health status.
// GET /api/v1/system/health
func (h *Handler) GetSystemHealth(w http.ResponseWriter, r *http.Request) {
	health, err := h.service.GetSystemHealth(r.Context())
	if err != nil {
		httputil.InternalError(w, "failed to get system health")
		return
	}

	httputil.Success(w, health)
}

// GetQueueMetrics returns queue metrics.
// GET /api/v1/queues/metrics
func (h *Handler) GetQueueMetrics(w http.ResponseWriter, r *http.Request) {
	metrics, err := h.service.GetQueueMetrics(r.Context())
	if err != nil {
		httputil.InternalError(w, "failed to get queue metrics")
		return
	}

	httputil.Success(w, metrics)
}
