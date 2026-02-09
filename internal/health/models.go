// Package health provides system health monitoring and metrics.
package health

import "time"

// SystemHealth represents the overall system health status.
type SystemHealth struct {
	Status      string                 `json:"status"`
	Timestamp   time.Time              `json:"timestamp"`
	Uptime      string                 `json:"uptime"`
	Services    map[string]ServiceHealth `json:"services"`
	Metrics     SystemMetrics          `json:"metrics"`
	AlertCount  int                    `json:"alert_count"`
	AlertLevel  string                 `json:"alert_level"`
}

// ServiceHealth represents the health status of a single service.
type ServiceHealth struct {
	Name        string        `json:"name"`
	Status      string        `json:"status"`       // "healthy", "degraded", "unhealthy"
	Latency     time.Duration `json:"latency"`      // response time
	LastCheck   time.Time     `json:"last_check"`
	Error       string        `json:"error,omitempty"`
	Version     string        `json:"version,omitempty"`
}

// SystemMetrics represents system-level metrics.
type SystemMetrics struct {
	CPUUsage     float64 `json:"cpu_usage_percent"`
	MemoryUsage  float64 `json:"memory_usage_percent"`
	DiskUsage    float64 `json:"disk_usage_percent"`
	DBConnections int    `json:"db_connections_active"`
	RequestRate  float64 `json:"requests_per_second"`
	ErrorRate    float64 `json:"error_rate_percent"`
}

// QueueMetrics represents message queue statistics.
type QueueMetrics struct {
	Timestamp    time.Time         `json:"timestamp"`
	Queues       map[string]Queue  `json:"queues"`
	DeadLetter   DeadLetterStats   `json:"dead_letter"`
	ConsumerLag  map[string]int64  `json:"consumer_lag"`
}

// Queue represents a single queue's metrics.
type Queue struct {
	Name           string  `json:"name"`
	Depth          int64   `json:"depth"`
	InFlight       int64   `json:"in_flight"`
	Processed24h   int64   `json:"processed_24h"`
	Failed24h      int64   `json:"failed_24h"`
	LatencyMs      float64 `json:"latency_ms"`
	Status         string  `json:"status"` // "healthy", "warning", "critical"
}

// DeadLetterStats represents dead letter queue statistics.
type DeadLetterStats struct {
	Count     int64     `json:"count"`
	Oldest    time.Time `json:"oldest_message"`
	ByTopic   map[string]int64 `json:"by_topic"`
}

// HealthFilter represents filtering options for health queries.
type HealthFilter struct {
	IncludeHistory bool      `json:"include_history"`
	Since          time.Time `json:"since"`
}
