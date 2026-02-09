package kyc

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/operations"
	"github.com/promeys/promeys-go/internal/operations/customer"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides KYC management functionality.
type Service struct {
	db              *postgres.DB
	logger          *zap.Logger
	customerService *customer.Service
	outbox          operations.EventOutbox
}

// NewService creates a new KYC service.
// outbox may be nil; if set, SubmitKYC will publish a customer.kyc_updated event when the KYC level changes.
func NewService(db *postgres.DB, logger *zap.Logger, customerService *customer.Service, outbox operations.EventOutbox) *Service {
	return &Service{
		db:              db,
		logger:          logger,
		customerService: customerService,
		outbox:          outbox,
	}
}

// GetStatus returns the current KYC status for a user.
func (s *Service) GetStatus(ctx context.Context, userID, userType string) (*KYCStatus, error) {
	var kycLevel int

	if userType == "customer" {
		cust, err := s.customerService.GetByID(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("get customer: %w", err)
		}
		kycLevel = int(cust.KYCLevel)
	} else if userType == "business" {
		// For businesses, we would need business service
		// For now, default to tier 1
		kycLevel = Tier1
	} else {
		kycLevel = Tier1
	}

	// Get current tier requirements
	currentReqs, err := s.getTierRequirements(ctx, kycLevel)
	if err != nil {
		return nil, fmt.Errorf("get tier requirements: %w", err)
	}

	status := &KYCStatus{
		Current: CurrentTier{
			Tier: kycLevel,
			Limits: TierLimits{
				DailyDepositLimit:      currentReqs.DailyDepositLimit,
				DailyWithdrawalLimit:   currentReqs.DailyWithdrawalLimit,
				CumulativeBalanceLimit: currentReqs.CumulativeBalanceLimit,
				TokenRedemptionLimit:   currentReqs.TokenRedemptionLimit,
			},
		},
	}

	// Get next tier requirements if not at max tier
	if kycLevel < Tier3 {
		nextReqs, err := s.getTierRequirements(ctx, kycLevel+1)
		if err != nil {
			return nil, fmt.Errorf("get next tier requirements: %w", err)
		}

		reqInfos := make([]RequirementInfo, len(nextReqs.Requirements))
		for i, req := range nextReqs.Requirements {
			reqInfos[i] = GetRequirementInfo(req)
		}

		status.Next = &NextTier{
			Tier:         kycLevel + 1,
			Requirements: reqInfos,
		}
	}

	return status, nil
}

// GetTierRequirements returns the requirements for a specific KYC tier.
func (s *Service) GetTierRequirements(ctx context.Context, tier int) (*TierRequirements, error) {
	if tier < Tier1 || tier > Tier3 {
		return nil, ErrInvalidTier
	}

	return s.getTierRequirements(ctx, tier)
}

// SubmitKYC processes a KYC data submission for a customer.
func (s *Service) SubmitKYC(ctx context.Context, customerID string, params SubmitKYCParams, ipAddress, userAgent *string) error {
	// Validate at least one field is provided
	if !hasKYCData(params) {
		return ErrKYCDataRequired
	}

	// Get current customer
	cust, err := s.customerService.GetByID(ctx, customerID)
	if err != nil {
		return fmt.Errorf("get customer: %w", err)
	}

	var bvnHash, ninHash *string

	// Hash BVN if provided and check uniqueness
	if params.BVN != nil && *params.BVN != "" {
		hash := hashSHA256(*params.BVN)
		exists, err := s.checkBVNExists(ctx, hash, customerID)
		if err != nil {
			return fmt.Errorf("check bvn exists: %w", err)
		}
		if exists {
			return ErrBVNAlreadyExists
		}
		bvnHash = &hash
	}

	// Hash NIN if provided and check uniqueness
	if params.NIN != nil && *params.NIN != "" {
		hash := hashSHA256(*params.NIN)
		exists, err := s.checkNINExists(ctx, hash, customerID)
		if err != nil {
			return fmt.Errorf("check nin exists: %w", err)
		}
		if exists {
			return ErrNINAlreadyExists
		}
		ninHash = &hash
	}

	// Calculate new KYC level
	newLevel := calculateKYCLevel(cust, params, bvnHash, ninHash)

	// Update customer KYC data
	updateParams := customer.UpdateKYCParams{
		KYCLevel: customer.KYCLevel(newLevel),
	}
	if bvnHash != nil {
		updateParams.BVN = params.BVN
	}
	if ninHash != nil {
		updateParams.NIN = params.NIN
	}

	if _, err := s.customerService.UpdateKYC(ctx, customerID, updateParams); err != nil {
		return fmt.Errorf("update customer kyc: %w", err)
	}

	// Publish customer.kyc_updated event so the worker can sync kyc_level on the CBS customer_account table.
	if s.outbox != nil && newLevel > int(cust.KYCLevel) {
		payload := KYCUpdatedPayload{CustomerID: customerID, KYCLevel: newLevel}
		if err := s.outbox.Append(ctx, nil, TopicCustomerKYCUpdated, "customer", customerID, payload, nil); err != nil {
			s.logger.Warn("failed to publish customer.kyc_updated event",
				zap.String("customer_id", customerID),
				zap.Error(err),
			)
		}
	}

	// Create audit log
	metadata, _ := json.Marshal(map[string]interface{}{
		"submitted_fields": getSubmittedFields(params),
		"new_level":        newLevel,
		"previous_level":   int(cust.KYCLevel),
	})

	_, err = s.createAuditLog(ctx, CreateAuditLogParams{
		CustomerID: &customerID,
		Action:     AuditActionUpdated,
		FieldChanged: func() *string {
			s := "kyc_data"
			return &s
		}(),
		ChangedBy: customerID,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Metadata:  metadata,
	})
	if err != nil {
		s.logger.Warn("failed to create kyc audit log", zap.Error(err))
	}

	s.logger.Info("kyc data submitted",
		zap.String("customer_id", customerID),
		zap.Int("new_level", newLevel),
	)

	return nil
}

