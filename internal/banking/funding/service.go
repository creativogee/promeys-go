package funding

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/banking/customeraccount"
	"github.com/promeys/promeys-go/internal/banking/fundingmethod"
	"github.com/promeys/promeys-go/internal/banking/journal"
	"github.com/promeys/promeys-go/internal/banking/mandate"
	"github.com/promeys/promeys-go/internal/banking/posting"
	"github.com/promeys/promeys-go/internal/banking/transaction"
	"github.com/promeys/promeys-go/internal/banking/virtualaccount"
	"github.com/promeys/promeys-go/internal/banking/wallet"
	"github.com/promeys/promeys-go/internal/operations/notification"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides funding functionality.
type Service struct {
	db              *postgres.DB
	logger          *zap.Logger
	registry        *ChannelRegistry
	transaction     *transaction.Service
	journal         *journal.Service
	posting         *posting.Service
	fundingMethod   *fundingmethod.Service
	wallet          *wallet.Service
	mandate         *mandate.Service
	customerAccount *customeraccount.Service
	provider        Provider
	notificationSvc *notification.Service
	outbox          notification.OutboxAppender
}

// NewService creates a new funding service. notificationSvc and outbox may be nil; if set, successful SettleFunding enqueues funding_success push notification.
func NewService(db *postgres.DB, logger *zap.Logger, txService *transaction.Service, journalService *journal.Service, postingService *posting.Service, fundingMethodService *fundingmethod.Service, walletService *wallet.Service, mandateService *mandate.Service, customerAccountService *customeraccount.Service, provider Provider, notificationSvc *notification.Service, outbox notification.OutboxAppender) *Service {
	return &Service{
		db:              db,
		logger:          logger,
		registry:        NewChannelRegistry(),
		transaction:     txService,
		journal:         journalService,
		posting:         postingService,
		fundingMethod:   fundingMethodService,
		wallet:          walletService,
		mandate:         mandateService,
		customerAccount: customerAccountService,
		provider:        provider,
		notificationSvc: notificationSvc,
		outbox:          outbox,
	}
}

// resolveParamsFromFundingMethod derives wallet_id, channel, provider, currency, country from the funding method.
func (s *Service) resolveParamsFromFundingMethod(ctx context.Context, params *InitiateParams) error {
	fm, err := s.fundingMethod.Get(ctx, params.FundingMethodID)
	if err != nil {
		if errors.Is(err, fundingmethod.ErrFundingMethodNotFound) {
			return ErrMethodNotFound
		}

		return fmt.Errorf("get funding method: %w", err)
	}

	// Validate ownership
	ownerID := ""
	ownerType := fundingmethod.OwnerTypeCustomer
	if params.CustomerID != nil && *params.CustomerID != "" {
		ownerID = *params.CustomerID
	} else if params.BusinessID != nil && *params.BusinessID != "" {
		ownerID = *params.BusinessID
		ownerType = fundingmethod.OwnerTypeBusiness
	} else {
		return ErrOwnerMismatch
	}
	if err := s.fundingMethod.ValidateOwnership(ctx, params.FundingMethodID, ownerID, ownerType); err != nil {
		return ErrOwnerMismatch
	}

	// Validate method is active
	if fm.Status != fundingmethod.MethodStatusActive {
		return ErrMethodInactive
	}

	// Set currency and country from funding method
	params.Currency = fm.Currency
	params.Country = fm.Country

	// Map funding method type to channel
	switch fm.Type {
	case fundingmethod.MethodTypeBankAccount, fundingmethod.MethodTypeDirectDebit:
		params.Channel = ChannelBankAccount
		// For bank_account: mandate references funding method; validate active mandate exists
		_, err := s.mandate.GetActiveByFundingMethodID(ctx, params.FundingMethodID)
		if err != nil {
			if errors.Is(err, mandate.ErrNotFound) {
				return ErrMandateRequired
			}
			return fmt.Errorf("get mandate: %w", err)
		}

	case fundingmethod.MethodTypeCard:
		params.Channel = ChannelCard
		// Card requires mandate (holds provider token)
		_, err := s.mandate.GetActiveByFundingMethodID(ctx, params.FundingMethodID)
		if err != nil {
			if errors.Is(err, mandate.ErrNotFound) {
				return ErrMandateRequired
			}
			return fmt.Errorf("get mandate: %w", err)
		}
		// Check card expiry
		if fm.ExpiryMonth != nil && fm.ExpiryYear != nil {
			now := time.Now()
			if *fm.ExpiryYear < now.Year() ||
				(*fm.ExpiryYear == now.Year() && *fm.ExpiryMonth < int(now.Month())) {
				return ErrMethodExpired
			}
		}
	case fundingmethod.MethodTypeVirtualAccount:
		params.Channel = ChannelVirtualAccount
	default:
		return fmt.Errorf("unsupported funding method type: %s", fm.Type)
	}

	// Set provider from funding method
	params.Provider = &fm.Provider

	// Resolve wallet from owner + currency
	var w *wallet.Wallet
	if ownerType == fundingmethod.OwnerTypeCustomer {
		w, err = s.wallet.GetCustomerWallet(ctx, ownerID, fm.Currency)
	} else {
		w, err = s.wallet.GetBusinessWallet(ctx, ownerID, fm.Currency)
	}
	if err != nil {
		return fmt.Errorf("get wallet: %w", err)
	}
	params.WalletID = w.ID

	return nil
}

