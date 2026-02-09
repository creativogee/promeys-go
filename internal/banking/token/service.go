package token

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/banking/fee"
	"github.com/promeys/promeys-go/internal/banking/journal"
	"github.com/promeys/promeys-go/internal/banking/lien"
	"github.com/promeys/promeys-go/internal/banking/posting"
	"github.com/promeys/promeys-go/internal/banking/transaction"
	"github.com/promeys/promeys-go/internal/banking/wallet"
	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/promeys/promeys-go/internal/platform/redis"
)

// LienService defines the interface for lien operations needed by token service.
type LienService interface {
	PlaceLien(ctx context.Context, params lien.CreateParams) (*lien.Lien, error)
	PlaceLienTx(ctx context.Context, tx *postgres.Tx, params lien.CreateParams) (*lien.Lien, error)
	ReleaseLien(ctx context.Context, reference string, ownerType lien.OwnerType, params lien.ReleaseParams) error
	ReleaseLienTx(ctx context.Context, tx *postgres.Tx, reference string, ownerType lien.OwnerType, params lien.ReleaseParams) error
	GetLienByReference(ctx context.Context, reference string, ownerType lien.OwnerType) (*lien.Lien, error)
	GetLienByReferenceTx(ctx context.Context, tx *postgres.Tx, reference string, ownerType lien.OwnerType) (*lien.Lien, error)
}

// Service provides token management functionality.
type Service struct {
	db          *postgres.DB
	logger      *zap.Logger
	redis       *redis.Client
	wallet      *wallet.Service
	journal     *journal.Service
	posting     *posting.Service
	fee         *fee.Service
	transaction *transaction.Service
	lien        LienService
}

// NewService creates a new token service.
func NewService(
	db *postgres.DB,
	logger *zap.Logger,
	redis *redis.Client,
	walletService *wallet.Service,
	journalService *journal.Service,
	postingService *posting.Service,
	feeService *fee.Service,
	txService *transaction.Service,
	lienService LienService,
) *Service {
	return &Service{
		db:          db,
		logger:      logger,
		redis:       redis,
		wallet:      walletService,
		journal:     journalService,
		posting:     postingService,
		fee:         feeService,
		transaction: txService,
		lien:        lienService,
	}
}

