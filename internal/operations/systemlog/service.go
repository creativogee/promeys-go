package systemlog

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides system logging functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new system log service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// Log creates a new log entry.
func (s *Service) Log(ctx context.Context, params CreateLogParams) error {
	_, err := s.create(ctx, params)
	if err != nil {
		// Log errors to structured logger but don't fail the operation
		s.logger.Error("failed to create system log",
			zap.Error(err),
			zap.String("type", string(params.Type)),
			zap.String("severity", string(params.Severity)),
			zap.String("message", params.Message),
		)
		return fmt.Errorf("create log: %w", err)
	}
	return nil
}

// LogInfo creates an info-level log entry.
func (s *Service) LogInfo(ctx context.Context, message string, opts ...LogOption) error {
	params := CreateLogParams{
		Type:     LogTypeSystem,
		Severity: SeverityInfo,
		Message:  message,
		Status:   LogStatusSuccess,
	}

	for _, opt := range opts {
		opt(&params)
	}

	return s.Log(ctx, params)
}

// LogError creates an error-level log entry.
func (s *Service) LogError(ctx context.Context, message string, err error, opts ...LogOption) error {
	params := CreateLogParams{
		Type:     LogTypeSystem,
		Severity: SeverityError,
		Message:  fmt.Sprintf("%s: %v", message, err),
		Status:   LogStatusFailure,
	}

	for _, opt := range opts {
		opt(&params)
	}

	return s.Log(ctx, params)
}

// LogWarning creates a warning-level log entry.
func (s *Service) LogWarning(ctx context.Context, message string, opts ...LogOption) error {
	params := CreateLogParams{
		Type:     LogTypeSystem,
		Severity: SeverityWarning,
		Message:  message,
		Status:   LogStatusSuccess,
	}

	for _, opt := range opts {
		opt(&params)
	}

	return s.Log(ctx, params)
}

// LogAccess creates an access log entry.
func (s *Service) LogAccess(ctx context.Context, resourceType, resourceID string, action ResourceAction, opts ...LogOption) error {
	params := CreateLogParams{
		Type:           LogTypeAccess,
		Severity:       SeverityInfo,
		Message:        fmt.Sprintf("%s %s %s", action, resourceType, resourceID),
		ResourceType:   &resourceType,
		ResourceID:     &resourceID,
		ResourceAction: &action,
		Status:         LogStatusSuccess,
	}

	for _, opt := range opts {
		opt(&params)
	}

	return s.Log(ctx, params)
}

// LogSecurity creates a security log entry.
func (s *Service) LogSecurity(ctx context.Context, message string, severity Severity, opts ...LogOption) error {
	params := CreateLogParams{
		Type:     LogTypeSecurity,
		Severity: severity,
		Message:  message,
		Status:   LogStatusSuccess,
	}

	for _, opt := range opts {
		opt(&params)
	}

	return s.Log(ctx, params)
}

// LogAudit creates an audit log entry.
func (s *Service) LogAudit(ctx context.Context, message string, opts ...LogOption) error {
	params := CreateLogParams{
		Type:     LogTypeAudit,
		Severity: SeverityInfo,
		Message:  message,
		Status:   LogStatusSuccess,
	}

	for _, opt := range opts {
		opt(&params)
	}

	return s.Log(ctx, params)
}

// Get retrieves a log entry by ID.
func (s *Service) Get(ctx context.Context, id string) (*Log, error) {
	log, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get log: %w", err)
	}
	return log, nil
}

// List retrieves a paginated list of log entries.
func (s *Service) List(ctx context.Context, filter Filter) ([]Log, int64, error) {
	logs, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list logs: %w", err)
	}
	return logs, total, nil
}
