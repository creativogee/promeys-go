package redis

import (
	"context"
	"time"
)

// HealthCheck performs a health check on the Redis connection.
func (c *Client) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return c.Ping(ctx).Err()
}

// HealthStatus represents the health status of Redis.
type HealthStatus struct {
	Status string `json:"status"`
	Info   string `json:"info,omitempty"`
}

// Health returns detailed health information about Redis.
func (c *Client) Health(ctx context.Context) HealthStatus {
	status := "healthy"
	info := ""

	if err := c.HealthCheck(ctx); err != nil {
		status = "unhealthy"
		info = err.Error()
	}

	return HealthStatus{
		Status: status,
		Info:   info,
	}
}