// CreatePermanentVAForWallet creates a wallet-level permanent virtual account.
// Idempotent: if a permanent VA already exists for the wallet+provider, it skips creation.
// fundingMethodID is optional; when set (e.g. from funding method creation), links the VA to that funding method for traceability.
func (s *Service) CreatePermanentVAForWallet(ctx context.Context, walletID int64, ownerID, ownerType, currency, country, provider string, fundingMethodID *string) error {
	existing, err := s.getPermanentVAByWalletIDAndProvider(ctx, ownerType, walletID, provider)
	if err != nil {
		return fmt.Errorf("check existing permanent VA: %w", err)
	}
	if existing != nil {
		s.logger.Debug("permanent VA already exists for wallet+provider", zap.Int64("wallet_id", walletID), zap.String("provider", provider))
		return nil
	}

	accountName := "Promeys/Virtual Account"
	dvaResult, err := s.provider.CreateDedicatedAccount(ctx, CreateDVAParams{
		WalletID:    walletID,
		OwnerID:     ownerID,
		OwnerType:   ownerType,
		Currency:    currency,
		Country:     country,
		AccountName: accountName,
		Provider:    provider,
	})
	if err != nil {
		return fmt.Errorf("create dedicated account: %w", err)
	}

	vaParams := CreateVirtualAccountParams{
		FundingMethodID: fundingMethodID,
		OwnerType:       ownerType,
		WalletID:        walletID,
		AccountNumber:   dvaResult.AccountNumber,
		AccountName:     dvaResult.AccountName,
		BankName:        dvaResult.BankName,
		BankCode:        &dvaResult.BankCode,
		ExpectedAmount:  decimal.Zero,
		Permanent:       true,
		Provider:        provider,
		ExpiresAt:       nil,
	}
	if _, err := s.createVirtualAccount(ctx, vaParams); err != nil {
		return fmt.Errorf("persist permanent VA: %w", err)
	}

	s.logger.Info("permanent VA created for wallet",
		zap.Int64("wallet_id", walletID),
		zap.String("account_number", dvaResult.AccountNumber),
	)
	return nil
}

// CreateVirtualAccountForFundingMethod creates a virtual_account record when a permanent VA funding method is created.
// The funding method handler calls this after updating the FM with provider-issued account details.
// Resolves wallet from owner+currency (creates wallet if needed). Idempotent: skips if permanent VA already exists for wallet.
func (s *Service) CreateVirtualAccountForFundingMethod(ctx context.Context, fm *fundingmethod.FundingMethod, dva *virtualaccount.CreateForFundingMethodResult) error {
	var w *wallet.Wallet
	var err error
	if fm.OwnerType == fundingmethod.OwnerTypeCustomer {
		w, err = s.wallet.GetCustomerWallet(ctx, fm.OwnerID, fm.Currency)
	} else {
		w, err = s.wallet.GetBusinessWallet(ctx, fm.OwnerID, fm.Currency)
	}

	if err != nil {
		if errors.Is(err, wallet.ErrNotFound) {
			// Create wallet if it doesn't exist (lazy creation for permanent VA)
			if fm.OwnerType == fundingmethod.OwnerTypeCustomer {
				w, err = s.wallet.CreateCustomerWallet(ctx, wallet.CreateParams{OwnerID: fm.OwnerID, Currency: fm.Currency})
			} else {
				w, err = s.wallet.CreateBusinessWallet(ctx, wallet.CreateParams{OwnerID: fm.OwnerID, Currency: fm.Currency})
			}
			if err != nil {
				return fmt.Errorf("create wallet: %w", err)
			}
		} else {
			return fmt.Errorf("get wallet: %w", err)
		}
	}

	existing, err := s.getPermanentVAByWalletIDAndProvider(ctx, string(fm.OwnerType), w.ID, fm.Provider)

	if err != nil {
		return fmt.Errorf("check existing permanent VA: %w", err)
	}

	if existing != nil {
		if existing.FundingMethodID != nil && *existing.FundingMethodID == fm.ID {
			s.logger.Debug("permanent VA already exists for funding method", zap.String("funding_method_id", fm.ID))
			return nil
		}
		return fmt.Errorf("%w (provider=%s)", fundingmethod.ErrPermanentVAAlreadyExists, fm.Provider)
	}

	vaParams := CreateVirtualAccountParams{
		FundingMethodID: &fm.ID,
		OwnerType:       string(fm.OwnerType),
		WalletID:        w.ID,
		AccountNumber:   dva.AccountNumber,
		AccountName:     dva.AccountName,
		BankName:        dva.BankName,
		BankCode:        &dva.BankCode,
		ExpectedAmount:  decimal.Zero,
		Permanent:       true,
		Provider:        fm.Provider,
		ExpiresAt:       nil,
	}
	if _, err := s.createVirtualAccount(ctx, vaParams); err != nil {
		return fmt.Errorf("persist permanent VA: %w", err)
	}

	s.logger.Info("permanent VA created for funding method",
		zap.String("funding_method_id", fm.ID),
		zap.Int64("wallet_id", w.ID),
		zap.String("account_number", dva.AccountNumber),
	)
	return nil
}

// RegisterChannel registers a funding channel implementation.
func (s *Service) RegisterChannel(channel IChannel) {
	s.registry.Register(channel)
	s.logger.Info("funding channel registered",
		zap.String("channel", string(channel.Channel())),
		zap.String("name", channel.ChannelName()),
	)
}

