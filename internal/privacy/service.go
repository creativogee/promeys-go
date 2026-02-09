package privacy

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides privacy/NDPR management functionality.
type Service struct {
	db        *postgres.DB
	logger    *zap.Logger
	published PublishedPolicy
}

// NewService creates a new privacy service.
func NewService(db *postgres.DB, logger *zap.Logger, published PublishedPolicy) *Service {
	return &Service{
		db:        db,
		logger:    logger,
		published: published,
	}
}

// PublishedPolicy returns the configured pointer to the immutable policy document.
func (s *Service) PublishedPolicy() PublishedPolicy {
	return s.published
}

// ListDSRRequests retrieves DSR requests with filtering.
func (s *Service) ListDSRRequests(ctx context.Context, filter DSRFilter) ([]DSRRequest, int64, error) {
	return s.listDSRRequests(ctx, filter)
}

// GetDSRRequest retrieves a DSR request by ID.
func (s *Service) GetDSRRequest(ctx context.Context, id string) (*DSRRequest, error) {
	dsr, err := s.getDSRRequest(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get dsr request: %w", err)
	}
	return dsr, nil
}

// CreateDSR creates a new Data Subject Rights request.
func (s *Service) CreateDSR(ctx context.Context, params CreateDSRParams) (*DSRRequest, error) {
	// NDPR requires fulfilling within 30 days
	slaDeadline := time.Now().Add(30 * 24 * time.Hour)

	dsr, err := s.createDSRRequest(ctx, params, slaDeadline)
	if err != nil {
		return nil, fmt.Errorf("create dsr: %w", err)
	}

	s.logger.Info("dsr request created",
		zap.String("dsr_id", dsr.ID),
		zap.String("customer_id", params.CustomerID),
		zap.String("request_type", string(params.RequestType)),
	)

	return dsr, nil
}

// AssignDSR assigns a DSR request to an admin.
func (s *Service) AssignDSR(ctx context.Context, params AssignDSRParams) (*DSRRequest, error) {
	dsr, err := s.assignDSRRequest(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("assign dsr: %w", err)
	}

	s.logger.Info("dsr request assigned",
		zap.String("dsr_id", params.DSRID),
		zap.String("assigned_to", params.AssignedTo),
	)

	return dsr, nil
}

// FulfillDSR fulfills a Data Subject Rights request.
func (s *Service) FulfillDSR(ctx context.Context, params FulfillDSRParams) (*DSRRequest, error) {
	dsr, err := s.fulfillDSRRequest(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("fulfill dsr: %w", err)
	}

	s.logger.Info("dsr request fulfilled",
		zap.String("dsr_id", params.DSRID),
		zap.String("resolution", params.Resolution),
	)

	return dsr, nil
}

// GetDashboardStats retrieves NDPR dashboard statistics.
func (s *Service) GetDashboardStats(ctx context.Context) (*NDPRDashboardStats, error) {
	stats, err := s.getNDPRDashboardStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("get dashboard stats: %w", err)
	}
	return stats, nil
}

// ListConsents retrieves consent records for a customer.
func (s *Service) ListConsents(ctx context.Context, customerID string) ([]ConsentRecord, error) {
	consents, err := s.listConsents(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("list consents: %w", err)
	}
	return consents, nil
}

// UpdateConsent updates a customer's consent record.
func (s *Service) UpdateConsent(ctx context.Context, customerID string, consentType string, params UpdateConsentParams, ipAddress *string) (*ConsentRecord, error) {
	if params.Granted {
		if params.Version == "" && s.published.Version != "" {
			params.Version = s.published.Version
		}
		if params.PolicyURI == "" && s.published.URI != "" {
			params.PolicyURI = s.published.URI
		}
		if params.PolicyContentSHA256 == "" && s.published.ContentSHA256 != "" {
			params.PolicyContentSHA256 = s.published.ContentSHA256
		}
	}

	consent, err := s.updateConsent(ctx, customerID, consentType, params, ipAddress)
	if err != nil {
		return nil, fmt.Errorf("update consent: %w", err)
	}

	s.logger.Info("consent updated",
		zap.String("customer_id", customerID),
		zap.String("consent_type", consentType),
		zap.Bool("granted", params.Granted),
	)

	return consent, nil
}

// CreateDataBreach creates a new data breach record.
func (s *Service) CreateDataBreach(ctx context.Context, params CreateDataBreachParams) (*DataBreach, error) {
	breach, err := s.createDataBreach(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create data breach: %w", err)
	}

	s.logger.Info("data breach recorded",
		zap.String("breach_id", breach.ID),
		zap.String("severity", breach.Severity),
		zap.Int64("affected_records", breach.AffectedRecords),
	)

	return breach, nil
}

// GetDataBreach retrieves a data breach by ID.
func (s *Service) GetDataBreach(ctx context.Context, id string) (*DataBreach, error) {
	breach, err := s.getDataBreach(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get data breach: %w", err)
	}
	return breach, nil
}

// ListDataBreaches retrieves data breaches with pagination.
func (s *Service) ListDataBreaches(ctx context.Context, page, perPage int) ([]DataBreach, int64, error) {
	return s.listDataBreaches(ctx, page, perPage)
}

// ReportToNDPC marks a data breach as reported to the NDPC (Nigerian Data Protection Commission).
func (s *Service) ReportToNDPC(ctx context.Context, breachID string) (*DataBreach, error) {
	breach, err := s.reportBreachToNDPC(ctx, breachID)
	if err != nil {
		return nil, fmt.Errorf("report to ndpc: %w", err)
	}

	s.logger.Info("data breach reported to NDPC",
		zap.String("breach_id", breachID),
	)

	return breach, nil
}

// ReportToCustomers marks a data breach as reported to affected customers.
func (s *Service) ReportToCustomers(ctx context.Context, breachID string) (*DataBreach, error) {
	breach, err := s.reportBreachToCustomers(ctx, breachID)
	if err != nil {
		return nil, fmt.Errorf("report to customers: %w", err)
	}

	s.logger.Info("data breach reported to customers",
		zap.String("breach_id", breachID),
	)

	return breach, nil
}