// Generate creates a new token.
func (s *Service) Generate(ctx context.Context, params GenerateParams) (*GenerateResult, error) {
	// Resolve wallet from sender + currency (one wallet per currency per customer)
	w, err := s.wallet.GetCustomerWallet(ctx, params.SenderID, params.Currency)
	if err != nil {
		return nil, fmt.Errorf("wallet not found for currency %s: %w", params.Currency, err)
	}
	senderWalletID := w.ID

	country := params.Country
	if country == "" {
		country = "NG"
	}

	// In the pure-lien model, we only hold the principal amount at token creation
	// Fees are charged only upon successful redemption
	holdAmount := params.Amount

	// Check available balance (lien-adjusted)
	var availableBalance decimal.Decimal
	err = s.db.QueryRowContext(ctx, `SELECT get_customer_available_balance($1, $2)`, params.SenderID, params.Currency).Scan(&availableBalance)
	if err != nil {
		return nil, fmt.Errorf("get available balance: %w", err)
	}
	if availableBalance.LessThan(holdAmount) {
		return nil, ErrInsufficientBalance
	}

	// Generate unique token code
	code, err := s.generateCode()
	if err != nil {
		return nil, fmt.Errorf("generate code: %w", err)
	}

	var token *Token
	var lienRef string
	err = s.db.WithSerializableTx(ctx, func(tx *postgres.Tx) error {
		var txErr error

		// Step 1: Place lien on sender wallet
		desc := "Token funds hold"
		lienResult, txErr := s.lien.PlaceLienTx(ctx, tx, lien.CreateParams{
			OwnerID:           params.SenderID,
			OwnerType:         lien.OwnerTypeCustomer,
			Amount:            holdAmount,
			Currency:          params.Currency,
			Country:           country,
			Reason:            string(lien.LienTypeHold),
			Description:       &desc,
			ExpiresAt:         params.ExpiresAt,
			ConsumerReference: &params.Reference,
		})
		if txErr != nil {
			return fmt.Errorf("place lien: %w", txErr)
		}
		lienRef = lienResult.LienReference

		// Step 2: Create token with lien reference
		token, txErr = s.create(ctx, tx, params, code, senderWalletID)
		if txErr != nil {
			return fmt.Errorf("create token: %w", txErr)
		}

		// Step 3: Update token with lien reference
		lienStatusActive := string(lien.LienStatusActive)
		token, txErr = s.update(ctx, tx, token.ID, UpdateTokenParams{
			LienReference: &lienRef,
			LienStatus:    &lienStatusActive,
		})
		if txErr != nil {
			return fmt.Errorf("update token with lien: %w", txErr)
		}

		// Step 4: Record history
		actorType := ActorTypeSender
		_, txErr = s.createHistory(ctx, tx, CreateHistoryParams{
			TokenID:    token.ID,
			FromStatus: "", // New token
			ToStatus:   StatusPending,
			Country:    token.Country,
			ActorID:    &params.SenderID,
			ActorType:  &actorType,
		})
		if txErr != nil {
			return fmt.Errorf("create history: %w", txErr)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	// Cache token
	s.cacheToken(ctx, token)

	s.logger.Info("token generated with lien",
		zap.String("token_id", token.ID),
		zap.String("token_code", token.Code),
		zap.String("sender_id", token.SenderID),
		zap.String("amount", token.Amount.String()),
		zap.String("lien_reference", lienRef),
	)

	currency := params.Currency
	if token.Currency != nil {
		currency = *token.Currency
	}

	return &GenerateResult{
		ID:        token.ID,
		Code:      token.Code,
		Amount:    token.Amount,
		Currency:  currency,
		ExpiresAt: token.ExpiresAt,
		// No fee at generation time - fee charged on redemption
		TransactionFee: decimal.Zero,
		Reference:      params.Reference,
	}, nil
}

// Redeem processes a token redemption.
func (s *Service) Redeem(ctx context.Context, params RedeemParams) (*RedeemResult, error) {
	// Get token by code
	token, err := s.getByCode(ctx, params.TokenCode)
	if err != nil {
		return nil, fmt.Errorf("get token: %w", err)
	}

	// Validate token status
	if err := s.validateTokenForRedemption(token, params.RecipientID); err != nil {
		return nil, err
	}

	currency := "NGN"
	if token.Currency != nil && *token.Currency != "" {
		currency = *token.Currency
	}
	country := token.Country
	if country == "" {
		country = "NG"
	}

	// Resolve recipient wallet (customer or business)
	recipientWalletID, recipientIsBusiness, recipientFee, err := s.resolveRecipientWalletAndFee(ctx, params.RecipientID, params.RecipientType, token.Amount, currency, country)
	if err != nil {
		return nil, err
	}

	// Conditional tokens require approval
	if token.Conditional {
		return s.createRedemptionRequest(ctx, token, params)
	}

	// Unconditional tokens can be redeemed immediately
	return s.completeRedemption(ctx, token, params, recipientWalletID, recipientIsBusiness, recipientFee)
}

// resolveRecipientWalletAndFee resolves recipient wallet and fee. Returns (walletID, isBusiness, feeAmount, error).
// recipientType must be "customer" or "business" (case-insensitive).
func (s *Service) resolveRecipientWalletAndFee(ctx context.Context, recipientID, recipientType string, amount decimal.Decimal, currency, country string) (int64, bool, decimal.Decimal, error) {
	var w *wallet.Wallet
	var err error
	var isBusiness bool

	switch strings.ToLower(strings.TrimSpace(recipientType)) {
	case "business":
		w, err = s.wallet.GetBusinessWallet(ctx, recipientID, currency)
		isBusiness = true
	case "customer":
		w, err = s.wallet.GetCustomerWallet(ctx, recipientID, currency)
	default:
		return 0, false, decimal.Zero, fmt.Errorf("invalid recipient type %q (must be customer or business)", recipientType)
	}
	if err != nil {
		return 0, false, decimal.Zero, fmt.Errorf("recipient wallet not found for currency %s: %w", currency, err)
	}

	var feeAmount decimal.Decimal
	if isBusiness {
		fees, err := s.fee.CalculateTransferFees(ctx, amount, false, false, false, true, country, currency)
		if err != nil {
			return 0, false, decimal.Zero, fmt.Errorf("calculate recipient fee: %w", err)
		}
		feeAmount = fees.RecipientBusinessFeeAmount
	}

	return w.ID, isBusiness, feeAmount, nil
}

// validateTokenForRedemption validates a token can be redeemed.
func (s *Service) validateTokenForRedemption(token *Token, recipientID string) error {
	// Check status
	switch token.Status {
	case StatusRedeemed:
		return ErrTokenAlreadyRedeemed
	case StatusCancelled:
		return ErrTokenCancelled
	case StatusExpired:
		return ErrTokenExpired
	}

	// Check expiry
	if time.Now().After(token.ExpiresAt) {
		return ErrTokenExpired
	}

	// Prevent self-redemption
	if token.SenderID == recipientID {
		return ErrSelfRedemption
	}

	// For directed tokens, check recipient matches
	if token.Directed && token.RecipientID != nil && *token.RecipientID != recipientID {
		return ErrUnauthorizedRedemption
	}

	return nil
}

// createRedemptionRequest creates a pending redemption request for conditional tokens.
func (s *Service) createRedemptionRequest(ctx context.Context, token *Token, params RedeemParams) (*RedeemResult, error) {
	// Check for existing pending request from same recipient
	lastRequest, err := s.getLastRequest(ctx, token.ID, params.RecipientID)
	if err != nil {
		return nil, fmt.Errorf("get last request: %w", err)
	}

	// Check cooldown
	if lastRequest != nil {
		cooldownEnd := lastRequest.CreatedAt.Add(time.Minute * CooldownMinutes)
		if time.Now().Before(cooldownEnd) && lastRequest.Status != RequestStatusApproved {
			return nil, ErrCooldownActive
		}
	}

	// Check max rejections
	rejections, err := s.countRejections(ctx, token.ID, params.RecipientID)
	if err != nil {
		return nil, fmt.Errorf("count rejections: %w", err)
	}
	if rejections >= MaxRejectionsPerRecipient {
		return nil, ErrMaxRejectionsReached
	}

	rt := strings.ToLower(strings.TrimSpace(params.RecipientType))
	if rt != "customer" && rt != "business" {
		return nil, fmt.Errorf("invalid recipient type for redemption request: %q", params.RecipientType)
	}
	reqMeta, err := json.Marshal(TokenRequestMetadata{RecipientType: rt})
	if err != nil {
		return nil, fmt.Errorf("marshal request metadata: %w", err)
	}
	var request *Request
	err = s.db.WithSerializableTx(ctx, func(tx *postgres.Tx) error {
		var txErr error
		request, txErr = s.createRequest(ctx, tx, CreateRequestParams{
			TokenID:     token.ID,
			RecipientID: params.RecipientID,
			SenderID:    token.SenderID,
			Metadata:    reqMeta,
		})
		if txErr != nil {
			return fmt.Errorf("create request: %w", txErr)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("create redemption request: %w", err)
	}

	s.logger.Info("token redemption request created",
		zap.String("token_id", token.ID),
		zap.String("request_id", request.ID),
		zap.String("recipient_id", params.RecipientID),
	)

	return &RedeemResult{
		Status:         "pending",
		TokenRequestID: &request.ID,
		RequestedAt:    &request.RequestedAt,
	}, nil
}

// buildTokenRedemptionPosting builds posting.Context and wallet.transfer metadata matching
// transfer.Service.buildPostingMeta / buildPostingContext so posting rules emit wallet ledger lines.
func (s *Service) buildTokenRedemptionPosting(
	ctx context.Context,
	token *Token,
	params RedeemParams,
	recipientIsBusiness bool,
	currency, country string,
) (posting.Context, decimal.Decimal, error) {
	recipientIsCustomer := !recipientIsBusiness
	senderIsBusiness := token.SenderType == SenderTypeBusiness
	senderIsCustomer := !senderIsBusiness

	fullFees, err := s.fee.CalculateTransferFees(ctx, token.Amount, senderIsCustomer, senderIsBusiness, recipientIsCustomer, recipientIsBusiness, country, currency)
	if err != nil {
		return posting.Context{}, decimal.Zero, fmt.Errorf("calculate transfer fees: %w", err)
	}

	senderFee := fullFees.SenderCustomerFeeAmount
	if senderIsBusiness {
		senderFee = fullFees.SenderBusinessFeeAmount
	}

	stamp := decimal.Zero
	if strings.EqualFold(strings.TrimSpace(currency), "NGN") {
		var stampErr error
		stamp, stampErr = s.fee.StampDutyForTransfer(ctx, token.Amount, country, currency)
		if stampErr != nil {
			return posting.Context{}, decimal.Zero, fmt.Errorf("stamp duty: %w", stampErr)
		}
	}

	meta := map[string]any{
		"amount":                        token.Amount,
		"sender_customer_id":            nil,
		"sender_business_id":            nil,
		"recipient_customer_id":         nil,
		"recipient_business_id":         nil,
		"sender_customer_fee_amount":    fullFees.SenderCustomerFeeAmount,
		"sender_business_fee_amount":    fullFees.SenderBusinessFeeAmount,
		"recipient_customer_fee_amount": fullFees.RecipientCustomerFeeAmount,
		"recipient_business_fee_amount": fullFees.RecipientBusinessFeeAmount,
		"recipient_customer_net_credit": token.Amount.Sub(fullFees.RecipientCustomerFeeAmount),
		"recipient_business_net_credit": token.Amount.Sub(fullFees.RecipientBusinessFeeAmount),
		"stamp_duty_amount":             stamp,
		"sender_debit":                 token.Amount.Add(senderFee),
		"token_id":                     token.ID,
		"lien_reference":               *token.LienReference,
	}
	if senderIsCustomer {
		meta["sender_customer_id"] = token.SenderID
	}
	if senderIsBusiness {
		meta["sender_business_id"] = token.SenderID
	}
	if recipientIsCustomer {
		meta["recipient_customer_id"] = params.RecipientID
	}
	if recipientIsBusiness {
		meta["recipient_business_id"] = params.RecipientID
	}

	recFee := fullFees.RecipientCustomerFeeAmount
	if recipientIsBusiness {
		recFee = fullFees.RecipientBusinessFeeAmount
	}

	narration := "Token redemption"
	var senderCustomerID, senderBusinessID *string
	if senderIsCustomer {
		sid := token.SenderID
		senderCustomerID = &sid
	} else {
		sid := token.SenderID
		senderBusinessID = &sid
	}
	rid := params.RecipientID
	postCtx := posting.Context{
		Amount:             token.Amount,
		FeeAmount:          senderFee,
		RecipientFeeAmount: recFee,
		CustomerID:         senderCustomerID,
		BusinessID:         senderBusinessID,
		RecipientID:        &rid,
		Currency:           currency,
		Country:            country,
		Narration:          &narration,
		Metadata:           meta,
	}
	return postCtx, senderFee, nil
}

// doRedemptionInTx posts the redemption journal and updates the token. Must be called within a transaction.
// On success, the returned sender fee matches wallet.transfer posting (sender outbound fee; stamp duty is separate lines).
func (s *Service) doRedemptionInTx(ctx context.Context, tx *postgres.Tx, token *Token, params RedeemParams, recipientWalletID int64, recipientIsBusiness bool, recipientFee decimal.Decimal) (*Token, decimal.Decimal, error) {
	// Step 0: Idempotency check - if token is already redeemed, return it
	if token.Status == StatusRedeemed {
		return token, decimal.Zero, nil
	}

	// Validate token is in a redeemable state
	if !isRedeemableStatus(token.Status) {
		return nil, decimal.Zero, fmt.Errorf("token is not redeemable (status: %s)", token.Status)
	}

	currency := "NGN"
	if token.Currency != nil && *token.Currency != "" {
		currency = *token.Currency
	}
	country := token.Country
	if country == "" {
		country = "NG"
	}

	// Step 1: Validate lien exists and is active
	if token.LienReference == nil || *token.LienReference == "" {
		return nil, decimal.Zero, ErrLienNotFound
	}
	if token.LienStatus == nil || (*token.LienStatus != string(lien.LienStatusActive) && *token.LienStatus != "pending") {
		return nil, decimal.Zero, ErrLienAlreadyReleased
	}

	// Step 2: Lock lien by getting it with FOR UPDATE through the lien service
	_, err := s.lien.GetLienByReferenceTx(ctx, tx, *token.LienReference, lien.OwnerTypeCustomer)
	if err != nil {
		return nil, decimal.Zero, fmt.Errorf("get and lock lien: %w", err)
	}

	if recipientIsBusiness && recipientFee.GreaterThan(token.Amount) {
		return nil, decimal.Zero, fmt.Errorf("recipient fee %s exceeds token amount %s", recipientFee, token.Amount)
	}

	// Step 3: Post transfer-style journal (wallet.transfer metadata + stamp duty from fee_config)
	postCtx, senderFeeAmount, err := s.buildTokenRedemptionPosting(ctx, token, params, recipientIsBusiness, currency, country)
	if err != nil {
		return nil, decimal.Zero, err
	}

	journalRef := idgen.New()

	rule, err := s.posting.GetActiveRule(ctx, "wallet.transfer")
	if err != nil {
		return nil, decimal.Zero, fmt.Errorf("get posting rule: %w", err)
	}

	entryLines, err := s.posting.BuildEntryLines(rule, postCtx)
	if err != nil {
		return nil, decimal.Zero, fmt.Errorf("build entry lines: %w", err)
	}

	// Validate entry lines balance
	var sumDebits, sumCredits decimal.Decimal
	for _, el := range entryLines {
		sumDebits = sumDebits.Add(el.DebitAmount)
		sumCredits = sumCredits.Add(el.CreditAmount)
	}
	if !sumDebits.Equal(sumCredits) {
		return nil, decimal.Zero, fmt.Errorf("posting rule produced unbalanced lines: debits=%s credits=%s",
			sumDebits, sumCredits)
	}

	lines := posting.ToJournalLineParams(entryLines)

	postResult, err := s.journal.PostTx(ctx, tx, journal.PostParams{
		Reference:          journalRef,
		TransactionType:    "token.redemption",
		Narration:          "Token redemption with lien consumption",
		Lines:              lines,
		PostedBy:           params.RecipientID,
		PostingRuleID:      &rule.ID,
		PostingRuleVersion: &rule.Version,
		Metadata: map[string]any{
			"token_id":         token.ID,
			"country":          country,
			"currency":         currency,
			"lien_reference":   *token.LienReference,
			"principal_amount": token.Amount.String(),
			"sender_fee":       senderFeeAmount.String(),
		},
	})
	if err != nil {
		return nil, decimal.Zero, fmt.Errorf("post journal: %w", err)
	}
	if !postResult.Success {
		errMsg := "unknown error"
		if postResult.Error != nil {
			errMsg = *postResult.Error
		}
		return nil, decimal.Zero, fmt.Errorf("journal posting failed: %s", errMsg)
	}

	// Step 4: Consume (release) the lien atomically
	releaseReason := "Token redeemed - lien consumed"
	err = s.lien.ReleaseLienTx(ctx, tx, *token.LienReference, lien.OwnerTypeCustomer, lien.ReleaseParams{
		ReleasedBy:    "system",
		ReleaseReason: &releaseReason,
	})
	if err != nil {
		return nil, decimal.Zero, fmt.Errorf("consume lien: %w", err)
	}

	// Step 5: Update token with redeemed status and consumed lien status
	now := time.Now()
	status := StatusRedeemed
	lienStatusConsumed := "consumed"
	updatedToken, err := s.update(ctx, tx, token.ID, UpdateTokenParams{
		RecipientID:       &params.RecipientID,
		RecipientWalletID: &recipientWalletID,
		Status:            &status,
		LienStatus:        &lienStatusConsumed,
		LienReleasedAt:    &now,
	})
	if err != nil {
		return nil, decimal.Zero, fmt.Errorf("update token: %w", err)
	}

	// Step 6: Record history
	actorType := ActorTypeRecipient
	_, err = s.createHistory(ctx, tx, CreateHistoryParams{
		TokenID:    token.ID,
		FromStatus: token.Status,
		ToStatus:   StatusRedeemed,
		Country:    token.Country,
		ActorID:    &params.RecipientID,
		ActorType:  &actorType,
		Method:     &params.Method,
		IPAddress:  params.IPAddress,
		DeviceInfo: params.DeviceInfo,
	})
	if err != nil {
		return nil, decimal.Zero, fmt.Errorf("create history: %w", err)
	}

	return updatedToken, senderFeeAmount, nil
}

// completeRedemption completes the token redemption.
func (s *Service) completeRedemption(ctx context.Context, token *Token, params RedeemParams, recipientWalletID int64, recipientIsBusiness bool, recipientFee decimal.Decimal) (*RedeemResult, error) {
	var updatedToken *Token
	var senderFeeAmount decimal.Decimal
	err := s.db.WithSerializableTx(ctx, func(tx *postgres.Tx) error {
		var txErr error
		updatedToken, senderFeeAmount, txErr = s.doRedemptionInTx(ctx, tx, token, params, recipientWalletID, recipientIsBusiness, recipientFee)
		return txErr
	})
	if err != nil {
		return nil, fmt.Errorf("complete redemption: %w", err)
	}

	// Invalidate cache
	s.invalidateCache(ctx, token.Code)

	s.logger.Info("token redeemed",
		zap.String("token_id", token.ID),
		zap.String("recipient_id", params.RecipientID),
		zap.String("amount", token.Amount.String()),
	)

	// Record transaction for both sender and recipient visibility.
	// Reference is separate from the journal reference; token.Reference was used at generation.
	if _, err := s.transaction.Create(ctx, s.buildRedemptionTxParams(token, params.RecipientID, recipientIsBusiness, recipientFee, senderFeeAmount)); err != nil {
		s.logger.Warn("failed to record redemption transaction", zap.Error(err), zap.String("token_id", token.ID))
	}

	reference := updatedToken.Reference
	return &RedeemResult{
		Status:    "redeemed",
		Reference: &reference,
		TokenID:   &updatedToken.ID,
	}, nil
}

// ActionRequest approves or rejects a token redemption request.
func (s *Service) ActionRequest(ctx context.Context, params ActionRequestParams) (*Token, error) {
	// Get request
	request, err := s.getRequest(ctx, params.TokenRequestID)
	if err != nil {
		return nil, fmt.Errorf("get request: %w", err)
	}

	// Verify only sender can action
	if request.SenderID != params.ActorID {
		return nil, ErrUnauthorizedAction
	}

	// Verify request is pending
	if request.Status != RequestStatusPending {
		return nil, ErrRequestAlreadyActioned
	}

	// Get token
	token, err := s.get(ctx, request.TokenID)
	if err != nil {
		return nil, fmt.Errorf("get token: %w", err)
	}

	if params.Action == "approve" {
		return s.approveRequest(ctx, token, request)
	}

	return s.rejectRequest(ctx, token, request, params.RejectionReason)
}

// approveRequest approves a redemption request and completes the redemption (posts journal, credits recipient).
func (s *Service) approveRequest(ctx context.Context, token *Token, request *Request) (*Token, error) {
	currency := "NGN"
	if token.Currency != nil && *token.Currency != "" {
		currency = *token.Currency
	}
	country := token.Country
	if country == "" {
		country = "NG"
	}

	// Same recipient_type as at redeem time — stored in token_request.metadata (see TokenRequestMetadata).
	reqMeta, err := ParseTokenRequestMetadata(request.Metadata)
	if err != nil {
		return nil, fmt.Errorf("token request metadata: %w", err)
	}
	recipientType, err := reqMeta.NormalizedRecipientType()
	if err != nil {
		return nil, fmt.Errorf("token request metadata: %w", err)
	}

	recipientWalletID, recipientIsBusiness, recipientFee, err := s.resolveRecipientWalletAndFee(ctx, request.RecipientID, recipientType, token.Amount, currency, country)
	if err != nil {
		return nil, fmt.Errorf("resolve recipient wallet: %w", err)
	}

	redeemParams := RedeemParams{RecipientID: request.RecipientID}

	var updatedToken *Token
	var senderFeeAmount decimal.Decimal
	err = s.db.WithSerializableTx(ctx, func(tx *postgres.Tx) error {
		// Update request status first
		status := RequestStatusApproved
		_, txErr := s.updateRequest(ctx, tx, request.ID, UpdateRequestParams{
			Status: &status,
		})
		if txErr != nil {
			return fmt.Errorf("update request: %w", txErr)
		}

		// Run redemption (post journal, update token, record history)
		updatedToken, senderFeeAmount, txErr = s.doRedemptionInTx(ctx, tx, token, redeemParams, recipientWalletID, recipientIsBusiness, recipientFee)
		return txErr
	})
	if err != nil {
		return nil, fmt.Errorf("approve request: %w", err)
	}

	// Invalidate cache
	s.invalidateCache(ctx, token.Code)

	s.logger.Info("token request approved",
		zap.String("token_id", token.ID),
		zap.String("request_id", request.ID),
		zap.String("recipient_id", request.RecipientID),
	)

	// Record transaction for sender and recipient visibility.
	if _, err := s.transaction.Create(ctx, s.buildRedemptionTxParams(token, request.RecipientID, recipientIsBusiness, recipientFee, senderFeeAmount)); err != nil {
		s.logger.Warn("failed to record redemption transaction", zap.Error(err), zap.String("token_id", token.ID))
	}

	return updatedToken, nil
}

// rejectRequest rejects a redemption request.
func (s *Service) rejectRequest(ctx context.Context, token *Token, request *Request, reason *string) (*Token, error) {
	err := s.db.WithSerializableTx(ctx, func(tx *postgres.Tx) error {
		// Update request status
		status := RequestStatusRejected
		_, txErr := s.updateRequest(ctx, tx, request.ID, UpdateRequestParams{
			Status:          &status,
			RejectionReason: reason,
		})
		if txErr != nil {
			return fmt.Errorf("update request: %w", txErr)
		}

		// Record history (token status doesn't change on rejection)
		actorType := ActorTypeSender
		_, txErr = s.createHistory(ctx, tx, CreateHistoryParams{
			TokenID:    token.ID,
			FromStatus: token.Status,
			ToStatus:   token.Status, // No change
			Country:    token.Country,
			ActorID:    &token.SenderID,
			ActorType:  &actorType,
			Reason:     reason,
		})
		if txErr != nil {
			return fmt.Errorf("create history: %w", txErr)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reject request: %w", err)
	}

	s.logger.Info("token request rejected",
		zap.String("token_id", token.ID),
		zap.String("request_id", request.ID),
		zap.String("recipient_id", request.RecipientID),
	)

	return token, nil
}

// Get retrieves a token by ID.
func (s *Service) Get(ctx context.Context, id string) (*Token, error) {
	token, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get token: %w", err)
	}
	return token, nil
}

// GetByCode retrieves a token by code.
func (s *Service) GetByCode(ctx context.Context, code string) (*Token, error) {
	token, err := s.getByCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("get token by code: %w", err)
	}
	return token, nil
}

// List retrieves a paginated list of tokens.
func (s *Service) List(ctx context.Context, filter Filter) ([]Token, int64, error) {
	tokens, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list tokens: %w", err)
	}
	return tokens, total, nil
}

// Cancel cancels a pending token and releases the associated lien.
func (s *Service) Cancel(ctx context.Context, id, actorID string) (*Token, error) {
	token, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get token: %w", err)
	}

	// Only sender can cancel
	if token.SenderID != actorID {
		return nil, ErrUnauthorizedAction
	}

	// Can only cancel pending/approved tokens
	if !isCancellableStatus(token.Status) {
		return nil, fmt.Errorf("token cannot be cancelled in status %s", token.Status)
	}

	// Idempotency: if already cancelled, return the token
	if token.Status == StatusCancelled {
		return token, nil
	}

	var updatedToken *Token
	err = s.db.WithSerializableTx(ctx, func(tx *postgres.Tx) error {
		// Step 1: Release the lien if it exists and is active
		if token.LienReference != nil && *token.LienReference != "" {
			if token.LienStatus == nil || *token.LienStatus == string(lien.LienStatusActive) {
				releaseReason := "Token cancelled by sender"
				releaseErr := s.lien.ReleaseLienTx(ctx, tx, *token.LienReference, lien.OwnerTypeCustomer, lien.ReleaseParams{
					ReleasedBy:    actorID,
					ReleaseReason: &releaseReason,
				})
				if releaseErr != nil {
					return fmt.Errorf("release lien: %w", releaseErr)
				}
			}
		}

		now := time.Now()
		status := StatusCancelled
		lienStatusCancelled := "cancelled"

		// Step 2: Update token status and lien info
		var txErr error
		updatedToken, txErr = s.update(ctx, tx, id, UpdateTokenParams{
			Status:         &status,
			LienStatus:     &lienStatusCancelled,
			LienReleasedAt: &now,
		})
		if txErr != nil {
			return fmt.Errorf("update token: %w", txErr)
		}

		// Step 3: Record history
		actorType := ActorTypeSender
		_, txErr = s.createHistory(ctx, tx, CreateHistoryParams{
			TokenID:    token.ID,
			FromStatus: token.Status,
			ToStatus:   StatusCancelled,
			Country:    token.Country,
			ActorID:    &actorID,
			ActorType:  &actorType,
			Reason:     strPtr("cancelled by sender"),
		})
		if txErr != nil {
			return fmt.Errorf("create history: %w", txErr)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cancel token: %w", err)
	}

	// Invalidate cache
	s.invalidateCache(ctx, token.Code)

	s.logger.Info("token cancelled with lien release",
		zap.String("token_id", token.ID),
		zap.String("actor_id", actorID),
		zap.String("lien_reference", derefString(token.LienReference)),
	)

	return updatedToken, nil
}

// GetRequest retrieves a token request by ID.
func (s *Service) GetRequest(ctx context.Context, id string) (*Request, error) {
	request, err := s.getRequest(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get request: %w", err)
	}
	return request, nil
}

// ListRequests retrieves all requests for a token.
func (s *Service) ListRequests(ctx context.Context, tokenID string) ([]Request, error) {
	requests, err := s.listRequests(ctx, tokenID)
	if err != nil {
		return nil, fmt.Errorf("list requests: %w", err)
	}
	return requests, nil
}

// GetHistory retrieves the history for a token.
func (s *Service) GetHistory(ctx context.Context, tokenID string) ([]History, error) {
	history, err := s.listHistory(ctx, tokenID)
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}
	return history, nil
}

// CleanupExpired marks expired tokens.
func (s *Service) CleanupExpired(ctx context.Context) (int, error) {
	count, err := s.cleanupExpired(ctx)
	if err != nil {
		return 0, fmt.Errorf("cleanup expired: %w", err)
	}

	if count > 0 {
		s.logger.Info("expired tokens cleaned up", zap.Int("count", count))
	}

	return count, nil
}

// GetExpiredPendingTokens retrieves pending tokens that have expired.
// Used by the token expiration cron job to find tokens that need refunds.
func (s *Service) GetExpiredPendingTokens(ctx context.Context, limit int) ([]Token, error) {
	tokens, err := s.getExpiredPendingTokens(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("get expired pending tokens: %w", err)
	}
	return tokens, nil
}

// MarkTokenExpired marks a token as expired and updates the lien status.
// Note: The actual lien release happens asynchronously via the token topic consumer.
func (s *Service) MarkTokenExpired(ctx context.Context, tokenID string) (*Token, error) {
	var token *Token
	err := s.db.WithSerializableTx(ctx, func(tx *postgres.Tx) error {
		// Get the token first
		var txErr error
		token, txErr = s.get(ctx, tokenID)
		if txErr != nil {
			return fmt.Errorf("get token: %w", txErr)
		}

		// Verify it's pending and expired
		if token.Status != StatusPending {
			return fmt.Errorf("token status is %s, not pending", token.Status)
		}
		if time.Now().Before(token.ExpiresAt) {
			return fmt.Errorf("token has not expired yet")
		}

		// Update status to expired and mark lien as expired (to be released async)
		status := StatusExpired
		lienStatusExpired := "expired"
		token, txErr = s.update(ctx, tx, tokenID, UpdateTokenParams{
			Status:     &status,
			LienStatus: &lienStatusExpired,
		})
		if txErr != nil {
			return fmt.Errorf("update token: %w", txErr)
		}

		// Record history
		actorType := ActorTypeSystem
		reason := "token expired"
		_, txErr = s.createHistory(ctx, tx, CreateHistoryParams{
			TokenID:    tokenID,
			FromStatus: StatusPending,
			ToStatus:   StatusExpired,
			Country:    token.Country,
			ActorType:  &actorType,
			Reason:     &reason,
		})
		if txErr != nil {
			return fmt.Errorf("create history: %w", txErr)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("mark token expired: %w", err)
	}

	// Invalidate cache
	s.invalidateCache(ctx, token.Code)

	s.logger.Info("token marked as expired (lien release pending async)",
		zap.String("token_id", tokenID),
		zap.String("sender_id", token.SenderID),
		zap.String("amount", token.Amount.String()),
		zap.String("lien_reference", derefString(token.LienReference)),
	)

	return token, nil
}

// ValidateCode validates a token code format and status.
func (s *Service) ValidateCode(ctx context.Context, code string) (bool, error) {
	valid, err := s.validateTokenCode(ctx, code)
	if err != nil {
		return false, fmt.Errorf("validate token code: %w", err)
	}
	return valid, nil
}

// GetOutstandingExposure returns total pending/approved token amounts for a customer.
func (s *Service) GetOutstandingExposure(ctx context.Context, customerID, currency string) (decimal.Decimal, error) {
	exposure, err := s.getOutstandingExposure(ctx, customerID, currency)
	if err != nil {
		return decimal.Zero, fmt.Errorf("get outstanding exposure: %w", err)
	}
	return exposure, nil
}

// generateCode generates a unique 12-character alphanumeric token code.
func (s *Service) generateCode() (string, error) {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	code := make([]byte, TokenCodeLength)

	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		code[i] = charset[n.Int64()]
	}

	return string(code), nil
}

// cacheToken caches a token in Redis.
func (s *Service) cacheToken(ctx context.Context, token *Token) {
	if s.redis == nil {
		return
	}

	ttl := time.Until(token.ExpiresAt)
	if ttl <= 0 {
		return
	}

	// Cap TTL at 24 hours
	if ttl > 24*time.Hour {
		ttl = 24 * time.Hour
	}

	key := fmt.Sprintf("promeys:tokens:%s", token.Code)
	s.redis.Set(ctx, key, token.ID, ttl)
}

// invalidateCache removes a token from the cache.
func (s *Service) invalidateCache(ctx context.Context, code string) {
	if s.redis == nil {
		return
	}

	key := fmt.Sprintf("promeys:tokens:%s", code)
	_ = s.redis.Del(ctx, key)
}

// LookupPartyDisplay returns display name and phone for a customer or business.
func (s *Service) LookupPartyDisplay(ctx context.Context, id, typ string) (name, phone string, err error) {
	switch typ {
	case "business":
		var n, pn string
		err = s.db.QueryRowContext(ctx, `SELECT name, COALESCE(phone_number, '') FROM business WHERE id = $1`, id).Scan(&n, &pn)
		if err != nil {
			return "", "", fmt.Errorf("lookup business: %w", err)
		}
		name = strings.TrimSpace(n)
		phone = strings.TrimSpace(pn)
	default:
		var fn, ln sql.NullString
		var pn string
		err = s.db.QueryRowContext(ctx, `SELECT COALESCE(first_name, ''), COALESCE(last_name, ''), COALESCE(phone_number, '') FROM customer WHERE id = $1`, id).Scan(&fn, &ln, &pn)
		if err != nil {
			return "", "", fmt.Errorf("lookup customer: %w", err)
		}
		name = strings.TrimSpace(fn.String + " " + ln.String)
		phone = strings.TrimSpace(pn)
	}
	if name == "" {
		name = "Someone"
	}
	return name, phone, nil
}

// buildRedemptionTxParams constructs the transaction.CreateParams for a completed token redemption.
// The transaction record gives both the token sender and recipient visibility in their transaction history.
// senderFeeAmount must match the outbound transfer fee posted on redemption (wallet.transfer rule); stamp duty is not included in total_amount (same as wallet.transfer anchor rows).
func (s *Service) buildRedemptionTxParams(token *Token, recipientID string, recipientIsBusiness bool, recipientFee, senderFeeAmount decimal.Decimal) transaction.CreateParams {
	currency := "NGN"
	if token.Currency != nil && *token.Currency != "" {
		currency = *token.Currency
	}
	country := token.Country
	if country == "" {
		country = "NG"
	}

	recipOwnerType := transaction.OwnerTypeCustomer
	if recipientIsBusiness {
		recipOwnerType = transaction.OwnerTypeBusiness
	}

	channel := "token"
	narration := narrationForTokenRedemption(token)
	completed := transaction.StatusCompleted

	return transaction.CreateParams{
		Reference:          idgen.New(),
		SenderID:           token.SenderID,
		SenderType:         transaction.OwnerTypeCustomer,
		RecipientID:        &recipientID,
		RecipientType:      &recipOwnerType,
		TransactionType:    "token.redemption",
		Amount:             token.Amount,
		SenderFeeAmount:    senderFeeAmount,
		RecipientFeeAmount: recipientFee,
		Currency:           currency,
		Country:            country,
		IsInternal:         true,
		Channel:            &channel,
		Narration:          &narration,
		Status:             &completed,
		Metadata:           map[string]any{"token_id": token.ID, "token_code": token.Code},
	}
}

// narrationForTokenRedemption uses token.metadata.narration when set (legacy NestJS parity), else a default label.
func narrationForTokenRedemption(token *Token) string {
	const fallback = "Token redemption"
	if len(token.Metadata) == 0 {
		return fallback
	}
	var m map[string]any
	if err := json.Unmarshal(token.Metadata, &m); err != nil {
		return fallback
	}
	raw, ok := m["narration"]
	if !ok || raw == nil {
		return fallback
	}
	s, ok := raw.(string)
	if !ok {
		return fallback
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return fallback
	}
	return s
}

// strPtr returns a pointer to a string.
func strPtr(s string) *string {
	return &s
}

// derefString safely dereferences a string pointer.
func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// isRedeemableStatus returns true if the token status allows redemption.
func isRedeemableStatus(status Status) bool {
	return status == StatusPending || status == StatusApproved
}

// isCancellableStatus returns true if the token status allows cancellation.
func isCancellableStatus(status Status) bool {
	return status == StatusPending || status == StatusApproved
}

// Revoke revokes a token by an admin and releases the associated lien.
func (s *Service) Revoke(ctx context.Context, id string, adminID string, reason string) (*Token, error) {
	token, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get token: %w", err)
	}

	// Can only revoke tokens in non-terminal states
	if token.Status == StatusRedeemed || token.Status == StatusExpired ||
		token.Status == StatusCancelled || token.Status == StatusRevoked {
		return nil, ErrTokenTerminal
	}

	// Idempotency: if already revoked, return the token
	if token.Status == StatusRevoked {
		return token, nil
	}

	var updatedToken *Token
	err = s.db.WithSerializableTx(ctx, func(tx *postgres.Tx) error {
		// Step 1: Release the lien if it exists and is active
		if token.LienReference != nil && *token.LienReference != "" {
			if token.LienStatus == nil || *token.LienStatus == string(lien.LienStatusActive) {
				releaseReason := fmt.Sprintf("Token revoked by admin: %s", reason)
				releaseErr := s.lien.ReleaseLienTx(ctx, tx, *token.LienReference, lien.OwnerTypeCustomer, lien.ReleaseParams{
					ReleasedBy:    adminID,
					ReleaseReason: &releaseReason,
				})
				if releaseErr != nil {
					return fmt.Errorf("release lien: %w", releaseErr)
				}
			}
		}

		now := time.Now()
		status := StatusRevoked
		lienStatusRevoked := "revoked"

		// Step 2: Update token status and lien info
		var txErr error
		updatedToken, txErr = s.update(ctx, tx, id, UpdateTokenParams{
			Status:         &status,
			LienStatus:     &lienStatusRevoked,
			LienReleasedAt: &now,
		})
		if txErr != nil {
			return fmt.Errorf("update token: %w", txErr)
		}

		// Step 3: Record history
		actorType := ActorTypeSystem
		_, txErr = s.createHistory(ctx, tx, CreateHistoryParams{
			TokenID:    token.ID,
			FromStatus: token.Status,
			ToStatus:   StatusRevoked,
			Country:    token.Country,
			ActorID:    &adminID,
			ActorType:  &actorType,
			Reason:     &reason,
		})
		if txErr != nil {
			return fmt.Errorf("create history: %w", txErr)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("revoke token: %w", err)
	}

	// Invalidate cache
	s.invalidateCache(ctx, token.Code)

	s.logger.Info("token revoked by admin with lien release",
		zap.String("token_id", token.ID),
		zap.String("admin_id", adminID),
		zap.String("reason", reason),
		zap.String("lien_reference", derefString(token.LienReference)),
	)

	return updatedToken, nil
}