// Initiate initiates a funding request.
func (s *Service) Initiate(ctx context.Context, params InitiateParams) (*InitiateResult, error) {
	// Validate amount
	if params.Amount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidAmount
	}

	// Set defaults
	if params.Currency == "" {
		params.Currency = "NGN"
	}
	if params.Country == "" {
		params.Country = "NG"
	}

	// funding_method_id is required; derive wallet_id, channel, provider from it
	if params.FundingMethodID == "" {
		return nil, ErrFundingMethodRequired
	}
	if err := s.resolveParamsFromFundingMethod(ctx, &params); err != nil {
		return nil, err
	}

	// Enforce KYC daily and cumulative balance limits for customers.
	if params.CustomerID != nil && *params.CustomerID != "" {
		allowed, reason, err := s.customerAccount.CheckDepositLimit(ctx, *params.CustomerID, params.Amount, params.Currency)
		if err != nil {
			return nil, fmt.Errorf("check kyc limit: %w", err)
		}
		if !allowed {
			s.logger.Info("funding blocked by kyc limit",
				zap.String("customer_id", *params.CustomerID),
				zap.String("amount", params.Amount.String()),
				zap.String("reason", reason),
			)
			return nil, ErrKYCLimitExceeded
		}
	}

	// If consumer reference provided, check for existing transaction - duplicate is an error
	if params.ConsumerReference != nil && *params.ConsumerReference != "" {
		_, err := s.transaction.GetByConsumerReference(ctx, *params.ConsumerReference)
		if err == nil {
			return nil, ErrDuplicateTransaction
		}
		if !errors.Is(err, transaction.ErrNotFound) {
			return nil, fmt.Errorf("check consumer reference: %w", err)
		}
	}

	// For virtual_account: use VA details from funding method (partner bank issues account_number)
	if params.Channel == ChannelVirtualAccount && params.FundingMethodID != "" {
		fm, err := s.fundingMethod.Get(ctx, params.FundingMethodID)
		if err == nil && fm.AccountNumber != nil && *fm.AccountNumber != "" {
			reference := fmt.Sprintf("FND-%s", idgen.New())
			return s.reuseFundingMethodVAAndPersist(ctx, params, reference, fm)
		}
	}

	// Check if channel is supported
	channel, ok := s.registry.Get(params.Channel)
	if !ok {
		s.logger.Warn("unsupported funding channel requested",
			zap.String("channel", string(params.Channel)),
		)
		// No channel registered: use mock and persist
		return s.initiateAndPersist(ctx, params)
	}

	// If using a saved funding method, validate it via fundingmethod service
	if params.FundingMethodID != "" {
		fm, err := s.fundingMethod.Get(ctx, params.FundingMethodID)
		if err != nil {
			if errors.Is(err, fundingmethod.ErrFundingMethodNotFound) {
				return nil, ErrMethodNotFound
			}
			return nil, fmt.Errorf("initiate: get funding method: %w", err)
		}

		// Validate ownership
		ownerType := fundingmethod.OwnerTypeCustomer
		if params.BusinessID != nil {
			ownerType = fundingmethod.OwnerTypeBusiness
		}
		ownerID := ""
		if params.CustomerID != nil {
			ownerID = *params.CustomerID
		} else if params.BusinessID != nil {
			ownerID = *params.BusinessID
		}
		if err := s.fundingMethod.ValidateOwnership(ctx, params.FundingMethodID, ownerID, ownerType); err != nil {
			return nil, ErrOwnerMismatch
		}

		// Validate method is active
		if fm.Status != fundingmethod.MethodStatusActive {
			return nil, ErrMethodInactive
		}

		// Check expiration for cards
		if fm.Type == fundingmethod.MethodTypeCard && fm.ExpiryMonth != nil && fm.ExpiryYear != nil {
			now := time.Now()
			if *fm.ExpiryYear < now.Year() ||
				(*fm.ExpiryYear == now.Year() && *fm.ExpiryMonth < int(now.Month())) {
				return nil, ErrMethodExpired
			}
		}
	}

	// Initiate through the channel
	result, err := channel.Initiate(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("initiate funding: %w", err)
	}

	// Check for duplicate reference before persisting
	_, err = s.transaction.GetByReference(ctx, result.Reference)
	if err == nil {
		return nil, ErrDuplicateTransaction
	}
	if !errors.Is(err, transaction.ErrNotFound) {
		return nil, fmt.Errorf("check reference: %w", err)
	}

	// Persist the transaction
	if err := s.persistFundingTransaction(ctx, params, result); err != nil {
		return nil, err
	}

	s.logger.Info("funding initiated",
		zap.String("reference", result.Reference),
		zap.String("channel", string(params.Channel)),
		zap.String("status", string(result.Status)),
	)

	return result, nil
}

// initiateAndPersist creates a mock result and persists the transaction.
// Called when no channel is registered (e.g. Paystack VA). Static VA check already done in Initiate().
func (s *Service) initiateAndPersist(ctx context.Context, params InitiateParams) (*InitiateResult, error) {
	result := s.mockResult(params)

	// Persist the transaction
	if err := s.persistFundingTransaction(ctx, params, result); err != nil {
		return nil, err
	}

	// For bank_account: post initiated journal (credits wallet, debits cash-in-transit)
	// Without this, SettleFunding alone never credits the wallet
	if params.Channel == ChannelBankAccount {
		if err := s.PostFundingInitiated(ctx, result.Reference); err != nil {
			s.logger.Error("failed to post funding initiated",
				zap.String("reference", result.Reference),
				zap.Error(err),
			)
			return nil, fmt.Errorf("post funding initiated: %w", err)
		}
	}

	s.logger.Info("funding initiated",
		zap.String("reference", result.Reference),
		zap.String("channel", string(params.Channel)),
		zap.String("status", string(result.Status)),
	)

	return result, nil
}