// SubmitConsent records consent for a customer (NDPR compliance).
func (s *Service) SubmitConsent(ctx context.Context, customerID string, params SubmitConsentParams, ipAddress *string) error {
	// Build consent object
	consent := map[string]interface{}{
		"data_processing": params.DataProcessing,
		"terms_accepted":  params.TermsAccepted,
		"terms_version":   params.TermsVersion,
		"consented_at":    time.Now().UTC().Format(time.RFC3339),
	}
	if ipAddress != nil {
		consent["consent_ip"] = *ipAddress
	}

	// Get current customer to update metadata
	cust, err := s.customerService.GetByID(ctx, customerID)
	if err != nil {
		return fmt.Errorf("get customer: %w", err)
	}

	// Merge consent into existing metadata
	var metadata map[string]interface{}
	if cust.Metadata != nil {
		if err := json.Unmarshal(cust.Metadata, &metadata); err != nil {
			metadata = make(map[string]interface{})
		}
	} else {
		metadata = make(map[string]interface{})
	}
	metadata["consent"] = consent

	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}

	// Update customer metadata
	if _, err := s.customerService.Update(ctx, customerID, customer.UpdateParams{
		Metadata: metadataJSON,
	}); err != nil {
		return fmt.Errorf("update customer metadata: %w", err)
	}

	// Create audit log
	auditMeta, _ := json.Marshal(map[string]interface{}{
		"consent_given": true,
		"terms_version": params.TermsVersion,
	})

	_, err = s.createAuditLog(ctx, CreateAuditLogParams{
		CustomerID: &customerID,
		Action:     AuditActionUpdated,
		FieldChanged: func() *string {
			s := "consent"
			return &s
		}(),
		ChangedBy: customerID,
		IPAddress: ipAddress,
		Metadata:  auditMeta,
	})
	if err != nil {
		s.logger.Warn("failed to create consent audit log", zap.Error(err))
	}

	s.logger.Info("consent recorded",
		zap.String("customer_id", customerID),
		zap.String("terms_version", params.TermsVersion),
	)

	return nil
}

// GetDailyLimits returns the daily transaction limits usage for a user.
func (s *Service) GetDailyLimits(ctx context.Context, userID, userType string) (*DailyLimits, error) {
	var customerID, businessID *string
	var kycLevel int

	if userType == "customer" {
		customerID = &userID
		cust, err := s.customerService.GetByID(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("get customer: %w", err)
		}
		kycLevel = int(cust.KYCLevel)
	} else if userType == "business" {
		businessID = &userID
		kycLevel = Tier1 // Default for businesses
	} else {
		return nil, fmt.Errorf("invalid user type: %s", userType)
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)

	// Get daily usage
	usage, err := s.getDailyUsage(ctx, customerID, businessID, today)
	if err != nil {
		return nil, fmt.Errorf("get daily usage: %w", err)
	}

	// Get tier limits
	tierReqs, err := s.getTierRequirements(ctx, kycLevel)
	if err != nil {
		return nil, fmt.Errorf("get tier requirements: %w", err)
	}

	// Calculate remaining limits
	depositRemaining := tierReqs.DailyDepositLimit.Sub(usage.DepositTotal)
	if depositRemaining.IsNegative() {
		depositRemaining = decimal.Zero
	}

	withdrawalRemaining := tierReqs.DailyWithdrawalLimit.Sub(usage.WithdrawalTotal)
	if withdrawalRemaining.IsNegative() {
		withdrawalRemaining = decimal.Zero
	}

	return &DailyLimits{
		Date:             today.Format("2006-01-02"),
		DepositTotal:     usage.DepositTotal,
		WithdrawalTotal:  usage.WithdrawalTotal,
		TransactionCount: usage.TransactionCount,
		Limits: DailyLimitInfo{
			DailyDepositLimit:    tierReqs.DailyDepositLimit,
			DailyWithdrawalLimit: tierReqs.DailyWithdrawalLimit,
			DepositRemaining:     depositRemaining,
			WithdrawalRemaining:  withdrawalRemaining,
		},
		KYCLevel: kycLevel,
	}, nil
}

