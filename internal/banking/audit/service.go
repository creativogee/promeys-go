package audit

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides audit functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new audit service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// --- Database Audit Log Methods (read-only) ---

// ListDatabaseAuditLogs lists database audit log entries with optional filtering.
func (s *Service) ListDatabaseAuditLogs(ctx context.Context, filter DatabaseAuditFilter) ([]DatabaseAuditLog, int64, error) {
	logs, total, err := s.listDatabaseAuditLogs(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list database audit logs: %w", err)
	}
	return logs, total, nil
}

// GetDatabaseAuditLog retrieves a single database audit log entry.
func (s *Service) GetDatabaseAuditLog(ctx context.Context, id int64) (*DatabaseAuditLog, error) {
	log, err := s.getDatabaseAuditLog(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get database audit log: %w", err)
	}
	return log, nil
}

// ListDatabaseAuditLogsByRecord retrieves all audit logs for a specific record.
func (s *Service) ListDatabaseAuditLogsByRecord(ctx context.Context, tableName, recordID string) ([]DatabaseAuditLog, error) {
	logs, err := s.listDatabaseAuditLogsByRecord(ctx, tableName, recordID)
	if err != nil {
		return nil, fmt.Errorf("list database audit logs by record: %w", err)
	}
	return logs, nil
}

// --- Application Audit Log Methods ---

// Log creates an application audit log entry.
// This is the primary method for application-level audit logging.
func (s *Service) Log(ctx context.Context, params CreateAppAuditParams) error {
	if params.Severity == "" {
		params.Severity = SeverityInfo
	}

	err := s.createAppAuditLog(ctx, params)
	if err != nil {
		// Log the error but don't fail the operation
		s.logger.Error("failed to create audit log",
			zap.String("action", string(params.Action)),
			zap.Error(err),
		)
		return fmt.Errorf("create app audit log: %w", err)
	}

	return nil
}

// LogAsync creates an application audit log entry asynchronously.
// This is useful when you don't want to block the main operation.
func (s *Service) LogAsync(ctx context.Context, params CreateAppAuditParams) {
	go func() {
		if params.Severity == "" {
			params.Severity = SeverityInfo
		}

		err := s.createAppAuditLog(context.Background(), params)
		if err != nil {
			s.logger.Error("failed to create async audit log",
				zap.String("action", string(params.Action)),
				zap.Error(err),
			)
		}
	}()
}

// ListAppAuditLogs lists application audit log entries with optional filtering.
func (s *Service) ListAppAuditLogs(ctx context.Context, filter AppAuditFilter) ([]AppAuditLog, int64, error) {
	logs, total, err := s.listAppAuditLogs(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list app audit logs: %w", err)
	}
	return logs, total, nil
}

// GetAppAuditLog retrieves a single application audit log entry.
func (s *Service) GetAppAuditLog(ctx context.Context, id int64) (*AppAuditLog, error) {
	log, err := s.getAppAuditLog(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get app audit log: %w", err)
	}
	return log, nil
}

// ListAppAuditLogsByActor retrieves all audit logs for a specific actor.
func (s *Service) ListAppAuditLogsByActor(ctx context.Context, actorID, actorType string, filter AppAuditFilter) ([]AppAuditLog, int64, error) {
	filter.ActorID = &actorID
	filter.ActorType = &actorType
	return s.ListAppAuditLogs(ctx, filter)
}

// ListAppAuditLogsByTarget retrieves all audit logs for a specific target.
func (s *Service) ListAppAuditLogsByTarget(ctx context.Context, targetID, targetType string, filter AppAuditFilter) ([]AppAuditLog, int64, error) {
	filter.TargetID = &targetID
	filter.TargetType = &targetType
	return s.ListAppAuditLogs(ctx, filter)
}

// --- Convenience Methods for Common Audit Events ---

// LogLogin logs a login event.
func (s *Service) LogLogin(ctx context.Context, userID, userType string, success bool, ipAddress, userAgent, requestID *string, metadata map[string]any) {
	action := ActionLoginSuccess
	severity := SeverityInfo
	description := "User logged in successfully"

	if !success {
		action = ActionLoginFailed
		severity = SeverityWarning
		description = "Login attempt failed"
	}

	s.LogAsync(ctx, CreateAppAuditParams{
		Action:      action,
		Severity:    severity,
		ActorID:     &userID,
		ActorType:   &userType,
		Description: description,
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
		RequestID:   requestID,
		Metadata:    metadata,
	})
}

// LogLogout logs a logout event.
func (s *Service) LogLogout(ctx context.Context, userID, userType string, ipAddress, requestID *string) {
	s.LogAsync(ctx, CreateAppAuditParams{
		Action:      ActionLogout,
		Severity:    SeverityInfo,
		ActorID:     &userID,
		ActorType:   &userType,
		Description: "User logged out",
		IPAddress:   ipAddress,
		RequestID:   requestID,
	})
}

