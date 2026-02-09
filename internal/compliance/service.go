package compliance

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides compliance functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new compliance service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// ListAMLAlerts retrieves AML alerts with filtering.
func (s *Service) ListAMLAlerts(ctx context.Context, filter AMLAlertFilter) ([]AMLAlert, int64, error) {
	return s.listAMLAlerts(ctx, filter)
}

// GetAMLAlert retrieves an AML alert by ID.
func (s *Service) GetAMLAlert(ctx context.Context, id string) (*AMLAlert, error) {
	alert, err := s.getAMLAlert(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get aml alert: %w", err)
	}
	return alert, nil
}

// AssignAMLAlert assigns an AML alert to a user.
func (s *Service) AssignAMLAlert(ctx context.Context, params AssignAlertParams) (*AMLAlert, error) {
	alert, err := s.assignAMLAlert(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("assign aml alert: %w", err)
	}

	s.logger.Info("aml alert assigned",
		zap.String("alert_id", params.AlertID),
		zap.String("assigned_to", params.AssignedTo),
	)

	return alert, nil
}

// ResolveAMLAlert resolves an AML alert.
func (s *Service) ResolveAMLAlert(ctx context.Context, params ResolveAlertParams) (*AMLAlert, error) {
	alert, err := s.resolveAMLAlert(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("resolve aml alert: %w", err)
	}

	s.logger.Info("aml alert resolved",
		zap.String("alert_id", params.AlertID),
		zap.String("status", params.Status),
	)

	return alert, nil
}

// ListSanctionsHits retrieves sanctions hits with filtering.
func (s *Service) ListSanctionsHits(ctx context.Context, filter SanctionsHitFilter) ([]SanctionsHit, int64, error) {
	return s.listSanctionsHits(ctx, filter)
}

// GetSanctionsHit retrieves a sanctions hit by ID.
func (s *Service) GetSanctionsHit(ctx context.Context, id string) (*SanctionsHit, error) {
	hit, err := s.getSanctionsHit(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get sanctions hit: %w", err)
	}
	return hit, nil
}

// ClearSanctionsHit clears a sanctions screening hit.
func (s *Service) ClearSanctionsHit(ctx context.Context, id string, clearedBy string, reason string) (*SanctionsHit, error) {
	hit, err := s.clearSanctionsHit(ctx, id, clearedBy, reason)
	if err != nil {
		return nil, fmt.Errorf("clear sanctions hit: %w", err)
	}

	s.logger.Info("sanctions hit cleared",
		zap.String("hit_id", id),
		zap.String("cleared_by", clearedBy),
	)

	return hit, nil
}

// ListFraudAlerts retrieves fraud alerts with filtering.
func (s *Service) ListFraudAlerts(ctx context.Context, filter FraudAlertFilter) ([]FraudAlert, int64, error) {
	return s.listFraudAlerts(ctx, filter)
}

// GetFraudAlert retrieves a fraud alert by ID.
func (s *Service) GetFraudAlert(ctx context.Context, id string) (*FraudAlert, error) {
	alert, err := s.getFraudAlert(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get fraud alert: %w", err)
	}
	return alert, nil
}

// AssignFraudAlert assigns a fraud alert to a user.
func (s *Service) AssignFraudAlert(ctx context.Context, params AssignAlertParams) (*FraudAlert, error) {
	alert, err := s.assignFraudAlert(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("assign fraud alert: %w", err)
	}

	s.logger.Info("fraud alert assigned",
		zap.String("alert_id", params.AlertID),
		zap.String("assigned_to", params.AssignedTo),
	)

	return alert, nil
}

// ResolveFraudAlert resolves a fraud alert.
func (s *Service) ResolveFraudAlert(ctx context.Context, params ResolveAlertParams) (*FraudAlert, error) {
	alert, err := s.resolveFraudAlert(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("resolve fraud alert: %w", err)
	}

	s.logger.Info("fraud alert resolved",
		zap.String("alert_id", params.AlertID),
		zap.String("status", params.Status),
	)

	return alert, nil
}

// GetComplianceStats retrieves compliance statistics.
func (s *Service) GetComplianceStats(ctx context.Context) (*ComplianceStats, error) {
	stats, err := s.getComplianceStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("get compliance stats: %w", err)
	}
	return stats, nil
}

// CreateAMLAlert creates a new AML alert (internal use by monitoring systems).
func (s *Service) CreateAMLAlert(ctx context.Context, alert *AMLAlert) (*AMLAlert, error) {
	created, err := s.createAMLAlert(ctx, alert)
	if err != nil {
		return nil, fmt.Errorf("create aml alert: %w", err)
	}

	s.logger.Info("aml alert created",
		zap.String("alert_id", created.ID),
		zap.String("alert_type", created.AlertType),
		zap.String("severity", created.Severity),
	)

	return created, nil
}

// CreateFraudAlert creates a new fraud alert (internal use by monitoring systems).
func (s *Service) CreateFraudAlert(ctx context.Context, alert *FraudAlert) (*FraudAlert, error) {
	created, err := s.createFraudAlert(ctx, alert)
	if err != nil {
		return nil, fmt.Errorf("create fraud alert: %w", err)
	}

	s.logger.Info("fraud alert created",
		zap.String("alert_id", created.ID),
		zap.String("alert_type", created.AlertType),
		zap.String("severity", created.Severity),
	)

	return created, nil
}

