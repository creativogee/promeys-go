package transfer

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/banking/fee"
	"github.com/promeys/promeys-go/internal/banking/journal"
	"github.com/promeys/promeys-go/internal/banking/posting"
	"github.com/promeys/promeys-go/internal/banking/transaction"
	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

const PromeysBankCode = "001"

type Service struct {
	db          *postgres.DB
	logger      *zap.Logger
	journal     *journal.Service
	posting     *posting.Service
	transaction *transaction.Service
	fee         *fee.Service
}

func NewService(db *postgres.DB, logger *zap.Logger, journalService *journal.Service, postingService *posting.Service, txService *transaction.Service, feeService *fee.Service) *Service {
	return &Service{
		db:          db,
		logger:      logger,
		journal:     journalService,
		posting:     postingService,
		transaction: txService,
		fee:         feeService,
	}
}

// CreateTransfer executes a wallet-to-wallet transfer.
// Recipient: account_number+bank_code (NUBAN lookup) or recipient_customer_id/recipient_business_id.
func (s *Service) CreateTransfer(ctx context.Context, params CreateTransferParams) (*CreateTransferResult, error) {
	if err := s.validateParams(params); err != nil {
		return nil, err
	}

	resolved, err := s.resolveRecipient(ctx, &params)
	if err != nil {
		return nil, err
	}

	if params.IsGeopay && (params.SenderCustomerID == nil || params.RecipientBusinessID == nil) {
		return nil, ErrInvalidTransfer
	}

	senderIsCustomer := params.SenderCustomerID != nil && *params.SenderCustomerID != ""
	senderIsBusiness := params.SenderBusinessID != nil && *params.SenderBusinessID != ""
	recipientIsCustomer := params.RecipientCustomerID != nil && *params.RecipientCustomerID != ""
	recipientIsBusiness := params.RecipientBusinessID != nil && *params.RecipientBusinessID != ""

	fees, err := s.computeFees(ctx, params, senderIsCustomer, senderIsBusiness, recipientIsCustomer, recipientIsBusiness)
	if err != nil {
		return nil, err
	}

	var result *CreateTransferResult
	type txPost struct {
		journalEntryID int64
		entryLines     []posting.EntryLine
	}
	var posted txPost
	// Serializable isolation for the read-modify-write of sender balance + posting:
	// the available-balance read at the top must remain consistent through the
	// post_journal_entry call, otherwise two concurrent transfers can both pass the
	// `available >= TotalDebit` check and overdraw the wallet. PostgreSQL serializable
	// transactions detect the cycle and abort one with a serialization_failure;
	// callers should retry on that error class.
	err = s.db.WithSerializableTx(ctx, func(tx *postgres.Tx) error {
		available, err := s.getSenderAvailableBalanceTx(ctx, tx, params)

		if err != nil {
			return fmt.Errorf("get sender balance: %w", err)
		}

		if available.LessThan(fees.TotalDebit) {
			return ErrInsufficientBalance
		}

		ruleType := "wallet.transfer"
		if params.IsGeopay && senderIsCustomer && recipientIsBusiness {
			ruleType = "geopay.transaction"
		}

		rule, err := s.posting.GetActiveRule(ctx, ruleType)
		if err != nil {
			return fmt.Errorf("get posting rule: %w", err)
		}

		meta := s.buildPostingMeta(params, ruleType, fees)
		postCtx := s.buildPostingContext(params, meta, fees)

		entryLines, err := s.posting.BuildEntryLines(rule, postCtx)

		if err != nil {
			return fmt.Errorf("build entry lines: %w", err)
		}

		narration := "Wallet transfer"

		if params.Narration != nil && *params.Narration != "" {
			narration = *params.Narration
		}

		postResult, err := s.journal.PostTx(ctx, tx, journal.PostParams{
			Reference:          params.Reference,
			TransactionType:    ruleType,
			Narration:          narration,
			Lines:              posting.ToJournalLineParams(entryLines),
			PostedBy:           "system",
			PostingRuleID:      &rule.ID,
			PostingRuleVersion: &rule.Version,
			Metadata:           map[string]any{"country": params.Country, "currency": params.Currency},
		})

		if err != nil {
			return fmt.Errorf("post journal entry: %w", err)
		}

		if !postResult.Success {
			errMsg := "unknown error"
			if postResult.Error != nil {
				errMsg = *postResult.Error
			}
			return fmt.Errorf("%w: %s", ErrPostingFailed, errMsg)
		}

		posted = txPost{journalEntryID: *postResult.JournalEntryID, entryLines: entryLines}
		result = &CreateTransferResult{
			Reference:      params.Reference,
			JournalEntryID: *postResult.JournalEntryID,
			Amount:         params.Amount,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if anchorTx, err := s.persistTransferTransactionRows(ctx, params, resolved, fees, posted.journalEntryID, posted.entryLines); err != nil {
		s.logger.Warn("failed to create transfer transaction record", zap.String("reference", params.Reference), zap.Error(err))
	} else if anchorTx != nil {
		result.TransactionID = anchorTx.ID
	}

	s.logger.Info("transfer completed",
		zap.String("reference", result.Reference),
		zap.Int64("journal_entry_id", result.JournalEntryID),
	)
	return result, nil
}

type resolvedRecipient struct {
	accountNumber *string
	bankCode      *string
}

func (s *Service) resolveRecipient(ctx context.Context, params *CreateTransferParams) (*resolvedRecipient, error) {
	if params.RecipientBusinessID != nil && *params.RecipientBusinessID != "" {
		res, err := s.LookupAccountByBusinessID(ctx, *params.RecipientBusinessID)

		if err != nil {
			return nil, err
		}

		if !res.Exists || res.AccountNumber == "" {
			return nil, ErrAccountNotFound
		}

		return &resolvedRecipient{&res.AccountNumber, &res.BankCode}, nil
	}

	if params.RecipientCustomerID != nil && *params.RecipientCustomerID != "" {
		res, err := s.LookupAccountByCustomerID(ctx, *params.RecipientCustomerID)

		if err != nil {
			return nil, err
		}

		if !res.Exists || res.AccountNumber == "" {
			return nil, ErrAccountNotFound
		}

		return &resolvedRecipient{&res.AccountNumber, &res.BankCode}, nil
	}

	if params.AccountNumber != nil && *params.AccountNumber != "" && params.BankCode != nil && *params.BankCode != "" {
		customerID, businessID, accNum, bankCode, err := s.lookupAccount(ctx, *params.AccountNumber, *params.BankCode)

		if err != nil {
			return nil, err
		}

		if customerID != nil {
			params.RecipientCustomerID = customerID
		} else if businessID != nil {
			params.RecipientBusinessID = businessID
		} else {
			return nil, ErrAccountNotFound
		}

		return &resolvedRecipient{&accNum, &bankCode}, nil
	}

	return nil, ErrInvalidTransfer
}

type transferFees struct {
	SenderFee               decimal.Decimal
	RecipientFee            decimal.Decimal
	StampDuty               decimal.Decimal
	TotalDebit              decimal.Decimal
	RecipientCustomerCredit decimal.Decimal
	RecipientBusinessCredit decimal.Decimal
}

func (s *Service) computeFees(ctx context.Context, params CreateTransferParams, senderIsCustomer, senderIsBusiness, recipientIsCustomer, recipientIsBusiness bool) (*transferFees, error) {
	tf, err := s.fee.CalculateTransferFees(ctx, params.Amount, senderIsCustomer, senderIsBusiness, recipientIsCustomer, recipientIsBusiness, params.Country, params.Currency)

	if err != nil {
		return nil, fmt.Errorf("calculate transfer fees: %w", err)
	}

	senderFee := tf.SenderCustomerFeeAmount
	if senderIsBusiness {
		senderFee = tf.SenderBusinessFeeAmount
	}

	recipientFee := tf.RecipientBusinessFeeAmount
	if recipientIsCustomer {
		recipientFee = tf.RecipientCustomerFeeAmount
	}

	stamp := decimal.Zero
	if strings.EqualFold(strings.TrimSpace(params.Currency), "NGN") {
		var stampErr error
		stamp, stampErr = s.fee.StampDutyForTransfer(ctx, params.Amount, params.Country, params.Currency)
		if stampErr != nil {
			return nil, fmt.Errorf("stamp duty: %w", stampErr)
		}
	}

	return &transferFees{
		SenderFee:               senderFee,
		RecipientFee:            recipientFee,
		StampDuty:               stamp,
		TotalDebit:              params.Amount.Add(senderFee).Add(stamp),
		RecipientCustomerCredit: params.Amount.Sub(tf.RecipientCustomerFeeAmount),
		RecipientBusinessCredit: params.Amount.Sub(tf.RecipientBusinessFeeAmount),
	}, nil
}

func (s *Service) buildPostingMeta(params CreateTransferParams, ruleType string, fees *transferFees) map[string]any {
	meta := map[string]any{
		"amount":                        params.Amount,
		"sender_customer_id":            nil,
		"sender_business_id":            nil,
		"recipient_customer_id":         nil,
		"recipient_business_id":         nil,
		"sender_customer_fee_amount":    fees.SenderFee,
		"sender_business_fee_amount":    fees.SenderFee,
		"recipient_customer_fee_amount": fees.RecipientFee,
		"recipient_business_fee_amount": fees.RecipientFee,
		"recipient_customer_net_credit": fees.RecipientCustomerCredit,
		"recipient_business_net_credit": fees.RecipientBusinessCredit,
		"stamp_duty_amount":             fees.StampDuty,
		// Combined principal + sender fee debit; stamp duty is a separate posting line.
		"sender_debit": fees.TotalDebit.Sub(fees.StampDuty),
		"narration":    nil,
	}
	if params.SenderCustomerID != nil {
		meta["sender_customer_id"] = *params.SenderCustomerID
	}

	if params.SenderBusinessID != nil {
		meta["sender_business_id"] = *params.SenderBusinessID
	}

	if params.RecipientCustomerID != nil {
		meta["recipient_customer_id"] = *params.RecipientCustomerID
	}

	if params.RecipientBusinessID != nil {
		meta["recipient_business_id"] = *params.RecipientBusinessID
	}

	if params.Narration != nil {
		meta["narration"] = *params.Narration
	}

	if ruleType == "geopay.transaction" {
		meta["customer_id"] = *params.SenderCustomerID
		meta["business_id"] = *params.RecipientBusinessID
		meta["total_amount"] = fees.TotalDebit
		meta["fee_amount"] = fees.RecipientFee
	}

	return meta
}

// satelliteNarration returns a fixed narration for a satellite transaction row.
// Satellites must not inherit the anchor's user-supplied narration.
func satelliteNarration(line posting.EntryLine) string {
	if strings.HasSuffix(line.SatelliteType, "stamp_duty") {
		return "Stamp duty"
	}
	return "Transfer fee"
}

// persistTransferTransactionRows writes the anchor transaction and any satellite rows declared
// by the posting rule (Detach=true lines with a SatelliteType).
// Satellite rows share the same journal entry and anchor reference, and are excluded from
// the default transaction feed (anchor_reference IS NOT NULL filter).
func (s *Service) persistTransferTransactionRows(
	ctx context.Context,
	params CreateTransferParams,
	resolved *resolvedRecipient,
	fees *transferFees,
	journalEntryID int64,
	entryLines []posting.EntryLine,
) (*transaction.Transaction, error) {
	anchor := s.buildTransactionParams(params, resolved, fees)
	anchor.JournalEntryID = &journalEntryID

	anchorTx, err := s.transaction.Create(ctx, anchor)
	if err != nil {
		return nil, fmt.Errorf("create anchor transaction: %w", err)
	}

	anchorRef := params.Reference
	senderID, senderType := s.getSenderInfo(params)
	recID, recType := s.getRecipientInfo(params)
	completed := transaction.StatusCompleted

	for _, line := range entryLines {
		if !line.Detach || line.SatelliteType == "" || line.DebitAmount.IsZero() {
			continue
		}

		narration := satelliteNarration(line)
		meta := map[string]any{"anchor_reference": anchorRef, "leg": line.SatelliteType}
		if params.ProductID != nil && *params.ProductID != "" {
			meta["product_id"] = *params.ProductID
		}

		sat := transaction.CreateParams{
			Reference:          "TXS-" + idgen.New(),
			ConsumerReference:  params.ConsumerReference,
			SenderID:           senderID,
			SenderType:         senderType,
			TransactionType:    line.SatelliteType,
			Amount:             line.DebitAmount,
			SenderFeeAmount:    decimal.Zero,
			RecipientFeeAmount: decimal.Zero,
			Currency:           params.Currency,
			Country:            params.Country,
			IsInternal:         true,
			Channel:            anchor.Channel,
			Narration:          &narration,
			Metadata:           meta,
			IsGeopay:           params.IsGeopay,
			GeopayLocation:     params.GeopayLocation,
			Status:             &completed,
			AnchorReference:    &anchorRef,
			JournalEntryID:     &journalEntryID,
		}
		// Stamp duty is levied on the sender only; omit recipient on the satellite row so
		// ListBySender for the payee does not surface this leg in the app feed.
		if strings.HasSuffix(line.SatelliteType, "stamp_duty") {
			sat.RecipientID = nil
			sat.RecipientType = nil
		} else {
			sat.RecipientID = &recID
			sat.RecipientType = &recType
			if resolved != nil {
				sat.RecipientAccountNumber = resolved.accountNumber
				sat.RecipientBankCode = resolved.bankCode
			}
		}
		if _, err := s.transaction.Create(ctx, sat); err != nil {
			return nil, fmt.Errorf("create satellite transaction (%s): %w", line.SatelliteType, err)
		}
	}
	return anchorTx, nil
}

func (s *Service) buildPostingContext(params CreateTransferParams, meta map[string]any, fees *transferFees) posting.Context {
	var recipientID *string
	if params.RecipientCustomerID != nil {
		recipientID = params.RecipientCustomerID
	} else if params.RecipientBusinessID != nil {
		recipientID = params.RecipientBusinessID
	}
	return posting.Context{
		Amount:             params.Amount,
		FeeAmount:          fees.SenderFee,
		RecipientFeeAmount: fees.RecipientFee,
		CustomerID:         params.SenderCustomerID,
		BusinessID:         params.SenderBusinessID,
		RecipientID:        recipientID,
		Currency:           params.Currency,
		Country:            params.Country,
		Narration:          params.Narration,
		Metadata:           meta,
	}
}

func (s *Service) buildTransactionParams(params CreateTransferParams, resolved *resolvedRecipient, fees *transferFees) transaction.CreateParams {
	senderID, senderType := s.getSenderInfo(params)
	recipientID, recipientType := s.getRecipientInfo(params)

	channel := "internal"
	narration := "Wallet transfer"

	if params.Narration != nil {
		narration = *params.Narration
	}

	txType := "wallet.transfer"
	if params.IsGeopay && params.SenderCustomerID != nil && params.RecipientBusinessID != nil {
		txType = "geopay.transaction"
	}

	completed := transaction.StatusCompleted

	createParams := transaction.CreateParams{
		Reference:          params.Reference,
		ConsumerReference:  params.ConsumerReference,
		SenderID:           senderID,
		SenderType:         senderType,
		RecipientID:        &recipientID,
		RecipientType:      &recipientType,
		TransactionType:    txType,
		Amount:             params.Amount,
		SenderFeeAmount:    fees.SenderFee,
		RecipientFeeAmount: fees.RecipientFee,
		Currency:           params.Currency,
		Country:            params.Country,
		IsInternal:         true,
		Channel:            &channel,
		Narration:          &narration,
		IsGeopay:           params.IsGeopay,
		GeopayLocation:     params.GeopayLocation,
		Status:             &completed,
	}

	if resolved != nil {
		createParams.RecipientAccountNumber = resolved.accountNumber
		createParams.RecipientBankCode = resolved.bankCode
	}

	if params.ProductID != nil && *params.ProductID != "" {
		createParams.Metadata = map[string]any{"product_id": *params.ProductID}
	}

	return createParams
}

func (s *Service) validateParams(params CreateTransferParams) error {
	hasSender := (params.SenderCustomerID != nil && *params.SenderCustomerID != "") ||
		(params.SenderBusinessID != nil && *params.SenderBusinessID != "")

	hasRecipientByAccount := params.AccountNumber != nil && *params.AccountNumber != "" &&
		params.BankCode != nil && *params.BankCode != ""

	hasRecipientByID := (params.RecipientCustomerID != nil && *params.RecipientCustomerID != "") ||
		(params.RecipientBusinessID != nil && *params.RecipientBusinessID != "")

	hasRecipient := hasRecipientByAccount || hasRecipientByID

	if (params.AccountNumber != nil && *params.AccountNumber != "") && (params.BankCode == nil || *params.BankCode == "") {
		return ErrBankCodeRequired
	}

	if !hasSender || !hasRecipient {
		return ErrInvalidTransfer
	}

	if (params.SenderCustomerID != nil && params.SenderBusinessID != nil) ||
		(params.SenderCustomerID == nil && params.SenderBusinessID == nil) {
		return ErrInvalidTransfer
	}

	if params.Amount.LessThanOrEqual(decimal.Zero) || params.Reference == "" {
		return ErrInvalidTransfer
	}

	return nil
}

func (s *Service) getSenderAvailableBalanceTx(ctx context.Context, tx *postgres.Tx, params CreateTransferParams) (decimal.Decimal, error) {
	var balance decimal.Decimal
	if params.SenderCustomerID != nil && *params.SenderCustomerID != "" {
		err := tx.QueryRowContext(ctx, `SELECT get_customer_balance($1, $2)`, *params.SenderCustomerID, params.Currency).Scan(&balance)
		return balance, err
	}

	err := tx.QueryRowContext(ctx, `SELECT get_business_balance($1, $2)`, *params.SenderBusinessID, params.Currency).Scan(&balance)

	return balance, err
}

func (s *Service) getSenderInfo(params CreateTransferParams) (string, transaction.OwnerType) {
	if params.SenderCustomerID != nil && *params.SenderCustomerID != "" {
		return *params.SenderCustomerID, transaction.OwnerTypeCustomer
	}

	return *params.SenderBusinessID, transaction.OwnerTypeBusiness
}

func (s *Service) getRecipientInfo(params CreateTransferParams) (string, transaction.OwnerType) {
	if params.RecipientCustomerID != nil && *params.RecipientCustomerID != "" {
		return *params.RecipientCustomerID, transaction.OwnerTypeCustomer
	}

	return *params.RecipientBusinessID, transaction.OwnerTypeBusiness
}

// --- Lookup (internal + public API) ---

func (s *Service) lookupAccount(ctx context.Context, accountNumber, bankCode string) (*string, *string, string, string, error) {
	if bankCode != PromeysBankCode {
		return nil, nil, "", "", ErrUnsupportedBankCode
	}

	var customerID sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT customer_id FROM customer_account WHERE account_number = $1`, accountNumber).Scan(&customerID)

	if err == nil && customerID.Valid {
		return &customerID.String, nil, accountNumber, bankCode, nil
	}

	if err != nil && err != sql.ErrNoRows {
		return nil, nil, "", "", fmt.Errorf("lookup customer account: %w", err)
	}

	var businessID sql.NullString
	err = s.db.QueryRowContext(ctx, `SELECT business_id FROM business_account WHERE account_number = $1`, accountNumber).Scan(&businessID)

	if err == nil && businessID.Valid {
		return nil, &businessID.String, accountNumber, bankCode, nil
	}

	if err != nil && err != sql.ErrNoRows {
		return nil, nil, "", "", fmt.Errorf("lookup business account: %w", err)
	}

	return nil, nil, "", "", ErrAccountNotFound
}

type LookupAccountResult struct {
	AccountNumber string  `json:"account_number"`
	AccountName   string  `json:"account_name"`
	BankCode      string  `json:"bank_code"`
	BankName      string  `json:"bank_name"`
	Exists        bool    `json:"exists"`
	CustomerID    *string `json:"customer_id,omitempty"`
	BusinessID    *string `json:"business_id,omitempty"`
}

func (s *Service) LookupAccount(ctx context.Context, accountNumber, bankCode string) (*LookupAccountResult, error) {
	if bankCode != PromeysBankCode {
		return &LookupAccountResult{AccountNumber: accountNumber, BankCode: bankCode, BankName: "Promeys", Exists: false}, ErrUnsupportedBankCode
	}

	var customerID sql.NullString
	var firstName, lastName sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT customer_id, first_name, last_name FROM customer_account WHERE account_number = $1`, accountNumber).
		Scan(&customerID, &firstName, &lastName)

	if err == nil && customerID.Valid {
		cid := customerID.String
		return &LookupAccountResult{
			AccountNumber: accountNumber,
			AccountName:   formatAccountName(firstName, lastName),
			BankCode:      bankCode,
			BankName:      "Promeys",
			Exists:        true,
			CustomerID:    &cid,
		}, nil
	}

	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("lookup customer account: %w", err)
	}

	var businessID sql.NullString
	var name sql.NullString
	err = s.db.QueryRowContext(ctx, `SELECT business_id, name FROM business_account WHERE account_number = $1`, accountNumber).
		Scan(&businessID, &name)
	if err == nil && businessID.Valid {
		bid := businessID.String
		return &LookupAccountResult{
			AccountNumber: accountNumber,
			AccountName:   nullString(name, "N/A"),
			BankCode:      bankCode,
			BankName:      "Promeys",
			Exists:        true,
			BusinessID:    &bid,
		}, nil
	}

	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("lookup business account: %w", err)
	}

	return &LookupAccountResult{AccountNumber: accountNumber, BankCode: bankCode, BankName: "Promeys", Exists: false}, nil
}

