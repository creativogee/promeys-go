package actionrequest

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/banking/audit"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides action request (maker-checker) functionality.
type Service struct {
	db          *postgres.DB
	logger      *zap.Logger
	auditService *audit.Service
}

// NewService creates a new action request service.
func NewService(db *postgres.DB, logger *zap.Logger, auditService *audit.Service) *Service {
	return &Service{
		db:          db,
		logger:      logger,
		auditService: auditService,
	}
}

// Create creates a new action request.
func (s *Service) Create(ctx context.Context, params CreateParams) (*ActionRequest, error) {
	req, err := s.create(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create action request: %w", err)
	}

	// Log the creation to audit
	s.auditService.LogAsync(ctx, audit.CreateAppAuditParams{
		Action:      audit.Action("ACTION_REQUEST_CREATED"),
		Severity:    audit.SeverityInfo,
		ActorID:     &params.MakerID,
		ActorType:   strPtr("admin"),
		TargetID:    &req.RequestID,
		TargetType:  strPtr("action_request"),
		Description: fmt.Sprintf("Action request created: %s (%s)", params.ActionID, params.Description),
		IPAddress:   &params.RequestIP,
		Metadata: map[string]any{
			"request_id": req.RequestID,
			"action_id":  params.ActionID,
			"module":     params.Module,
			"risk_class": params.RiskClass,
			"sla_minutes": params.SLAMinutes,
		},
	})

	s.logger.Info("action request created",
		zap.String("request_id", req.RequestID),
		zap.String("action_id", req.ActionID),
		zap.String("maker_id", req.MakerID),
		zap.String("module", req.Module),
		zap.String("risk_class", req.RiskClass),
	)

	return req, nil
}

// Get retrieves an action request by its request ID.
func (s *Service) Get(ctx context.Context, requestID string) (*ActionRequest, error) {
	req, err := s.getByRequestID(ctx, requestID)
	if err != nil {
		return nil, fmt.Errorf("get action request: %w", err)
	}
	return req, nil
}

// GetByID retrieves an action request by its database ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*ActionRequest, error) {
	req, err := s.getByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get action request by ID: %w", err)
	}
	return req, nil
}

// List retrieves action requests with filtering.
func (s *Service) List(ctx context.Context, filter Filter) ([]ActionRequest, int64, error) {
	reqs, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list action requests: %w", err)
	}
	return reqs, total, nil
}

// ListPendingForChecker retrieves pending requests that the given checker can approve.
// This filters by the checker's roles and excludes the checker's own requests.
func (s *Service) ListPendingForChecker(ctx context.Context, checkerID string, checkerRoles []string, filter Filter) ([]ActionRequest, int64, error) {
	// Set filter to pending status only
	pending := StatusPending
	filter.Status = &pending

	// Note: In a real implementation, this would join with the policy registry
	// to find requests where the checker has the required checker_permission
	// For now, we return all pending requests (the UI will filter by permission)

	reqs, _, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list pending action requests: %w", err)
	}

	// Filter out requests where maker == checker
	var filtered []ActionRequest
	for _, req := range reqs {
		if req.MakerID != checkerID {
			filtered = append(filtered, req)
		}
	}

	return filtered, int64(len(filtered)), nil
}

// Approve approves an action request.
func (s *Service) Approve(ctx context.Context, requestID string, params ApproveParams) (*ActionRequest, error) {
	// Get the request first
	req, err := s.getByRequestID(ctx, requestID)
	if err != nil {
		return nil, fmt.Errorf("get action request for approval: %w", err)
	}

	// Validate state
	if err := s.validateApproval(req, params); err != nil {
		return nil, err
	}

	// Update to approved
	req, err = s.approve(ctx, requestID, params)
	if err != nil {
		return nil, fmt.Errorf("approve action request: %w", err)
	}

	// Log to audit
	s.auditService.LogAsync(ctx, audit.CreateAppAuditParams{
		Action:      audit.Action("ACTION_REQUEST_APPROVED"),
		Severity:    audit.SeverityInfo,
		ActorID:     &params.CheckerID,
		ActorType:   strPtr("admin"),
		TargetID:    &req.RequestID,
		TargetType:  strPtr("action_request"),
		Description: fmt.Sprintf("Action request approved: %s by %s", req.ActionID, params.CheckerEmail),
		IPAddress:   &params.DecisionIP,
		Metadata: map[string]any{
			"request_id":   req.RequestID,
			"action_id":    req.ActionID,
			"maker_id":     req.MakerID,
			"checker_id":   params.CheckerID,
			"module":       req.Module,
		},
	})

	s.logger.Info("action request approved",
		zap.String("request_id", req.RequestID),
		zap.String("action_id", req.ActionID),
		zap.String("maker_id", req.MakerID),
		zap.String("checker_id", params.CheckerID),
	)

	return req, nil
}

