package kyc

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// KYC Tier constants.
const (
	Tier1 = 1
	Tier2 = 2
	Tier3 = 3
)

// TopicCustomerKYCUpdated is the outbox topic published when a customer's KYC level changes.
const TopicCustomerKYCUpdated = "customer.kyc_updated"

// KYCUpdatedPayload is published to the outbox when a customer's KYC level changes.
// The worker consumes this event to sync the kyc_level on the CBS customer_account table.
type KYCUpdatedPayload struct {
	CustomerID string `json:"customer_id"`
	KYCLevel   int    `json:"kyc_level"`
}

// AuditAction represents a KYC audit action.
type AuditAction string

const (
	AuditActionCreated  AuditAction = "CREATED"
	AuditActionUpdated  AuditAction = "UPDATED"
	AuditActionVerified AuditAction = "VERIFIED"
	AuditActionRejected AuditAction = "REJECTED"
	AuditActionDeleted  AuditAction = "DELETED"
	AuditActionViewed   AuditAction = "VIEWED"
)

// VerificationStatus represents the KYC verification status.
type VerificationStatus string

const (
	VerificationPending  VerificationStatus = "PENDING"
	VerificationApproved VerificationStatus = "APPROVED"
	VerificationRejected VerificationStatus = "REJECTED"
	VerificationReview   VerificationStatus = "REVIEW"
)