func (s *Service) LookupAccountByCustomerID(ctx context.Context, customerID string) (*LookupAccountResult, error) {
	var accountNumber, firstName, lastName sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT account_number, first_name, last_name FROM customer_account WHERE customer_id = $1`, customerID).
		Scan(&accountNumber, &firstName, &lastName)

	if err == sql.ErrNoRows || !accountNumber.Valid {
		return &LookupAccountResult{BankCode: PromeysBankCode, BankName: "Promeys", Exists: false}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("lookup customer account: %w", err)
	}

	return &LookupAccountResult{
		AccountNumber: accountNumber.String,
		AccountName:   formatAccountName(firstName, lastName),
		BankCode:      PromeysBankCode,
		BankName:      "Promeys",
		Exists:        true,
		CustomerID:    &customerID,
	}, nil
}

func (s *Service) LookupAccountByBusinessID(ctx context.Context, businessID string) (*LookupAccountResult, error) {
	var accountNumber, name sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT account_number, name FROM business_account WHERE business_id = $1`, businessID).
		Scan(&accountNumber, &name)

	if err == sql.ErrNoRows || !accountNumber.Valid {
		return &LookupAccountResult{BankCode: PromeysBankCode, BankName: "Promeys", Exists: false}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("lookup business account: %w", err)
	}

	return &LookupAccountResult{
		AccountNumber: accountNumber.String,
		AccountName:   nullString(name, "N/A"),
		BankCode:      PromeysBankCode,
		BankName:      "Promeys",
		Exists:        true,
		BusinessID:    &businessID,
	}, nil
}

func formatAccountName(firstName, lastName sql.NullString) string {
	var parts []string
	if firstName.Valid {
		parts = append(parts, firstName.String)
	}

	if lastName.Valid {
		parts = append(parts, lastName.String)
	}

	name := strings.TrimSpace(strings.Join(parts, " "))

	if name == "" {
		return "N/A"
	}
	return name
}

func nullString(n sql.NullString, fallback string) string {
	if n.Valid {
		return n.String
	}
	return fallback
}