// Decline declines an action request.
func (s *Service) Decline(ctx context.Context, requestID string, params DeclineParams) (*ActionRequest, error) {
	// Get the request first
	req, err := s.getByRequestID(ctx, requestID)
	if err != nil {
		return nil, fmt.Errorf("get action request for decline: %w", err)
	}

	// Validate state
	if err := s.validateDecline(req, params); err != nil {
		return nil, err
	}

	// Update to declined
	req, err = s.decline(ctx, requestID, params)
	if err != nil {
		return nil, fmt.Errorf("decline action request: %w", err)
	}

	// Log to audit
	s.auditService.LogAsync(ctx, audit.CreateAppAuditParams{
		Action:      audit.Action("ACTION_REQUEST_DECLINED"),
		Severity:    audit.SeverityWarning,
		ActorID:     &params.CheckerID,
		ActorType:   strPtr("admin"),
		TargetID:    &req.RequestID,
		TargetType:  strPtr("action_request"),
		Description: fmt.Sprintf("Action request declined: %s by %s - %s", req.ActionID, params.CheckerEmail, params.DeclineReason),
		IPAddress:   &params.DecisionIP,
		Metadata: map[string]any{
			"request_id":    req.RequestID,
			"action_id":     req.ActionID,
			"maker_id":      req.MakerID,
			"checker_id":    params.CheckerID,
			"decline_reason": params.DeclineReason,
		},
	})

	s.logger.Info("action request declined",
		zap.String("request_id", req.RequestID),
		zap.String("action_id", req.ActionID),
		zap.String("checker_id", params.CheckerID),
		zap.String("decline_reason", params.DeclineReason),
	)

	return req, nil
}

// Cancel cancels an action request (only by maker, only if pending).
func (s *Service) Cancel(ctx context.Context, requestID string, makerID string) (*ActionRequest, error) {
	// Get the request first
	req, err := s.getByRequestID(ctx, requestID)
	if err != nil {
		return nil, fmt.Errorf("get action request for cancel: %w", err)
	}

	// Validate
	if req.MakerID != makerID {
		return nil, ErrInvalidChecker
	}
	if req.Status != StatusPending {
		return nil, ErrAlreadyDecided
	}

	// Update to cancelled
	req, err = s.cancel(ctx, requestID, makerID)
	if err != nil {
		return nil, fmt.Errorf("cancel action request: %w", err)
	}

	// Log to audit
	s.auditService.LogAsync(ctx, audit.CreateAppAuditParams{
		Action:      audit.Action("ACTION_REQUEST_CANCELLED"),
		Severity:    audit.SeverityInfo,
		ActorID:     &makerID,
		ActorType:   strPtr("admin"),
		TargetID:    &req.RequestID,
		TargetType:  strPtr("action_request"),
		Description: fmt.Sprintf("Action request cancelled: %s", req.ActionID),
		Metadata: map[string]any{
			"request_id": req.RequestID,
			"action_id":  req.ActionID,
		},
	})

	s.logger.Info("action request cancelled",
		zap.String("request_id", req.RequestID),
		zap.String("maker_id", makerID),
	)

	return req, nil
}

// MarkEffectApplied records that the action's effect has been applied.
func (s *Service) MarkEffectApplied(ctx context.Context, requestID string, success bool, errMsg *string) (*ActionRequest, error) {
	req, err := s.markEffectApplied(ctx, requestID, success, errMsg)
	if err != nil {
		return nil, fmt.Errorf("mark effect applied: %w", err)
	}

	if success {
		s.logger.Info("action request effect applied",
			zap.String("request_id", requestID),
			zap.String("action_id", req.ActionID),
		)
	} else {
		s.logger.Error("action request effect failed",
			zap.String("request_id", requestID),
			zap.String("action_id", req.ActionID),
			zap.String("error", *errMsg),
		)
	}

	return req, nil
}

