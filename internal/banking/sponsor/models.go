package sponsor

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// Sponsor represents a sponsor bank/payment provider.
type Sponsor struct {
	ID             int64           `json:"id"`
	Code           string          `json:"code"`
	Name           string          `json:"name"`
	SwiftCode      *string         `json:"swift_code,omitempty"`
	Country        string          `json:"country"`
	ContactPerson  *string         `json:"contact_person,omitempty"`
	ContactEmail   *string         `json:"contact_email,omitempty"`
	ContactPhone   *string         `json:"contact_phone,omitempty"`
	APIBaseURL     string          `json:"api_base_url"`
	CredentialsRef *string         `json:"credentials_ref,omitempty"`
	Capabilities   json.RawMessage `json:"capabilities,omitempty"`
	IsActive       bool            `json:"is_active"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// CreateSponsorParams contains parameters for creating a sponsor.
type CreateSponsorParams struct {
	Code           string         `json:"code" validate:"required"`
	Name           string         `json:"name" validate:"required"`
	SwiftCode      *string        `json:"swift_code,omitempty"`
	Country        string         `json:"country" validate:"required,len=2"`
	ContactPerson  *string        `json:"contact_person,omitempty"`
	ContactEmail   *string        `json:"contact_email,omitempty"`
	ContactPhone   *string        `json:"contact_phone,omitempty"`
	APIBaseURL     string         `json:"api_base_url" validate:"required,url"`
	CredentialsRef *string        `json:"credentials_ref,omitempty"`
	Capabilities   map[string]any `json:"capabilities,omitempty"`
}

// UpdateSponsorParams contains parameters for updating a sponsor.
type UpdateSponsorParams struct {
	Name           *string        `json:"name,omitempty"`
	SwiftCode      *string        `json:"swift_code,omitempty"`
	ContactPerson  *string        `json:"contact_person,omitempty"`
	ContactEmail   *string        `json:"contact_email,omitempty"`
	ContactPhone   *string        `json:"contact_phone,omitempty"`
	APIBaseURL     *string        `json:"api_base_url,omitempty"`
	CredentialsRef *string        `json:"credentials_ref,omitempty"`
	Capabilities   map[string]any `json:"capabilities,omitempty"`
}

// SponsorFilter contains filters for listing sponsors.
type SponsorFilter struct {
	Country  *string `json:"country,omitempty"`
	IsActive *bool   `json:"is_active,omitempty"`
	Page     int     `json:"page"`
	PerPage  int     `json:"per_page"`
}

// DefaultSponsorFilter returns a filter with default pagination values.
func DefaultSponsorFilter() SponsorFilter {
	return SponsorFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f SponsorFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f SponsorFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}

// NostroAccount represents a nostro account at a sponsor bank.
type NostroAccount struct {
	ID                   int64           `json:"id"`
	SponsorID            int64           `json:"sponsor_id"`
	SponsorAccountCode   string          `json:"sponsor_account_code"`
	AccountNumber        string          `json:"account_number"`
	Name                 string          `json:"name"`
	Type                 string          `json:"type"`
	Currency             string          `json:"currency"`
	CurrentBalance       decimal.Decimal `json:"current_balance"`
	AvailableBalance     decimal.Decimal `json:"available_balance"`
	LastStatementDate    *time.Time      `json:"last_statement_date,omitempty"`
	ReconciliationStatus string          `json:"reconciliation_status"`
	LastReconciledAt     *time.Time      `json:"last_reconciled_at,omitempty"`
	IsPrimary            bool            `json:"is_primary"`
	Description          *string         `json:"description,omitempty"`
	IsActive             bool            `json:"is_active"`
	CreatedAt            time.Time       `json:"created_at"`
	UpdatedAt            time.Time       `json:"updated_at"`
}

// CreateNostroAccountParams contains parameters for creating a nostro account.
type CreateNostroAccountParams struct {
	SponsorID          int64   `json:"sponsor_id" validate:"required"`
	SponsorAccountCode string  `json:"sponsor_account_code" validate:"required"`
	AccountNumber      string  `json:"account_number" validate:"required"`
	Name               string  `json:"name" validate:"required"`
	Type               string  `json:"type" validate:"required"`
	Currency           string  `json:"currency" validate:"required,len=3"`
	Description        *string `json:"description,omitempty"`
}

// UpdateNostroAccountParams contains parameters for updating a nostro account.
type UpdateNostroAccountParams struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// Instruction represents a payment instruction to a sponsor.
type Instruction struct {
	ID                       int64            `json:"id"`
	InstructionID            string           `json:"instruction_id"`
	InstructionReference     string           `json:"instruction_reference"`
	TransactionID            string           `json:"transaction_id"`
	TokenID                  *string          `json:"token_id,omitempty"`
	InstructionType          string           `json:"instruction_type"`
	SponsorID                int64            `json:"sponsor_id"`
	SponsorNostroAccountID   *int64           `json:"sponsor_nostro_account_id,omitempty"`
	Channel                  string           `json:"channel"`
	Scheme                   *string          `json:"scheme,omitempty"`
	Amount                   *decimal.Decimal `json:"amount,omitempty"`
	Currency                 string           `json:"currency"`
	BeneficiaryAccountNumber string           `json:"beneficiary_account_number"`
	BeneficiaryAccountName   *string          `json:"beneficiary_account_name,omitempty"`
	BeneficiaryBankCode      string           `json:"beneficiary_bank_code"`
	Status                   string           `json:"status"`
	Attempts                 int              `json:"attempts"`
	MaxAttempts              int              `json:"max_attempts"`
	LastAttemptAt            *time.Time       `json:"last_attempt_at,omitempty"`
	NextRetryAt              *time.Time       `json:"next_retry_at,omitempty"`
	SponsorReference         *string          `json:"sponsor_reference,omitempty"`
	NIBSSSessionID           *string          `json:"nibss_session_id,omitempty"`
	ResponseCode             *string          `json:"response_code,omitempty"`
	ResponseMessage          *string          `json:"response_message,omitempty"`
	CreatedAt                time.Time        `json:"created_at"`
	SentAt                   *time.Time       `json:"sent_at,omitempty"`
	CompletedAt              *time.Time       `json:"completed_at,omitempty"`
	FailedAt                 *time.Time       `json:"failed_at,omitempty"`
	ErrorMessage             *string          `json:"error_message,omitempty"`
	ErrorDetails             json.RawMessage  `json:"error_details,omitempty"`
	NIBSSFee                 decimal.Decimal  `json:"nibss_fee"`
	SponsorFee               decimal.Decimal  `json:"sponsor_fee"`
	JournalEntryID           *int64           `json:"journal_entry_id,omitempty"`
	Metadata                 json.RawMessage  `json:"metadata,omitempty"`
	UpdatedAt                time.Time        `json:"updated_at"`
}

// Instruction status constants.
const (
	InstructionStatusPending    = "pending"
	InstructionStatusProcessing = "processing"
	InstructionStatusSent       = "sent"
	InstructionStatusCompleted  = "completed"
	InstructionStatusFailed     = "failed"
)

// CreateInstructionParams contains parameters for creating an instruction.
type CreateInstructionParams struct {
	TransactionID            string           `json:"transaction_id" validate:"required"`
	TokenID                  *string          `json:"token_id,omitempty"`
	InstructionType          string           `json:"instruction_type" validate:"required"`
	SponsorID                int64            `json:"sponsor_id" validate:"required"`
	SponsorNostroAccountID   *int64           `json:"sponsor_nostro_account_id,omitempty"`
	Channel                  string           `json:"channel" validate:"required"`
	Scheme                   *string          `json:"scheme,omitempty"`
	Amount                   *decimal.Decimal `json:"amount,omitempty"`
	Currency                 string           `json:"currency" validate:"required,len=3"`
	BeneficiaryAccountNumber string           `json:"beneficiary_account_number" validate:"required"`
	BeneficiaryAccountName   *string          `json:"beneficiary_account_name,omitempty"`
	BeneficiaryBankCode      string           `json:"beneficiary_bank_code" validate:"required"`
	MaxAttempts              int              `json:"max_attempts"`
	Metadata                 map[string]any   `json:"metadata,omitempty"`
}

// UpdateInstructionStatusParams contains parameters for updating instruction status.
type UpdateInstructionStatusParams struct {
	Status           string  `json:"status" validate:"required"`
	SponsorReference *string `json:"sponsor_reference,omitempty"`
	NIBSSSessionID   *string `json:"nibss_session_id,omitempty"`
	ResponseCode     *string `json:"response_code,omitempty"`
	ResponseMessage  *string `json:"response_message,omitempty"`
	ErrorMessage     *string `json:"error_message,omitempty"`
}

// InstructionFilter contains filters for listing instructions.
type InstructionFilter struct {
	SponsorID       *int64     `json:"sponsor_id,omitempty"`
	Status          *string    `json:"status,omitempty"`
	InstructionType *string    `json:"instruction_type,omitempty"`
	TransactionID   *string    `json:"transaction_id,omitempty"`
	FromDate        *time.Time `json:"from_date,omitempty"`
	ToDate          *time.Time `json:"to_date,omitempty"`
	Page            int        `json:"page"`
	PerPage         int        `json:"per_page"`
}

// DefaultInstructionFilter returns a filter with default pagination values.
func DefaultInstructionFilter() InstructionFilter {
	return InstructionFilter{
		Page:    1,
		PerPage: 20,
	}
}

// Offset returns the pagination offset.
func (f InstructionFilter) Offset() int {
	return (f.Page - 1) * f.PerPage
}

// Limit returns the pagination limit.
func (f InstructionFilter) Limit() int {
	if f.PerPage <= 0 {
		return 20
	}
	if f.PerPage > 100 {
		return 100
	}
	return f.PerPage
}
