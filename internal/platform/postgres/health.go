package postgres

import (
	"context"
	"time"
)

// HealthCheck performs a health check on the database connection.
func (db *DB) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return db.PingContext(ctx)
}

// HealthStatus represents the health status of the database.
type HealthStatus struct {
	Status          string `json:"status"`
	OpenConnections int    `json:"open_connections"`
	InUse           int    `json:"in_use"`
	Idle            int    `json:"idle"`
	WaitCount       int64  `json:"wait_count"`
	WaitDuration    string `json:"wait_duration"`
	MaxOpenConns    int    `json:"max_open_connections"`
}

// Health returns detailed health information about the database.
func (db *DB) Health(ctx context.Context) HealthStatus {
	status := "healthy"
	if err := db.HealthCheck(ctx); err != nil {
		status = "unhealthy"
	}

	stats := db.Stats()
	return HealthStatus{
		Status:          status,
		OpenConnections: stats.OpenConnections,
		InUse:           stats.InUse,
		Idle:            stats.Idle,
		WaitCount:       stats.WaitCount,
		WaitDuration:    stats.WaitDuration.String(),
		MaxOpenConns:    stats.MaxOpenConnections,
	}
}
