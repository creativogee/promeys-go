package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides analytics functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new analytics service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// TrackEvent records an analytics event.
func (s *Service) TrackEvent(ctx context.Context, params CreateEventParams) (*Event, error) {
	event, err := s.createEvent(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create event: %w", err)
	}

	s.logger.Debug("event tracked",
		zap.String("id", event.ID),
		zap.String("type", event.EventType),
		zap.String("category", string(event.EventCategory)),
	)

	return event, nil
}

// TrackEventAsync records an event asynchronously (fire-and-forget).
func (s *Service) TrackEventAsync(ctx context.Context, params CreateEventParams) {
	go func() {
		// Use background context since the original may be cancelled
		bgCtx := context.Background()
		if _, err := s.createEvent(bgCtx, params); err != nil {
			s.logger.Error("failed to track event async",
				zap.String("type", params.EventType),
				zap.Error(err),
			)
		}
	}()
}

// GetEvent retrieves an event by ID.
func (s *Service) GetEvent(ctx context.Context, id string) (*Event, error) {
	event, err := s.getEvent(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get event: %w", err)
	}
	return event, nil
}

// ListEvents retrieves a paginated list of events.
func (s *Service) ListEvents(ctx context.Context, filter EventFilter) ([]Event, int64, error) {
	events, total, err := s.listEvents(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list events: %w", err)
	}
	return events, total, nil
}

// CountEventsByType counts events by type and country within a time range.
func (s *Service) CountEventsByType(ctx context.Context, eventType, country string, from, to time.Time) (int64, error) {
	count, err := s.countEventsByType(ctx, eventType, country, from, to)
	if err != nil {
		return 0, fmt.Errorf("count events: %w", err)
	}
	return count, nil
}

// RecordMetric records a metric value.
func (s *Service) RecordMetric(ctx context.Context, params CreateMetricParams) (*Metric, error) {
	metric, err := s.createMetric(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create metric: %w", err)
	}

	s.logger.Debug("metric recorded",
		zap.String("id", metric.ID),
		zap.String("name", metric.MetricName),
		zap.String("type", string(metric.MetricType)),
	)

	return metric, nil
}

// IncrementCounter increments a counter metric.
func (s *Service) IncrementCounter(ctx context.Context, params IncrementMetricParams) error {
	_, err := s.createMetric(ctx, CreateMetricParams{
		MetricName: params.MetricName,
		MetricType: MetricTypeCounter,
		Country:    params.Country,
		Value:      params.Delta,
		Tags:       params.Tags,
	})
	if err != nil {
		return fmt.Errorf("increment counter: %w", err)
	}
	return nil
}

// SetGauge sets a gauge metric value.
func (s *Service) SetGauge(ctx context.Context, metricName, country string, value decimal.Decimal) error {
	_, err := s.createMetric(ctx, CreateMetricParams{
		MetricName: metricName,
		MetricType: MetricTypeGauge,
		Country:    country,
		Value:      value,
	})
	if err != nil {
		return fmt.Errorf("set gauge: %w", err)
	}
	return nil
}

// GetMetric retrieves a metric by ID.
func (s *Service) GetMetric(ctx context.Context, id string) (*Metric, error) {
	metric, err := s.getMetric(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get metric: %w", err)
	}
	return metric, nil
}

// ListMetrics retrieves a paginated list of metrics.
func (s *Service) ListMetrics(ctx context.Context, filter MetricFilter) ([]Metric, int64, error) {
	metrics, total, err := s.listMetrics(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list metrics: %w", err)
	}
	return metrics, total, nil
}

// AggregateMetrics aggregates metrics by name and country within a time range.
func (s *Service) AggregateMetrics(ctx context.Context, metricName, country string, from, to time.Time) (*MetricAggregation, error) {
	agg, err := s.aggregateMetrics(ctx, metricName, country, from, to)
	if err != nil {
		return nil, fmt.Errorf("aggregate metrics: %w", err)
	}
	return agg, nil
}

// TrackLogin tracks a login event.
func (s *Service) TrackLogin(ctx context.Context, userID, country, ipAddress, userAgent string) {
	s.TrackEventAsync(ctx, CreateEventParams{
		EventType:     "login",
		EventCategory: EventCategoryAuth,
		UserID:        &userID,
		Country:       country,
		IPAddress:     &ipAddress,
		UserAgent:     &userAgent,
	})
}

// TrackTransaction tracks a transaction event.
func (s *Service) TrackTransaction(ctx context.Context, userID, txType, country string, amount decimal.Decimal) {
	props, _ := json.Marshal(map[string]interface{}{
		"transaction_type": txType,
		"amount":           amount.String(),
	})

	s.TrackEventAsync(ctx, CreateEventParams{
		EventType:     "transaction",
		EventCategory: EventCategoryTransaction,
		UserID:        &userID,
		Country:       country,
		Properties:    props,
	})
}

// TrackPageView tracks a page view event.
func (s *Service) TrackPageView(ctx context.Context, userID, page, country string) {
	props, _ := json.Marshal(map[string]interface{}{
		"page": page,
	})

	s.TrackEventAsync(ctx, CreateEventParams{
		EventType:     "page_view",
		EventCategory: EventCategoryUser,
		UserID:        &userID,
		Country:       country,
		Properties:    props,
	})
}

// TrackError tracks an error event.
func (s *Service) TrackError(ctx context.Context, errorType, country string, metadata json.RawMessage) {
	s.TrackEventAsync(ctx, CreateEventParams{
		EventType:     errorType,
		EventCategory: EventCategorySystem,
		Country:       country,
		Properties:    metadata,
	})
}

// GetDashboardKPIs returns executive dashboard KPI metrics.
func (s *Service) GetDashboardKPIs(ctx context.Context) (*DashboardKPIs, error) {
	return s.getDashboardKPIs(ctx)
}

// GetFinanceStats returns finance-specific statistics.
func (s *Service) GetFinanceStats(ctx context.Context, periodStart, periodEnd time.Time) (*FinanceStats, error) {
	stats, err := s.getFinanceStats(ctx, periodStart, periodEnd)
	if err != nil {
		return nil, fmt.Errorf("get finance stats: %w", err)
	}
	return stats, nil
}
