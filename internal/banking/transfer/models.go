package transfer

import (
	"github.com/shopspring/decimal"
)

// CreateTransferParams contains parameters for creating a wallet-to-wallet transfer.
// Recipient is resolved via account_number + bank_code (NUBAN lookup).
// Fee amounts are computed by the transfer service using banking/fee (fee_config).
type CreateTransferParams struct {
	Amount           decimal.Decimal `json:"amount" validate:"required,gt=0"`
	SenderCustomerID *string         `json:"sender_customer_id,omitempty"`
	SenderBusinessID *string         `json:"sender_business_id,omitempty"`
	// RecipientCustomerID and RecipientBusinessID: either from API (recipient_business_id/recipient_customer_id) or populated by account_number lookup
	RecipientCustomerID *string        `json:"-"`
	RecipientBusinessID *string        `json:"-"`
	AccountNumber       *string        `json:"account_number,omitempty"` // Resolve recipient via NUBAN lookup; or omit when Recipient*ID provided
	BankCode            *string        `json:"bank_code,omitempty"`      // Required. Promeys: "001"
	Currency            string         `json:"currency" validate:"required,len=3"`
	Country             string         `json:"country" validate:"required"`
	Narration           *string        `json:"narration,omitempty"`
	Reference           string         `json:"reference" validate:"required"`
	ConsumerReference   *string        `json:"consumer_reference,omitempty"` // Third-party reference (e.g. merchant order ID);
	IsGeopay            bool           `json:"is_geopay"`                    // Location-based payment; uses geopay.transaction rule when customer→business
	GeopayLocation      map[string]any `json:"geopay_location,omitempty"`    // { polygon_id, latitude, longitude, name, ... } for analytics
	ProductID           *string        `json:"product_id,omitempty"`         // Optional product reference for inventory/sales tracking
}

// CreateTransferResult is the result of creating a transfer.
type CreateTransferResult struct {
	Reference      string          `json:"reference"`
	JournalEntryID int64           `json:"journal_entry_id"`
	Amount         decimal.Decimal `json:"amount"`
	TransactionID  int64           `json:"transaction_id,omitempty"`
}