// LogTransaction logs a transaction event.
func (s *Service) LogTransaction(ctx context.Context, action Action, userID, userType, txnRef string, metadata map[string]any) {
	targetType := "transaction"
	s.LogAsync(ctx, CreateAppAuditParams{
		Action:      action,
		Severity:    SeverityInfo,
		ActorID:     &userID,
		ActorType:   &userType,
		TargetID:    &txnRef,
		TargetType:  &targetType,
		Description: fmt.Sprintf("Transaction %s: %s", txnRef, action),
		Metadata:    metadata,
	})
}

// LogSecurityEvent logs a security-related event.
func (s *Service) LogSecurityEvent(ctx context.Context, action Action, description string, actorID *string, ipAddress *string, metadata map[string]any) {
	s.LogAsync(ctx, CreateAppAuditParams{
		Action:      action,
		Severity:    SeverityCritical,
		ActorID:     actorID,
		Description: description,
		IPAddress:   ipAddress,
		Metadata:    metadata,
	})
}

// LogAdminAction logs an administrative action.
func (s *Service) LogAdminAction(ctx context.Context, adminID string, action Action, targetID, targetType *string, description string, metadata map[string]any) {
	adminType := "admin"
	s.LogAsync(ctx, CreateAppAuditParams{
		Action:      action,
		Severity:    SeverityInfo,
		ActorID:     &adminID,
		ActorType:   &adminType,
		TargetID:    targetID,
		TargetType:  targetType,
		Description: description,
		Metadata:    metadata,
	})
}

// LogConsoleAudit logs a console audit envelope (maker-checker action).
func (s *Service) LogConsoleAudit(ctx context.Context, params CreateConsoleAuditParams) error {
	// Determine severity based on action type
	severity := SeverityInfo
	if isHighRiskAction(params.ActionID) {
		severity = SeverityCritical
	} else if isMediumRiskAction(params.ActionID) {
		severity = SeverityWarning
	}

	// Build description
	description := fmt.Sprintf("Console action: %s by %s (%s)", params.ActionID, params.ActorEmail, params.ReasonCode)

	// Build metadata with full envelope
	metadata := map[string]any{
		"action_id":         params.ActionID,
		"module":            params.Module,
		"actor_roles":       params.ActorRoles,
		"reason":            map[string]string{"code": params.ReasonCode, "text": params.ReasonText},
		"before_state":      params.BeforeState,
		"after_state":       params.AfterState,
		"session_id":        params.SessionID,
		"action_request_id": params.ActionRequestID,
		"source":            "console",
	}

	err := s.Log(ctx, CreateAppAuditParams{
		Action:      Action("CONSOLE_" + Action(params.ActionID)),
		Severity:    severity,
		ActorID:     &params.ActorID,
		ActorType:   &params.ActorType,
		TargetID:    params.TargetID,
		TargetType:  &params.TargetType,
		Description: description,
		IPAddress:   &params.IPAddress,
		UserAgent:   &params.UserAgent,
		RequestID:   &params.RequestID,
		Metadata:    metadata,
	})

	if err != nil {
		return fmt.Errorf("log console audit: %w", err)
	}

	s.logger.Info("console audit logged",
		zap.String("action_id", params.ActionID),
		zap.String("actor_id", params.ActorID),
		zap.String("module", params.Module),
		zap.String("target_type", params.TargetType),
	)

	return nil
}

// isHighRiskAction determines if an action is high risk.
func isHighRiskAction(actionID string) bool {
	highRiskActions := []string{
		"sponsor.credentials.rotate",
		"nostro.adjustment",
		"journal.manual_entry",
		"posting.rule.publish",
		"account.coa.modify",
		"compliance.str.submit",
		"sanctions.hit.dispose",
		"admin.policy.modify",
		"admin.elevation.approve",
		"admin.api_token.create",
		"pii.unmask",
	}
	for _, a := range highRiskActions {
		if a == actionID {
			return true
		}
	}
	return false
}

// isMediumRiskAction determines if an action is medium risk.
func isMediumRiskAction(actionID string) bool {
	mediumRiskActions := []string{
		"lien.place",
		"lien.release",
		"transaction.reverse",
		"fee.config.publish",
		"customer.lock",
		"customer.unlock",
		"customer.contact.update",
		"kyc.limit.override",
		"risk.hold.place",
		"risk.hold.release",
		"risk.limit.modify",
		"sponsor.instruction.mark_failed",
		"engineering.flag.toggle.prod",
		"engineering.idempotency.reset",
	}
	for _, a := range mediumRiskActions {
		if a == actionID {
			return true
		}
	}
	return false
}