// CheckDepositLimit implements the operations.KYCService interface.
// It checks whether a customer deposit would exceed their KYC daily or cumulative balance limits.
func (s *Service) CheckDepositLimit(ctx context.Context, customerID string, amount decimal.Decimal, currency string) (bool, string, error) {
	cust, err := s.customerService.GetByID(ctx, customerID)
	if err != nil {
		return false, "", fmt.Errorf("get customer: %w", err)
	}

	balance, err := s.getEffectiveBalance(ctx, customerID, currency)
	if err != nil {
		return false, "", fmt.Errorf("get effective balance: %w", err)
	}

	result, err := s.checkTransactionLimit(ctx, CheckLimitParams{
		CustomerID:     &customerID,
		KYCLevel:       int(cust.KYCLevel),
		Type:           "deposit",
		Amount:         amount,
		CurrentBalance: balance,
	})
	if err != nil {
		return false, "", fmt.Errorf("check transaction limit: %w", err)
	}

	reason := ""
	if result.Reason != nil {
		reason = *result.Reason
	}
	return result.Allowed, reason, nil
}

// CheckLimit checks if a transaction is within KYC tier limits (read-only).
func (s *Service) CheckLimit(ctx context.Context, params CheckLimitParams) (*LimitResult, error) {
	return s.checkTransactionLimit(ctx, params)
}

// EnforceLimit atomically enforces and tracks KYC tier limits.
// Must be called within the same database transaction as the wallet posting.
func (s *Service) EnforceLimit(ctx context.Context, tx *sql.Tx, params CheckLimitParams) (*LimitResult, error) {
	return s.enforceTransactionLimit(ctx, tx, params)
}

// ReverseLimit reverses a previously enforced limit (for refunds/expirations).
func (s *Service) ReverseLimit(ctx context.Context, tx *sql.Tx, customerID, businessID *string, limitType string, amount decimal.Decimal) error {
	success, err := s.reverseTransactionLimit(ctx, tx, customerID, businessID, limitType, amount)
	if err != nil {
		return fmt.Errorf("reverse transaction limit: %w", err)
	}
	if !success {
		s.logger.Warn("no transaction limit record found to reverse",
			zap.Stringp("customer_id", customerID),
			zap.Stringp("business_id", businessID),
			zap.String("type", limitType),
		)
	}
	return nil
}

// GetEffectiveBalance gets the effective balance for limit calculations.
func (s *Service) GetEffectiveBalance(ctx context.Context, customerID, currency string) (decimal.Decimal, error) {
	return s.getEffectiveBalance(ctx, customerID, currency)
}

// CreateAuditLog creates a KYC audit log entry.
func (s *Service) CreateAuditLog(ctx context.Context, params CreateAuditLogParams) (*AuditLog, error) {
	return s.createAuditLog(ctx, params)
}

// GetAuditLog lists audit log entries for a customer or business.
func (s *Service) GetAuditLog(ctx context.Context, customerID, businessID *string) ([]AuditLog, error) {
	return s.listAuditLogs(ctx, customerID, businessID)
}

// hashSHA256 returns the SHA-256 hash of the input string.
func hashSHA256(input string) string {
	hash := sha256.Sum256([]byte(input))
	return hex.EncodeToString(hash[:])
}

// hasKYCData checks if any KYC field is provided.
func hasKYCData(params SubmitKYCParams) bool {
	return params.NIN != nil ||
		params.BVN != nil ||
		params.TIN != nil ||
		params.DateOfBirth != nil ||
		params.Gender != nil ||
		params.Address != nil ||
		params.ProofOfAddressURL != nil ||
		params.VotersCardURL != nil ||
		params.PassportURL != nil ||
		params.DriverLicenseURL != nil ||
		params.UtilityBillURL != nil ||
		params.SelfieURL != nil ||
		params.SourceOfFunds != nil
}

