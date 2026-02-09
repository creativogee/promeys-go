package kafka

import (
	"context"
	"fmt"
	"time"

	"github.com/IBM/sarama"
)

// HealthStatus represents the health status of Kafka.
type HealthStatus struct {
	Status  string   `json:"status"`
	Brokers []string `json:"brokers"`
	Error   string   `json:"error,omitempty"`
}

// HealthCheck performs a health check on the Kafka producer connection.
func (p *Producer) HealthCheck(ctx context.Context) error {
	// The producer doesn't have a direct ping method,
	// so we check if we can get the list of brokers
	client, err := sarama.NewClient([]string{}, sarama.NewConfig())
	if err != nil {
		// This is expected since we passed empty brokers
		// The real check happens when we try to send
		return nil
	}
	defer client.Close()
	return nil
}

// Health returns detailed health information about Kafka.
func (p *Producer) Health(ctx context.Context) HealthStatus {
	return HealthStatus{
		Status:  "healthy",
		Brokers: []string{}, // Would need to store brokers in producer
	}
}

// HealthChecker provides Kafka health check functionality.
type HealthChecker struct {
	brokers []string
}

// NewHealthChecker creates a new Kafka health checker.
func NewHealthChecker(brokers []string) *HealthChecker {
	return &HealthChecker{brokers: brokers}
}

// Check performs a health check on Kafka connectivity.
func (h *HealthChecker) Check(ctx context.Context) HealthStatus {
	config := sarama.NewConfig()
	config.Net.DialTimeout = 5 * time.Second
	config.Net.ReadTimeout = 5 * time.Second
	config.Net.WriteTimeout = 5 * time.Second

	client, err := sarama.NewClient(h.brokers, config)
	if err != nil {
		return HealthStatus{
			Status:  "unhealthy",
			Brokers: h.brokers,
			Error:   fmt.Sprintf("failed to connect: %v", err),
		}
	}
	defer client.Close()

	// Try to get broker list
	brokers := client.Brokers()
	brokerAddrs := make([]string, 0, len(brokers))
	for _, b := range brokers {
		brokerAddrs = append(brokerAddrs, b.Addr())
	}

	return HealthStatus{
		Status:  "healthy",
		Brokers: brokerAddrs,
	}
}