// GetSummary returns summary statistics for action requests.
func (s *Service) GetSummary(ctx context.Context) (*Summary, error) {
	query := `
		SELECT
			COUNT(*) FILTER (WHERE status = 'pending') as total_pending,
			COUNT(*) FILTER (WHERE status = 'approved') as total_approved,
			COUNT(*) FILTER (WHERE status = 'declined') as total_declined,
			COUNT(*) FILTER (WHERE status = 'expired') as total_expired,
			COUNT(*) FILTER (WHERE status = 'pending' AND sla_breach_at <= NOW()) as sla_breached_count
		FROM action_request
	`

	var summary Summary
	if err := s.db.QueryRowContext(ctx, query).Scan(
		&summary.TotalPending,
		&summary.TotalApproved,
		&summary.TotalDeclined,
		&summary.TotalExpired,
		&summary.SLABreachedCount,
	); err != nil {
		return nil, fmt.Errorf("get summary: %w", err)
	}

	// Get counts by risk class
	riskQuery := `
		SELECT risk_class, COUNT(*) as count
		FROM action_request
		WHERE status = 'pending'
		GROUP BY risk_class
	`
	rows, err := s.db.QueryContext(ctx, riskQuery)
	if err != nil {
		return nil, fmt.Errorf("get risk class summary: %w", err)
	}
	defer rows.Close()

	summary.ByRiskClass = make(map[string]int64)
	for rows.Next() {
		var riskClass string
		var count int64
		if err := rows.Scan(&riskClass, &count); err != nil {
			return nil, err
		}
		summary.ByRiskClass[riskClass] = count
	}

	return &summary, rows.Err()
}

// CheckSLABreaches checks for SLA breaches and marks them (called by scheduler).
func (s *Service) CheckSLABreaches(ctx context.Context) error {
	// This would typically escalate or mark SLA breaches
	// For now, we just log them
	query := `
		SELECT request_id, action_id, maker_id, sla_breach_at
		FROM action_request
		WHERE status = 'pending'
		AND sla_breach_at <= NOW()
		AND escalated_at IS NULL
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("query SLA breaches: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var requestID, actionID, makerID string
		var slaBreachAt time.Time
		if err := rows.Scan(&requestID, &actionID, &makerID, &slaBreachAt); err != nil {
			s.logger.Error("scan SLA breach", zap.Error(err))
			continue
		}

		s.logger.Warn("SLA breach detected",
			zap.String("request_id", requestID),
			zap.String("action_id", actionID),
			zap.String("maker_id", makerID),
			zap.Time("sla_breach_at", slaBreachAt),
		)

		// TODO: Mark as escalated, notify escalation recipients
	}

	return rows.Err()
}

// validateApproval validates that an approval is allowed.
func (s *Service) validateApproval(req *ActionRequest, params ApproveParams) error {
	// Check status
	if req.Status != StatusPending {
		if req.Status == StatusApproved {
			return ErrAlreadyDecided
		}
		if req.Status == StatusDeclined {
			return ErrAlreadyDecided
		}
		if req.Status == StatusExpired {
			return ErrExpired
		}
		if req.Status == StatusCancelled {
			return ErrCancelled
		}
		return ErrInvalidStatus
	}

	// Check maker != checker
	if req.MakerID == params.CheckerID {
		return ErrMakerCannotBeChecker
	}

	// Check step-up if required
	// TODO: Look up policy to determine if step-up is required for this action
	// For now, we trust the caller to have verified step-up

	return nil
}

// validateDecline validates that a decline is allowed.
func (s *Service) validateDecline(req *ActionRequest, params DeclineParams) error {
	// Check status
	if req.Status != StatusPending {
		if req.Status == StatusApproved {
			return ErrAlreadyDecided
		}
		if req.Status == StatusDeclined {
			return ErrAlreadyDecided
		}
		if req.Status == StatusExpired {
			return ErrExpired
		}
		if req.Status == StatusCancelled {
			return ErrCancelled
		}
		return ErrInvalidStatus
	}

	// Check maker != checker
	if req.MakerID == params.CheckerID {
		return ErrMakerCannotBeChecker
	}

	return nil
}

// strPtr is a helper to get a pointer to a string.
func strPtr(s string) *string {
	return &s
}