// reusePermanentVAAndPersist persists a transaction reusing an existing permanent VA from virtual_account table.
func (s *Service) reusePermanentVAAndPersist(ctx context.Context, params InitiateParams, reference string, va *VirtualAccount) (*InitiateResult, error) {
	params.VirtualAccountID = &va.ID
	result := &InitiateResult{
		Reference:      reference,
		Status:         StatusInitiated,
		VirtualAccount: vaToDetails(va, params.Amount),
	}
	if params.Provider != nil {
		result.ProviderReference = params.Provider
	}
	if err := s.persistFundingTransaction(ctx, params, result); err != nil {
		return nil, err
	}
	s.logger.Info("funding initiated (permanent VA reused)",
		zap.String("reference", result.Reference),
		zap.String("channel", string(params.Channel)),
	)
	return result, nil
}

// reuseFundingMethodVAAndPersist persists a transaction using VA details from the funding method.
// The partner bank issued the account_number; it is stored on the funding method.
func (s *Service) reuseFundingMethodVAAndPersist(ctx context.Context, params InitiateParams, reference string, fm *fundingmethod.FundingMethod) (*InitiateResult, error) {
	params.FundingMethodVA = true
	bankCode := ""
	if fm.BankCode != nil {
		bankCode = *fm.BankCode
	}
	accountName := "Promeys/Virtual Account"
	if fm.AccountName != nil {
		accountName = *fm.AccountName
	}
	bankName := "Wema Bank"
	if fm.BankName != nil {
		bankName = *fm.BankName
	}
	result := &InitiateResult{
		Reference: reference,
		Status:    StatusInitiated,
		VirtualAccount: &VirtualAccountDetails{
			AccountNumber:  *fm.AccountNumber,
			AccountName:    accountName,
			BankName:       bankName,
			BankCode:       bankCode,
			ExpectedAmount: params.Amount,
			Permanent:      true,
			WalletID:       params.WalletID,
			Provider:       fm.Provider,
		},
	}
	if params.Provider != nil {
		result.ProviderReference = params.Provider
	}
	if err := s.persistFundingTransaction(ctx, params, result); err != nil {
		return nil, err
	}
	s.logger.Info("funding initiated (VA from funding method)",
		zap.String("reference", result.Reference),
		zap.String("channel", string(params.Channel)),
	)
	return result, nil
}

// mockResult creates a mock funding initiation result.
func (s *Service) mockResult(params InitiateParams) *InitiateResult {
	reference := fmt.Sprintf("FND-%s", idgen.New())

	result := &InitiateResult{
		Reference: reference,
		Status:    StatusInitiated,
	}

	switch params.Channel {
	case ChannelVirtualAccount:
		provider := "mock"
		result.ProviderReference = &provider
		result.VirtualAccount = &VirtualAccountDetails{
			AccountNumber:  fmt.Sprintf("99%08d", time.Now().UnixNano()%100000000),
			AccountName:    "Promeys/Virtual Account",
			BankName:       "Wema Bank",
			BankCode:       "035",
			ExpectedAmount: params.Amount,
			Permanent:      false,
			WalletID:       params.WalletID,
			Provider:       "mock",
		}
		expiresAt := time.Now().Add(24 * time.Hour)
		result.VirtualAccount.ExpiresAt = &expiresAt

	case ChannelCard:
		redirectURL := fmt.Sprintf("https://checkout.mock.provider/pay/%s", reference)
		result.RedirectURL = &redirectURL

	case ChannelUSSD:
		paymentCode := fmt.Sprintf("*737*%d#", time.Now().UnixNano()%1000000)
		result.PaymentCode = &paymentCode

	default:
		// For other channels, just return initiated status
	}

	return result
}