// CreateSanctionsHit creates a new sanctions screening hit.
func (s *Service) CreateSanctionsHit(ctx context.Context, hit *SanctionsHit) (*SanctionsHit, error) {
	created, err := s.createSanctionsHit(ctx, hit)
	if err != nil {
		return nil, fmt.Errorf("create sanctions hit: %w", err)
	}

	s.logger.Info("sanctions hit created",
		zap.String("hit_id", created.ID),
		zap.String("list_name", created.ListName),
		zap.String("matched_name", created.MatchedName),
	)

	return created, nil
}

// EscalateAMLAlert escalates an AML alert to a case.
func (s *Service) EscalateAMLAlert(ctx context.Context, alertID string, userID string, reason string) (*AMLAlert, error) {
	alert, err := s.escalateAMLAlert(ctx, alertID, userID, reason)
	if err != nil {
		return nil, fmt.Errorf("escalate aml alert: %w", err)
	}

	s.logger.Info("aml alert escalated",
		zap.String("alert_id", alertID),
		zap.String("escalated_by", userID),
	)

	return alert, nil
}

// EscalateSanctionsHit escalates a sanctions hit to a case.
func (s *Service) EscalateSanctionsHit(ctx context.Context, hitID string, userID string, reason string) (*SanctionsHit, error) {
	hit, err := s.escalateSanctionsHit(ctx, hitID, userID, reason)
	if err != nil {
		return nil, fmt.Errorf("escalate sanctions hit: %w", err)
	}

	s.logger.Info("sanctions hit escalated",
		zap.String("hit_id", hitID),
		zap.String("escalated_by", userID),
	)

	return hit, nil
}

// ListAMLRules retrieves AML rules.
func (s *Service) ListAMLRules(ctx context.Context) ([]AMLRule, error) {
	rules, err := s.listAMLRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("list aml rules: %w", err)
	}
	return rules, nil
}

// ListPEPMatches retrieves PEP matches.
func (s *Service) ListPEPMatches(ctx context.Context) ([]PEPMatch, error) {
	matches, err := s.listPEPMatches(ctx)
	if err != nil {
		return nil, fmt.Errorf("list pep matches: %w", err)
	}
	return matches, nil
}

// ListComplianceCases retrieves compliance cases with filtering.
func (s *Service) ListComplianceCases(ctx context.Context, filter ComplianceCaseFilter) ([]ComplianceCase, int64, error) {
	cases, total, err := s.listComplianceCases(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list compliance cases: %w", err)
	}
	return cases, total, nil
}

// GetComplianceCase retrieves a compliance case by ID.
func (s *Service) GetComplianceCase(ctx context.Context, id string) (*ComplianceCase, error) {
	c, err := s.getComplianceCase(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get compliance case: %w", err)
	}
	return c, nil
}

// CreateComplianceCase creates a new compliance case.
func (s *Service) CreateComplianceCase(ctx context.Context, params CreateComplianceCaseParams) (*ComplianceCase, error) {
	c, err := s.createComplianceCase(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create compliance case: %w", err)
	}

	s.logger.Info("compliance case created",
		zap.String("case_id", c.ID),
		zap.String("case_number", c.CaseNumber),
		zap.String("case_type", c.CaseType),
	)

	return c, nil
}

// UpdateComplianceCase updates a compliance case.
func (s *Service) UpdateComplianceCase(ctx context.Context, id string, params UpdateComplianceCaseParams) (*ComplianceCase, error) {
	c, err := s.updateComplianceCase(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update compliance case: %w", err)
	}

	s.logger.Info("compliance case updated",
		zap.String("case_id", c.ID),
		zap.String("status", c.Status),
	)

	return c, nil
}

// ListSTRRecords retrieves STR records with filtering.
func (s *Service) ListSTRRecords(ctx context.Context, filter STRRecordFilter) ([]STRRecord, int64, error) {
	records, total, err := s.listSTRRecords(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list str records: %w", err)
	}
	return records, total, nil
}

// GetSTRRecord retrieves an STR record by ID.
func (s *Service) GetSTRRecord(ctx context.Context, id string) (*STRRecord, error) {
	record, err := s.getSTRRecord(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get str record: %w", err)
	}
	return record, nil
}

// CreateSTRRecord creates a new STR record.
func (s *Service) CreateSTRRecord(ctx context.Context, params CreateSTRParams) (*STRRecord, error) {
	record, err := s.createSTRRecord(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create str record: %w", err)
	}

	s.logger.Info("str record created",
		zap.String("str_id", record.ID),
		zap.String("report_number", record.ReportNumber),
		zap.String("customer_id", record.CustomerID),
	)

	return record, nil
}

// SubmitSTR submits an STR to authorities.
func (s *Service) SubmitSTR(ctx context.Context, id string, params SubmitSTRParams) (*STRRecord, error) {
	record, err := s.submitSTR(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("submit str: %w", err)
	}

	s.logger.Info("str submitted",
		zap.String("str_id", record.ID),
		zap.String("submitted_by", params.SubmittedBy),
	)

	return record, nil
}

// CloseSTR closes an STR record.
func (s *Service) CloseSTR(ctx context.Context, id string, params CloseSTRParams) (*STRRecord, error) {
	record, err := s.closeSTR(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("close str: %w", err)
	}

	s.logger.Info("str closed",
		zap.String("str_id", record.ID),
		zap.String("closed_by", params.ClosedBy),
	)

	return record, nil
}
