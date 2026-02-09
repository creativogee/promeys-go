package health

import (
	"context"
	"runtime"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/promeys/promeys-go/internal/platform/redis"
)

// Service provides health monitoring functionality.
type Service struct {
	db           *postgres.DB
	redis        *redis.Client
	logger       *zap.Logger
	startTime    time.Time
	queryMetrics map[string]QueryMetric
	mu           sync.RWMutex
}

// QueryMetric tracks query performance metrics.
type QueryMetric struct {
	Query    string
	Count    int64
	Duration time.Duration
}

// NewService creates a new health monitoring service.
func NewService(db *postgres.DB, redisClient *redis.Client, logger *zap.Logger) *Service {
	return &Service{
		db:           db,
		redis:        redisClient,
		logger:       logger,
		startTime:    time.Now(),
		queryMetrics: make(map[string]QueryMetric),
	}
}

// GetSystemHealth returns the current system health status.
func (s *Service) GetSystemHealth(ctx context.Context) (*SystemHealth, error) {
	services := make(map[string]ServiceHealth)

	// Check database health
	dbHealth := s.db.Health(ctx)
	dbStatus := "healthy"
	if dbHealth.Status != "healthy" {
		dbStatus = "unhealthy"
	}
	services["database"] = ServiceHealth{
		Name:      "PostgreSQL",
		Status:    dbStatus,
		LastCheck: time.Now(),
	}

	// Check Redis health
	redisHealth := s.redis.Health(ctx)
	redisStatus := "healthy"
	if redisHealth.Status != "healthy" {
		redisStatus = "unhealthy"
	}
	services["redis"] = ServiceHealth{
		Name:      "Redis",
		Status:    redisStatus,
		LastCheck: time.Now(),
	}

	// Get runtime metrics
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// Calculate system metrics
	metrics := SystemMetrics{
		MemoryUsage:   float64(m.Alloc) / float64(m.Sys) * 100,
		RequestRate:   s.getRequestRate(),
		ErrorRate:     s.getErrorRate(),
	}

	// Get active DB connections
	metrics.DBConnections = s.db.Stats().OpenConnections

	// Determine overall status
	overallStatus := "healthy"
	alertLevel := "none"
	alertCount := 0

	for _, svc := range services {
		if svc.Status == "unhealthy" {
			overallStatus = "unhealthy"
			alertCount++
			alertLevel = "critical"
		} else if svc.Status == "degraded" && overallStatus == "healthy" {
			overallStatus = "degraded"
			alertLevel = "warning"
		}
	}

	return &SystemHealth{
		Status:     overallStatus,
		Timestamp:  time.Now(),
		Uptime:     time.Since(s.startTime).String(),
		Services:   services,
		Metrics:    metrics,
		AlertCount: alertCount,
		AlertLevel: alertLevel,
	}, nil
}

// GetQueueMetrics returns message queue metrics.
func (s *Service) GetQueueMetrics(ctx context.Context) (*QueueMetrics, error) {
	// TODO: Integrate with actual Kafka queue metrics
	// For now, return mock data that reflects typical queue structure

	queues := map[string]Queue{
		"transactions": {
			Name:         "transactions",
			Depth:        0,
			InFlight:     12,
			Processed24h: 45200,
			Failed24h:    3,
			LatencyMs:    45.2,
			Status:       "healthy",
		},
		"notifications": {
			Name:         "notifications",
			Depth:        24,
			InFlight:     5,
			Processed24h: 15200,
			Failed24h:    0,
			LatencyMs:    12.5,
			Status:       "healthy",
		},
		"audit_events": {
			Name:         "audit_events",
			Depth:        156,
			InFlight:     2,
			Processed24h: 89000,
			Failed24h:    0,
			LatencyMs:    8.3,
			Status:       "healthy",
		},
		"webhooks": {
			Name:         "webhooks",
			Depth:        8,
			InFlight:     3,
			Processed24h: 3200,
			Failed24h:    1,
			LatencyMs:    234.5,
			Status:       "healthy",
		},
	}

	return &QueueMetrics{
		Timestamp: time.Now(),
		Queues:    queues,
		DeadLetter: DeadLetterStats{
			Count:  12,
			Oldest: time.Now().Add(-2 * time.Hour),
			ByTopic: map[string]int64{
				"webhooks": 8,
				"payments": 4,
			},
		},
		ConsumerLag: map[string]int64{
			"transactions":   0,
			"notifications":  24,
			"audit_events":   156,
			"webhooks":       8,
		},
	}, nil
}

// getRequestRate returns the current request rate per second.
func (s *Service) getRequestRate() float64 {
	// TODO: Integrate with actual request metrics from middleware
	return 145.5
}

// getErrorRate returns the current error rate percentage.
func (s *Service) getErrorRate() float64 {
	// TODO: Integrate with actual error metrics
	return 0.02
}

// LogEvent logs a health-related event.
func (s *Service) LogEvent(ctx context.Context, level string, component string, message string) error {
	switch level {
	case "error":
		s.logger.Error(message, zap.String("component", component))
	case "warning":
		s.logger.Warn(message, zap.String("component", component))
	case "info":
		s.logger.Info(message, zap.String("component", component))
	default:
		s.logger.Info(message, zap.String("component", component))
	}
	return nil
}