// persistFundingTransaction creates a transaction record for a funding initiation.
func (s *Service) persistFundingTransaction(ctx context.Context, params InitiateParams, result *InitiateResult) error {
	senderID, senderType := s.getSenderInfo(params)
	channel := string(params.Channel)
	narration := "Wallet funding"

	metadata := map[string]any{
		"wallet_id": params.WalletID,
	}
	if result.RedirectURL != nil {
		metadata["redirect_url"] = *result.RedirectURL
	}
	if result.PaymentCode != nil {
		metadata["payment_code"] = *result.PaymentCode
	}
	if params.FundingMethodID != "" {
		metadata["funding_method_id"] = params.FundingMethodID
	}

	// VA link: funding method VA (no virtual_account record), existing VA, or dynamic (create VA)
	var vaID int64
	if params.FundingMethodVA {
		// VA details on funding method; no virtual_account record
	} else if params.VirtualAccountID != nil {
		vaID = *params.VirtualAccountID
	} else if result.VirtualAccount != nil {
		va := result.VirtualAccount
		var fmID *string
		if params.FundingMethodID != "" {
			fmID = &params.FundingMethodID
		}
		vaParams := CreateVirtualAccountParams{
			FundingMethodID: fmID,
			OwnerType:       senderType,
			WalletID:        va.WalletID,
			AccountNumber:   va.AccountNumber,
			AccountName:     va.AccountName,
			BankName:        va.BankName,
			ExpectedAmount:  va.ExpectedAmount,
			Permanent:       false,
			Provider:        va.Provider,
			ExpiresAt:       va.ExpiresAt,
		}
		if va.BankCode != "" {
			vaParams.BankCode = &va.BankCode
		}
		createdVA, err := s.createVirtualAccount(ctx, vaParams)
		if err != nil {
			s.logger.Error("failed to create virtual account", zap.Error(err))
			return fmt.Errorf("create virtual account: %w", err)
		}
		vaID = createdVA.ID
	}
	if vaID != 0 {
		metadata["virtual_account_id"] = vaID
	}
	// funding_method_id already in metadata when params.FundingMethodID is set

	recipientType := transaction.OwnerType(senderType)
	createParams := transaction.CreateParams{
		Reference:         result.Reference,
		ConsumerReference: params.ConsumerReference,
		ProviderReference: result.ProviderReference,
		Provider:          s.getProvider(result),
		SenderID:          senderID,
		SenderType:        transaction.OwnerType(senderType),
		RecipientID:       &senderID,
		RecipientType:     &recipientType,
		TransactionType:   "funding",
		Amount:            params.Amount,
		Currency:          params.Currency,
		Country:           params.Country,
		IsInternal:        true,
		Channel:           &channel,
		Narration:         &narration,
		Metadata:          metadata,
	}

	if result.VirtualAccount != nil {
		va := result.VirtualAccount
		createParams.RecipientAccountNumber = &va.AccountNumber
		createParams.RecipientAccountName = &va.AccountName
		if va.BankCode != "" {
			createParams.RecipientBankCode = &va.BankCode
		}
	}
	_, err := s.transaction.Create(ctx, createParams)
	if err != nil {
		return fmt.Errorf("persist funding transaction: %w", err)
	}
	return nil
}

// mapFundingTxnLookupError maps transaction.ErrNotFound to ErrFundingNotFound; any other error is returned as-is (typically 500 from handler).
func mapFundingTxnLookupError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, transaction.ErrNotFound) {
		return ErrFundingNotFound
	}
	return err
}

// GetFundingStatus retrieves the status of a funding request.
func (s *Service) GetFundingStatus(ctx context.Context, reference string, ownerID string, ownerType string) (*StatusResult, error) {
	tx, err := s.transaction.GetByReference(ctx, reference)
	if err != nil {
		return nil, mapFundingTxnLookupError(err)
	}

	if tx.SenderID != ownerID {
		return nil, ErrOwnerMismatch
	}

	return &StatusResult{
		Reference: tx.Reference,
		Status:    s.mapTransactionStatus(tx.Status),
		Amount:    tx.Amount,
		Currency:  tx.Currency,
		UpdatedAt: &tx.UpdatedAt,
	}, nil
}

// GetFundingDetails retrieves details of a funding request (e.g., virtual account).
// Includes status so the client can show "Settled" and hide "Pay here" when already completed.
func (s *Service) GetFundingDetails(ctx context.Context, reference string, ownerID string, ownerType string) (*FundingDetailsResult, error) {
	tx, err := s.transaction.GetByReference(ctx, reference)
	if err != nil {
		return nil, mapFundingTxnLookupError(err)
	}

	if tx.SenderID != ownerID {
		return nil, ErrOwnerMismatch
	}

	out := &FundingDetailsResult{
		Status: s.mapTransactionStatus(tx.Status),
	}

	// Same resolution as initiate response: virtual_account row, funding_method, then legacy metadata.
	out.VirtualAccount = s.virtualAccountDetailsFromTransaction(ctx, tx)
	return out, nil
}

// virtualAccountDetailsFromTransaction resolves bank / VA display fields for polling and GET details.
// Returns nil when no VA info is available (caller still has status); must match transactionToInitiateResult.
func (s *Service) virtualAccountDetailsFromTransaction(ctx context.Context, tx *transaction.Transaction) *VirtualAccountDetails {
	va, err := s.getVirtualAccountByReference(ctx, tx.Reference)
	if err != nil {
		return nil
	}
	if va != nil {
		return vaToDetails(va, tx.Amount)
	}

	if tx.Metadata != nil {
		var metadata map[string]any
		if err := json.Unmarshal(tx.Metadata, &metadata); err == nil {
			if fmID, ok := metadata["funding_method_id"].(string); ok && fmID != "" {
				if fm, err := s.fundingMethod.Get(ctx, fmID); err == nil && fm.AccountNumber != nil && *fm.AccountNumber != "" {
					walletID, _ := metadata["wallet_id"].(float64)
					bankCode := ""
					if fm.BankCode != nil {
						bankCode = *fm.BankCode
					}
					accountName := "Promeys/Virtual Account"
					if fm.AccountName != nil {
						accountName = *fm.AccountName
					}
					bankName := "Wema Bank"
					if fm.BankName != nil {
						bankName = *fm.BankName
					}
					return &VirtualAccountDetails{
						AccountNumber:  *fm.AccountNumber,
						AccountName:    accountName,
						BankName:       bankName,
						BankCode:       bankCode,
						ExpectedAmount: tx.Amount,
						Permanent:      true,
						WalletID:       int64(walletID),
						Provider:       fm.Provider,
					}
				}
			}
		}
	}

	if details, err := s.extractVAFromMetadata(tx); err == nil {
		return details
	}
	return nil
}