// AuditLog represents a KYC audit log entry.
type AuditLog struct {
	ID            string          `json:"id"`
	CustomerID    *string         `json:"customer_id,omitempty"`
	BusinessID    *string         `json:"business_id,omitempty"`
	Action        AuditAction     `json:"action"`
	FieldChanged  *string         `json:"field_changed,omitempty"`
	PreviousValue *string         `json:"previous_value,omitempty"`
	NewValue      *string         `json:"new_value,omitempty"`
	ChangedBy     string          `json:"changed_by"`
	Reason        *string         `json:"reason,omitempty"`
	IPAddress     *string         `json:"ip_address,omitempty"`
	UserAgent     *string         `json:"user_agent,omitempty"`
	Metadata      json.RawMessage `json:"metadata,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
}

// TierRequirements represents KYC tier requirements and limits.
type TierRequirements struct {
	Tier                   int              `json:"tier"`
	Requirements           []string         `json:"requirements"`
	DailyDepositLimit      decimal.Decimal  `json:"daily_deposit_limit"`
	DailyWithdrawalLimit   decimal.Decimal  `json:"daily_withdrawal_limit"`
	CumulativeBalanceLimit *decimal.Decimal `json:"cumulative_balance_limit"`
	TokenRedemptionLimit   decimal.Decimal  `json:"token_redemption_limit"`
	Description            string           `json:"description"`
}

// RequirementInfo provides display info for a KYC requirement.
type RequirementInfo struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Type  string `json:"type"`
}

// TierLimits represents the limits for a KYC tier.
type TierLimits struct {
	DailyDepositLimit      decimal.Decimal  `json:"daily_deposit_limit"`
	DailyWithdrawalLimit   decimal.Decimal  `json:"daily_withdrawal_limit"`
	CumulativeBalanceLimit *decimal.Decimal `json:"cumulative_balance_limit"`
	TokenRedemptionLimit   decimal.Decimal  `json:"token_redemption_limit"`
}

// KYCStatus represents the current KYC status for a user.
type KYCStatus struct {
	Current CurrentTier `json:"current"`
	Next    *NextTier   `json:"next,omitempty"`
}

// CurrentTier represents the current KYC tier info.
type CurrentTier struct {
	Tier   int        `json:"tier"`
	Limits TierLimits `json:"limits"`
}

// NextTier represents the next KYC tier and its requirements.
type NextTier struct {
	Tier         int               `json:"tier"`
	Requirements []RequirementInfo `json:"requirements"`
}

// DailyLimits represents the daily transaction limits usage.
type DailyLimits struct {
	Date             string          `json:"date"`
	DepositTotal     decimal.Decimal `json:"deposit_total"`
	WithdrawalTotal  decimal.Decimal `json:"withdrawal_total"`
	TransactionCount int             `json:"transaction_count"`
	Limits           DailyLimitInfo  `json:"limits"`
	KYCLevel         int             `json:"kyc_level"`
}

// DailyLimitInfo represents remaining daily limits.
type DailyLimitInfo struct {
	DailyDepositLimit    decimal.Decimal `json:"daily_deposit_limit"`
	DailyWithdrawalLimit decimal.Decimal `json:"daily_withdrawal_limit"`
	DepositRemaining     decimal.Decimal `json:"deposit_remaining"`
	WithdrawalRemaining  decimal.Decimal `json:"withdrawal_remaining"`
}

// SubmitKYCParams contains parameters for submitting KYC data.
type SubmitKYCParams struct {
	// Identity documents
	NIN *string `json:"nin,omitempty"`
	BVN *string `json:"bvn,omitempty"`
	TIN *string `json:"tin,omitempty"`

	// Personal information
	DateOfBirth *string `json:"date_of_birth,omitempty"`
	Gender      *string `json:"gender,omitempty" validate:"omitempty,oneof=MALE FEMALE OTHER"`

	// Address
	Address           *string `json:"address,omitempty"`
	ProofOfAddressURL *string `json:"proof_of_address_url,omitempty"`

	// Document URLs
	VotersCardURL    *string `json:"voters_card_url,omitempty"`
	PassportURL      *string `json:"passport_url,omitempty"`
	DriverLicenseURL *string `json:"driver_license_url,omitempty"`
	UtilityBillURL   *string `json:"utility_bill_url,omitempty"`
	SelfieURL        *string `json:"selfie_url,omitempty"`

	// Tier 3
	SourceOfFunds *SourceOfFunds `json:"source_of_funds,omitempty"`
}

// SourceOfFunds represents source of funds information.
type SourceOfFunds struct {
	Type                  string  `json:"type" validate:"required,oneof=employment business savings investment inheritance other"`
	Description           *string `json:"description,omitempty"`
	SupportingDocumentURL *string `json:"supporting_document_url,omitempty"`
}

// SubmitConsentParams contains parameters for recording consent.
type SubmitConsentParams struct {
	DataProcessing bool   `json:"data_processing" validate:"required"`
	TermsAccepted  bool   `json:"terms_accepted" validate:"required"`
	TermsVersion   string `json:"terms_version" validate:"required"`
}

// CheckLimitParams contains parameters for checking transaction limits.
type CheckLimitParams struct {
	CustomerID     *string         `json:"customer_id,omitempty"`
	BusinessID     *string         `json:"business_id,omitempty"`
	KYCLevel       int             `json:"kyc_level"`
	Type           string          `json:"type"`
	Amount         decimal.Decimal `json:"amount"`
	CurrentBalance decimal.Decimal `json:"current_balance"`
}

// LimitResult represents the result of a transaction limit check.
type LimitResult struct {
	Allowed                bool            `json:"allowed"`
	Reason                 *string         `json:"reason,omitempty"`
	CurrentDepositTotal    decimal.Decimal `json:"current_deposit_total"`
	CurrentWithdrawalTotal decimal.Decimal `json:"current_withdrawal_total"`
	DailyDepositLimit      decimal.Decimal `json:"daily_deposit_limit"`
	DailyWithdrawalLimit   decimal.Decimal `json:"daily_withdrawal_limit"`
	CumulativeBalanceLimit decimal.Decimal `json:"cumulative_balance_limit"`
}

// CreateAuditLogParams contains parameters for creating a KYC audit log.
type CreateAuditLogParams struct {
	CustomerID    *string
	BusinessID    *string
	Action        AuditAction
	FieldChanged  *string
	PreviousValue *string
	NewValue      *string
	ChangedBy     string
	Reason        *string
	IPAddress     *string
	UserAgent     *string
	Metadata      json.RawMessage
}

// requirementLabels provides display labels for KYC requirements.
var requirementLabels = map[string]RequirementInfo{
	"phone_number":           {Name: "phone_number", Label: "Phone Number", Type: "text"},
	"email":                  {Name: "email", Label: "Email Address", Type: "text"},
	"name":                   {Name: "name", Label: "Full Name", Type: "text"},
	"nin":                    {Name: "nin", Label: "National Identification Number (NIN)", Type: "text"},
	"bvn":                    {Name: "bvn", Label: "Bank Verification Number (BVN)", Type: "text"},
	"address":                {Name: "address", Label: "Address", Type: "text"},
	"passport_url":           {Name: "passport_url", Label: "International Passport", Type: "file"},
	"voters_card_url":        {Name: "voters_card_url", Label: "Voter's Card", Type: "file"},
	"driver_license_url":     {Name: "driver_license_url", Label: "Driver's License", Type: "file"},
	"utility_bill_url":       {Name: "utility_bill_url", Label: "Utility Bill", Type: "file"},
	"selfie_url":             {Name: "selfie_url", Label: "Selfie Photo", Type: "file"},
	"enhanced_due_diligence": {Name: "enhanced_due_diligence", Label: "Enhanced Due Diligence", Type: "text"},
	"source_of_funds":        {Name: "source_of_funds", Label: "Source of Funds", Type: "text"},
	"date_of_birth":          {Name: "date_of_birth", Label: "Date of Birth", Type: "date"},
	"id_verification":        {Name: "id_verification", Label: "ID Verification", Type: "file"},
	"all_1":                  {Name: "all_1", Label: "All Tier 1 Requirements", Type: "text"},
	"all_2":                  {Name: "all_2", Label: "All Tier 2 Requirements", Type: "text"},
}

// GetRequirementInfo returns the display info for a requirement name.
func GetRequirementInfo(name string) RequirementInfo {
	if info, ok := requirementLabels[name]; ok {
		return info
	}
	return RequirementInfo{Name: name, Label: name, Type: "text"}
}

// KYCReview represents a KYC review request in the admin queue.
type KYCReview struct {
	ID             string          `json:"id"`
	CustomerID     string          `json:"customer_id"`
	CustomerName   string          `json:"customer_name"`
	CustomerEmail  string          `json:"customer_email"`
	CurrentTier    int             `json:"current_tier"`
	RequestedTier  int             `json:"requested_tier"`
	Status         string          `json:"status"`   // pending, in_review, approved, rejected
	Priority       string          `json:"priority"` // low, medium, high
	SubmittedData  json.RawMessage `json:"submitted_data,omitempty"`
	SubmittedAt    time.Time       `json:"submitted_at"`
	AssignedTo     *string         `json:"assigned_to,omitempty"`
	AssignedAt     *time.Time      `json:"assigned_at,omitempty"`
	ReviewedBy     *string         `json:"reviewed_by,omitempty"`
	ReviewedAt     *time.Time      `json:"reviewed_at,omitempty"`
	ReviewComments *string         `json:"review_comments,omitempty"`
	SLABreachAt    *time.Time      `json:"sla_breach_at,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// ReviewFilter represents filter options for the KYC review queue.
type ReviewFilter struct {
	Status        *string
	Priority      *string
	TierRequested *string
	AssignedTo    *string
	FromDate      *time.Time
	ToDate        *time.Time
	Page          int
	PerPage       int
}

// DefaultReviewFilter returns a default filter.
func DefaultReviewFilter() ReviewFilter {
	return ReviewFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Limit returns the pagination limit.
func (f ReviewFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// Offset returns the pagination offset.
func (f ReviewFilter) Offset() int {
	if f.Page <= 0 {
		return 0
	}
	return (f.Page - 1) * f.Limit()
}