// getSubmittedFields returns a list of submitted KYC field names.
func getSubmittedFields(params SubmitKYCParams) []string {
	var fields []string
	if params.NIN != nil {
		fields = append(fields, "nin")
	}
	if params.BVN != nil {
		fields = append(fields, "bvn")
	}
	if params.TIN != nil {
		fields = append(fields, "tin")
	}
	if params.DateOfBirth != nil {
		fields = append(fields, "date_of_birth")
	}
	if params.Gender != nil {
		fields = append(fields, "gender")
	}
	if params.Address != nil {
		fields = append(fields, "address")
	}
	if params.ProofOfAddressURL != nil {
		fields = append(fields, "proof_of_address_url")
	}
	if params.VotersCardURL != nil {
		fields = append(fields, "voters_card_url")
	}
	if params.PassportURL != nil {
		fields = append(fields, "passport_url")
	}
	if params.DriverLicenseURL != nil {
		fields = append(fields, "driver_license_url")
	}
	if params.UtilityBillURL != nil {
		fields = append(fields, "utility_bill_url")
	}
	if params.SelfieURL != nil {
		fields = append(fields, "selfie_url")
	}
	if params.SourceOfFunds != nil {
		fields = append(fields, "source_of_funds")
	}
	return fields
}

// calculateKYCLevel determines the KYC level based on submitted data.
func calculateKYCLevel(cust *customer.Customer, params SubmitKYCParams, bvnHash, ninHash *string) int {
	currentLevel := int(cust.KYCLevel)

	// Check for Tier 2 requirements:
	// - BVN (either existing or newly submitted)
	// - Address
	// - At least one document
	hasBVN := cust.BVN != nil || bvnHash != nil
	hasAddress := params.Address != nil
	hasDocument := params.PassportURL != nil ||
		params.VotersCardURL != nil ||
		params.DriverLicenseURL != nil ||
		params.UtilityBillURL != nil ||
		params.SelfieURL != nil

	if hasBVN && hasAddress && hasDocument {
		if currentLevel < Tier2 {
			return Tier2
		}
	}

	// Tier 3 requires manual verification by admin
	// Cannot be auto-calculated from submitted data

	return currentLevel
}

// ListKYCReviews returns the KYC review queue.
func (s *Service) ListKYCReviews(ctx context.Context, filter ReviewFilter) ([]KYCReview, int64, error) {
	return s.listKYCReviews(ctx, filter)
}

// GetKYCReview returns a specific KYC review.
func (s *Service) GetKYCReview(ctx context.Context, id string) (*KYCReview, error) {
	review, err := s.getKYCReview(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get kyc review: %w", err)
	}
	return review, nil
}

// AssignKYCReview assigns a KYC review to an admin.
func (s *Service) AssignKYCReview(ctx context.Context, id string, assignedTo string) (*KYCReview, error) {
	review, err := s.assignKYCReview(ctx, id, assignedTo)
	if err != nil {
		return nil, fmt.Errorf("assign kyc review: %w", err)
	}

	s.logger.Info("kyc review assigned",
		zap.String("review_id", id),
		zap.String("assigned_to", assignedTo),
	)

	return review, nil
}

// ApproveKYC approves a KYC review and updates the customer's tier.
func (s *Service) ApproveKYC(ctx context.Context, reviewID string, adminID string, tier int, comments string) (*KYCReview, error) {
	review, err := s.approveKYCReview(ctx, reviewID, adminID, tier, comments)
	if err != nil {
		return nil, fmt.Errorf("approve kyc: %w", err)
	}

	// Update customer KYC level
	_, err = s.customerService.UpdateKYC(ctx, review.CustomerID, customer.UpdateKYCParams{
		KYCLevel: customer.KYCLevel(tier),
	})
	if err != nil {
		s.logger.Error("failed to update customer kyc after approval",
			zap.String("customer_id", review.CustomerID),
			zap.Error(err),
		)
	}

	// Publish event
	if s.outbox != nil {
		payload := KYCUpdatedPayload{CustomerID: review.CustomerID, KYCLevel: tier}
		if err := s.outbox.Append(ctx, nil, TopicCustomerKYCUpdated, "customer", review.CustomerID, payload, nil); err != nil {
			s.logger.Warn("failed to publish customer.kyc_updated event",
				zap.String("customer_id", review.CustomerID),
				zap.Error(err),
			)
		}
	}

	s.logger.Info("kyc review approved",
		zap.String("review_id", reviewID),
		zap.String("admin_id", adminID),
		zap.Int("tier", tier),
	)

	return review, nil
}

// RejectKYC rejects a KYC review.
func (s *Service) RejectKYC(ctx context.Context, reviewID string, adminID string, reason string) (*KYCReview, error) {
	review, err := s.rejectKYCReview(ctx, reviewID, adminID, reason)
	if err != nil {
		return nil, fmt.Errorf("reject kyc: %w", err)
	}

	s.logger.Info("kyc review rejected",
		zap.String("review_id", reviewID),
		zap.String("admin_id", adminID),
		zap.String("reason", reason),
	)

	return review, nil
}