// SettleFunding posts the settlement journal entry and marks the funding transaction completed.
// Call this when payment is confirmed (e.g. webhook or internal confirmation).
func (s *Service) SettleFunding(ctx context.Context, reference string) (*SettleFundingResult, error) {
	tx, err := s.transaction.GetByReference(ctx, reference)
	if err != nil {
		return nil, mapFundingTxnLookupError(err)
	}
	if tx.TransactionType != "funding" {
		return nil, fmt.Errorf("transaction is not funding: %s", tx.TransactionType)
	}
	if tx.Status == transaction.StatusCompleted {
		return nil, ErrFundingAlreadyCompleted
	}

	var ruleType string
	channel := ""
	if tx.Channel != nil {
		channel = strings.ToLower(*tx.Channel)
	}
	switch channel {
	case string(ChannelBankAccount):
		ruleType = "funding.bank_account.settled"
	case string(ChannelVirtualAccount):
		ruleType = "funding.virtual_account.settled"
	default:
		ruleType = "funding.virtual_account.settled"
	}

	rule, err := s.posting.GetActiveRule(ctx, ruleType)
	if err != nil {
		return nil, fmt.Errorf("get posting rule %s: %w", ruleType, err)
	}

	narration := "Funding settled"
	if tx.Narration != nil && *tx.Narration != "" {
		narration = *tx.Narration
	}
	postCtx := posting.Context{
		Amount:    tx.Amount,
		FeeAmount: tx.SenderFeeAmount,
		Narration: &narration,
		Currency:  tx.Currency,
		Country:   tx.Country,
	}

	if tx.SenderType == transaction.OwnerTypeCustomer {
		postCtx.CustomerID = &tx.SenderID
	} else {
		postCtx.BusinessID = &tx.SenderID
	}

	entryLines, err := s.posting.BuildEntryLines(rule, postCtx)
	if err != nil {
		return nil, fmt.Errorf("build entry lines: %w", err)
	}

	lines := posting.ToJournalLineParams(entryLines)
	journalRef := reference
	if channel == string(ChannelBankAccount) {
		journalRef = reference + "-SETTLE"
	}

	result, err := s.journal.Post(ctx, journal.PostParams{
		Reference:          journalRef,
		TransactionType:    ruleType,
		Narration:          narration,
		Lines:              lines,
		PostedBy:           "system",
		PostingRuleID:      &rule.ID,
		PostingRuleVersion: &rule.Version,
		Metadata: map[string]any{
			"reference": reference,
			"country":   tx.Country,
			"currency":  tx.Currency,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("post journal entry: %w", err)
	}
	if !result.Success {
		errMsg := "unknown error"
		if result.Error != nil {
			errMsg = *result.Error
		}
		return nil, fmt.Errorf("journal posting failed: %s", errMsg)
	}

	// Link the settlement journal entry to the transaction so transaction_history.journal_entry_id is populated by the trigger.
	if err := s.transaction.SetJournalEntryID(ctx, reference, *result.JournalEntryID); err != nil {
		return nil, fmt.Errorf("link journal entry to transaction: %w", err)
	}

	_, err = s.transaction.UpdateStatus(ctx, reference, transaction.UpdateStatusParams{Status: transaction.StatusCompleted})
	if err != nil {
		return nil, fmt.Errorf("update transaction status: %w", err)
	}

	// Soft delete dynamic VA after settlement (permanent VA is reused)
	if channel == string(ChannelVirtualAccount) {
		if va, err := s.getVirtualAccountByReference(ctx, reference); err == nil && va != nil && !va.Permanent {
			if err := s.softDeleteVirtualAccount(ctx, va.ID); err != nil {
				s.logger.Warn("failed to soft delete dynamic VA", zap.String("reference", reference), zap.Error(err))
			}
		}
	}

	s.logger.Info("funding settled",
		zap.String("reference", reference),
		zap.String("rule", ruleType),
		zap.Int64("journal_entry_id", *result.JournalEntryID),
	)

	s.enqueueFundingSuccessPush(ctx, reference)

	return &SettleFundingResult{
		Reference:       reference,
		JournalEntryID:  *result.JournalEntryID,
		TransactionType: ruleType,
		Amount:          tx.Amount,
	}, nil
}

func (s *Service) enqueueFundingSuccessPush(ctx context.Context, reference string) {
	if s.notificationSvc == nil || s.outbox == nil {
		return
	}
	p, err := s.BuildFundingSuccessNotifParams(ctx, reference)
	if err != nil {
		s.logger.Warn("funding success notification: build params",
			zap.String("reference", reference), zap.Error(err))
		return
	}
	if p == nil {
		return
	}
	if err := EnqueueFundingSuccessPush(ctx, s.notificationSvc, s.outbox, p); err != nil {
		s.logger.Warn("funding success notification: enqueue outbox",
			zap.String("reference", reference), zap.Error(err))
	}
}

// PostFundingInitiated posts the initial journal entry for direct-debit funding (wallet credited, cash-in-transit debited).
// Call this when the direct debit has been initiated by the provider.
func (s *Service) PostFundingInitiated(ctx context.Context, reference string) error {
	tx, err := s.transaction.GetByReference(ctx, reference)
	if err != nil {
		return mapFundingTxnLookupError(err)
	}
	if tx.TransactionType != "funding" {
		return fmt.Errorf("transaction is not funding: %s", tx.TransactionType)
	}
	channel := ""
	if tx.Channel != nil {
		channel = strings.ToLower(*tx.Channel)
	}
	if channel != string(ChannelBankAccount) {
		return fmt.Errorf("post funding initiated only applies to bank_account channel, got %s", channel)
	}

	rule, err := s.posting.GetActiveRule(ctx, "funding.bank_account.initiated")
	if err != nil {
		return fmt.Errorf("get posting rule: %w", err)
	}

	narration := "Funding in transit via mandate"
	if tx.Narration != nil && *tx.Narration != "" {
		narration = *tx.Narration
	}
	totalAmount := tx.Amount.Add(tx.SenderFeeAmount)
	ctxMeta := map[string]any{"total_amount": totalAmount}
	postCtx := posting.Context{
		Amount:    tx.Amount,
		FeeAmount: tx.SenderFeeAmount,
		Narration: &narration,
		Currency:  tx.Currency,
		Country:   tx.Country,
		Metadata:  ctxMeta,
	}
	if tx.SenderType == transaction.OwnerTypeCustomer {
		postCtx.CustomerID = &tx.SenderID
	} else {
		postCtx.BusinessID = &tx.SenderID
	}

	entryLines, err := s.posting.BuildEntryLines(rule, postCtx)
	if err != nil {
		return fmt.Errorf("build entry lines: %w", err)
	}

	lines := posting.ToJournalLineParams(entryLines)
	journalRef := reference + "-INIT"

	result, err := s.journal.Post(ctx, journal.PostParams{
		Reference:          journalRef,
		TransactionType:    "funding.bank_account.initiated",
		Narration:          narration,
		Lines:              lines,
		PostedBy:           "system",
		PostingRuleID:      &rule.ID,
		PostingRuleVersion: &rule.Version,
		Metadata: map[string]any{
			"reference": reference,
			"country":   tx.Country,
			"currency":  tx.Currency,
		},
	})
	if err != nil {
		return fmt.Errorf("post journal entry: %w", err)
	}
	if !result.Success {
		errMsg := "unknown error"
		if result.Error != nil {
			errMsg = *result.Error
		}
		return fmt.Errorf("journal posting failed: %s", errMsg)
	}

	s.logger.Info("funding initiated posted",
		zap.String("reference", reference),
		zap.Int64("journal_entry_id", *result.JournalEntryID),
	)
	return nil
}

// transactionToInitiateResult converts an existing transaction back to an InitiateResult.
func (s *Service) transactionToInitiateResult(tx *transaction.Transaction) *InitiateResult {
	result := &InitiateResult{
		Reference:         tx.Reference,
		ProviderReference: tx.ProviderReference,
		Status:            s.mapTransactionStatus(tx.Status),
	}

	// Extract redirect_url and payment_code from metadata (these remain in metadata)
	if tx.Metadata != nil {
		var metadata map[string]any
		if err := json.Unmarshal(tx.Metadata, &metadata); err == nil {
			if redirectURL, ok := metadata["redirect_url"].(string); ok {
				result.RedirectURL = &redirectURL
			}
			if paymentCode, ok := metadata["payment_code"].(string); ok {
				result.PaymentCode = &paymentCode
			}
		}
	}

	// Same VA resolution as GET /funding/{reference} (virtual_account row, funding_method, legacy metadata).
	if va := s.virtualAccountDetailsFromTransaction(context.Background(), tx); va != nil {
		result.VirtualAccount = va
	}

	return result
}

// vaToDetails converts a VirtualAccount DB record to a VirtualAccountDetails response.
func vaToDetails(va *VirtualAccount, amount decimal.Decimal) *VirtualAccountDetails {
	details := &VirtualAccountDetails{
		AccountNumber:  va.AccountNumber,
		AccountName:    va.AccountName,
		BankName:       va.BankName,
		ExpectedAmount: va.ExpectedAmount,
		Permanent:      va.Permanent,
		WalletID:       va.WalletID,
		Provider:       va.Provider,
		ExpiresAt:      va.ExpiresAt,
	}
	if va.BankCode != nil {
		details.BankCode = *va.BankCode
	}
	if details.ExpectedAmount.IsZero() {
		details.ExpectedAmount = amount
	}
	return details
}

// extractVAFromMetadata extracts virtual account details from legacy transaction metadata.
// This is a fallback for pre-migration data and can be removed once all data is migrated.
func (s *Service) extractVAFromMetadata(tx *transaction.Transaction) (*VirtualAccountDetails, error) {
	if tx.Metadata == nil {
		return nil, ErrFundingNotFound
	}

	var metadata map[string]any
	if err := json.Unmarshal(tx.Metadata, &metadata); err != nil {
		return nil, ErrFundingNotFound
	}

	accountNumber, _ := metadata["account_number"].(string)
	if accountNumber == "" {
		return nil, ErrFundingNotFound
	}

	walletID, _ := metadata["wallet_id"].(float64)
	accountName, _ := metadata["account_name"].(string)
	bankName, _ := metadata["bank_name"].(string)
	bankCode, _ := metadata["bank_code"].(string)
	// Support both legacy is_static and new permanent
	permanent, _ := metadata["permanent"].(bool)
	if !permanent {
		permanent, _ = metadata["is_static"].(bool)
	}
	provider, _ := metadata["provider"].(string)

	details := &VirtualAccountDetails{
		AccountNumber:  accountNumber,
		AccountName:    accountName,
		BankName:       bankName,
		BankCode:       bankCode,
		ExpectedAmount: tx.Amount,
		Permanent:      permanent,
		WalletID:       int64(walletID),
		Provider:       provider,
	}

	if expiresAtStr, ok := metadata["expires_at"].(string); ok {
		if t, err := time.Parse(time.RFC3339, expiresAtStr); err == nil {
			details.ExpiresAt = &t
		}
	}

	return details, nil
}

// getSenderInfo extracts senderID and senderType from InitiateParams.
func (s *Service) getSenderInfo(params InitiateParams) (string, string) {
	if params.CustomerID != nil {
		return *params.CustomerID, "customer"
	}
	if params.BusinessID != nil {
		return *params.BusinessID, "business"
	}
	return "", "customer"
}

// mapTransactionStatus maps a transaction.Status to a funding.Status.
func (s *Service) mapTransactionStatus(status transaction.Status) Status {
	switch status {
	case transaction.StatusPending:
		return StatusInitiated
	case transaction.StatusProcessing:
		return StatusPendingVerification
	case transaction.StatusConfirmed:
		return StatusVerified
	case transaction.StatusCompleted:
		return StatusSettled
	case transaction.StatusFailed:
		return StatusFailed
	case transaction.StatusReversed:
		return StatusReversed
	case transaction.StatusExpired:
		return StatusExpired
	default:
		return StatusInitiated
	}
}

// getProvider extracts the provider string from an InitiateResult.
func (s *Service) getProvider(result *InitiateResult) *string {
	if result.VirtualAccount != nil && result.VirtualAccount.Provider != "" {
		return &result.VirtualAccount.Provider
	}
	return result.ProviderReference
}

// --- Funding Method Methods ---

// CreateMethod creates a new funding method.
func (s *Service) CreateMethod(ctx context.Context, params CreateMethodParams) (*Method, error) {
	method, err := s.createMethod(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create funding method: %w", err)
	}

	s.logger.Info("funding method created",
		zap.Int64("id", method.ID),
		zap.String("channel", string(method.Channel)),
		zap.String("provider", method.ProviderID),
	)

	return method, nil
}

// GetMethod retrieves a funding method by ID.
func (s *Service) GetMethod(ctx context.Context, id int64) (*Method, error) {
	method, err := s.getMethod(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get funding method: %w", err)
	}
	return method, nil
}

// GetDefaultMethod retrieves the default funding method for an owner.
func (s *Service) GetDefaultMethod(ctx context.Context, ownerID string, ownerType string) (*Method, error) {
	method, err := s.getDefaultMethod(ctx, ownerID, ownerType)
	if err != nil {
		return nil, fmt.Errorf("get default funding method: %w", err)
	}
	return method, nil
}

// ListMethods lists funding methods for an owner.
func (s *Service) ListMethods(ctx context.Context, ownerID string, ownerType string) ([]Method, error) {
	methods, err := s.listMethods(ctx, ownerID, ownerType)
	if err != nil {
		return nil, fmt.Errorf("list funding methods: %w", err)
	}
	return methods, nil
}

// SetDefaultMethod sets a funding method as the default.
func (s *Service) SetDefaultMethod(ctx context.Context, id int64, ownerID string, ownerType string) error {
	// Verify ownership
	method, err := s.getMethod(ctx, id)
	if err != nil {
		return fmt.Errorf("set default funding method: %w", err)
	}

	if ownerType == "customer" {
		if method.CustomerID == nil || *method.CustomerID != ownerID {
			return ErrOwnerMismatch
		}
	} else if ownerType == "business" {
		if method.BusinessID == nil || *method.BusinessID != ownerID {
			return ErrOwnerMismatch
		}
	}

	if err := s.setDefaultMethod(ctx, id, ownerID, ownerType); err != nil {
		return fmt.Errorf("set default funding method: %w", err)
	}

	s.logger.Info("funding method set as default",
		zap.Int64("id", id),
		zap.String("owner_id", ownerID),
	)

	return nil
}

// DeactivateMethod deactivates a funding method.
func (s *Service) DeactivateMethod(ctx context.Context, id int64, ownerID string, ownerType string) error {
	// Verify ownership
	method, err := s.getMethod(ctx, id)
	if err != nil {
		return fmt.Errorf("deactivate funding method: %w", err)
	}

	if ownerType == "customer" {
		if method.CustomerID == nil || *method.CustomerID != ownerID {
			return ErrOwnerMismatch
		}
	} else if ownerType == "business" {
		if method.BusinessID == nil || *method.BusinessID != ownerID {
			return ErrOwnerMismatch
		}
	}

	if err := s.deactivateMethod(ctx, id); err != nil {
		return fmt.Errorf("deactivate funding method: %w", err)
	}

	s.logger.Info("funding method deactivated", zap.Int64("id", id))

	return nil
}

// UpdateMethodLastUsed updates the last used timestamp for a method.
func (s *Service) UpdateMethodLastUsed(ctx context.Context, id int64) error {
	if err := s.updateMethodLastUsed(ctx, id); err != nil {
		return fmt.Errorf("update funding method last used: %w", err)
	}
	return nil
}
