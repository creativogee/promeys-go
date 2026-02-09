package points

import (
	"context"
	"fmt"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides points management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new points service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// GetBalance retrieves the points balance for an owner.
func (s *Service) GetBalance(ctx context.Context, ownerID string, ownerType OwnerType) (*PointsBalance, error) {
	balance, err := s.getBalance(ctx, ownerID, ownerType)
	if err != nil {
		return nil, fmt.Errorf("get balance: %w", err)
	}
	return balance, nil
}

// EnsureBalance ensures a points balance exists for an owner, creating one if needed.
func (s *Service) EnsureBalance(ctx context.Context, ownerID string, ownerType OwnerType) (*PointsBalance, error) {
	balance, err := s.ensureBalance(ctx, ownerID, ownerType)
	if err != nil {
		return nil, fmt.Errorf("ensure balance: %w", err)
	}
	return balance, nil
}

// Earn awards points to an owner.
func (s *Service) Earn(ctx context.Context, params EarnParams) (*PointsTransaction, error) {
	if params.Points.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidPointsAmount
	}

	// Ensure balance exists
	balance, err := s.ensureBalance(ctx, params.OwnerID, params.OwnerType)
	if err != nil {
		return nil, fmt.Errorf("ensure balance: %w", err)
	}

	// Create transaction
	txn := &PointsTransaction{
		TransactionID: idgen.New(),
		OwnerID:       params.OwnerID,
		OwnerType:     params.OwnerType,
		Type:          TransactionTypeEarn,
		Points:        params.Points,
		BalanceBefore: balance.CurrentBalance,
		BalanceAfter:  balance.CurrentBalance.Add(params.Points),
		Reference:     params.Reference,
		RuleID:        params.RuleID,
		Description:   params.Description,
		Metadata:      params.Metadata,
	}

	if err := s.earnPoints(ctx, txn); err != nil {
		return nil, fmt.Errorf("earn points: %w", err)
	}

	s.logger.Info("points earned",
		zap.String("owner_id", params.OwnerID),
		zap.String("owner_type", string(params.OwnerType)),
		zap.String("points", params.Points.String()),
		zap.String("balance_after", txn.BalanceAfter.String()),
	)

	return txn, nil
}

// Redeem redeems points for an owner.
// This converts points to currency and credits the owner's wallet.
func (s *Service) Redeem(ctx context.Context, params RedeemParams) (*PointsTransaction, error) {
	if params.Points.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidPointsAmount
	}

	// Get current balance
	balance, err := s.getBalance(ctx, params.OwnerID, params.OwnerType)
	if err != nil {
		return nil, fmt.Errorf("get balance: %w", err)
	}

	if balance.CurrentBalance.LessThan(params.Points) {
		return nil, ErrInsufficientPoints
	}

	// Calculate monetary value
	moneyAmount := params.Points.Mul(decimal.NewFromInt(PointConversionRate))

	// Create transaction
	txn := &PointsTransaction{
		TransactionID: idgen.New(),
		OwnerID:       params.OwnerID,
		OwnerType:     params.OwnerType,
		Type:          TransactionTypeRedeem,
		Points:        params.Points,
		BalanceBefore: balance.CurrentBalance,
		BalanceAfter:  balance.CurrentBalance.Sub(params.Points),
		Description:   "Points redemption",
		Metadata:      params.Metadata,
	}

	// Redeem points and post journal entry
	if err := s.redeemPoints(ctx, txn, moneyAmount, params.Narration); err != nil {
		return nil, fmt.Errorf("redeem points: %w", err)
	}

	s.logger.Info("points redeemed",
		zap.String("owner_id", params.OwnerID),
		zap.String("owner_type", string(params.OwnerType)),
		zap.String("points", params.Points.String()),
		zap.String("money_amount", moneyAmount.String()),
		zap.String("balance_after", txn.BalanceAfter.String()),
	)

	return txn, nil
}

// EarnTx awards points to an owner within an existing database transaction.
func (s *Service) EarnTx(ctx context.Context, tx *postgres.Tx, params EarnParams) (*PointsTransaction, error) {
	if params.Points.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidPointsAmount
	}

	// Ensure balance exists
	balance, err := s.ensureBalance(ctx, params.OwnerID, params.OwnerType)
	if err != nil {
		return nil, fmt.Errorf("ensure balance: %w", err)
	}

	// Create transaction
	txn := &PointsTransaction{
		TransactionID: idgen.New(),
		OwnerID:       params.OwnerID,
		OwnerType:     params.OwnerType,
		Type:          TransactionTypeEarn,
		Points:        params.Points,
		BalanceBefore: balance.CurrentBalance,
		BalanceAfter:  balance.CurrentBalance.Add(params.Points),
		Reference:     params.Reference,
		RuleID:        params.RuleID,
		Description:   params.Description,
		Metadata:      params.Metadata,
	}

	if err := s.earnPointsTx(ctx, tx, txn); err != nil {
		return nil, fmt.Errorf("earn points tx: %w", err)
	}

	s.logger.Info("points earned (tx)",
		zap.String("owner_id", params.OwnerID),
		zap.String("owner_type", string(params.OwnerType)),
		zap.String("points", params.Points.String()),
		zap.String("balance_after", txn.BalanceAfter.String()),
	)

	return txn, nil
}

// RedeemTx redeems points for an owner within an existing database transaction.
func (s *Service) RedeemTx(ctx context.Context, tx *postgres.Tx, params RedeemParams) (*PointsTransaction, error) {
	if params.Points.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidPointsAmount
	}

	// Get current balance
	balance, err := s.getBalance(ctx, params.OwnerID, params.OwnerType)
	if err != nil {
		return nil, fmt.Errorf("get balance: %w", err)
	}

	if balance.CurrentBalance.LessThan(params.Points) {
		return nil, ErrInsufficientPoints
	}

	// Create transaction
	txn := &PointsTransaction{
		TransactionID: idgen.New(),
		OwnerID:       params.OwnerID,
		OwnerType:     params.OwnerType,
		Type:          TransactionTypeRedeem,
		Points:        params.Points,
		BalanceBefore: balance.CurrentBalance,
		BalanceAfter:  balance.CurrentBalance.Sub(params.Points),
		Description:   "Points redemption",
		Metadata:      params.Metadata,
	}

	if err := s.redeemPointsTx(ctx, tx, txn); err != nil {
		return nil, fmt.Errorf("redeem points tx: %w", err)
	}

	s.logger.Info("points redeemed (tx)",
		zap.String("owner_id", params.OwnerID),
		zap.String("owner_type", string(params.OwnerType)),
		zap.String("points", params.Points.String()),
		zap.String("balance_after", txn.BalanceAfter.String()),
	)

	return txn, nil
}

// Adjust adjusts points balance (admin only).
func (s *Service) Adjust(ctx context.Context, params AdjustParams) (*PointsTransaction, error) {
	// Ensure balance exists
	balance, err := s.ensureBalance(ctx, params.OwnerID, params.OwnerType)
	if err != nil {
		return nil, fmt.Errorf("ensure balance: %w", err)
	}

	newBalance := balance.CurrentBalance.Add(params.Points)
	if newBalance.LessThan(decimal.Zero) {
		return nil, ErrInsufficientPoints
	}

	// Create transaction
	txn := &PointsTransaction{
		TransactionID: idgen.New(),
		OwnerID:       params.OwnerID,
		OwnerType:     params.OwnerType,
		Type:          TransactionTypeAdjust,
		Points:        params.Points,
		BalanceBefore: balance.CurrentBalance,
		BalanceAfter:  newBalance,
		Description:   params.Description,
		Metadata:      params.Metadata,
	}

	if err := s.adjustPoints(ctx, txn); err != nil {
		return nil, fmt.Errorf("adjust points: %w", err)
	}

	s.logger.Info("points adjusted",
		zap.String("owner_id", params.OwnerID),
		zap.String("owner_type", string(params.OwnerType)),
		zap.String("points", params.Points.String()),
		zap.String("adjusted_by", params.AdjustedBy),
		zap.String("balance_after", txn.BalanceAfter.String()),
	)

	return txn, nil
}

// ListTransactions lists points transactions with filters.
func (s *Service) ListTransactions(ctx context.Context, ownerID string, ownerType OwnerType, filter TransactionFilter) ([]PointsTransaction, int64, error) {
	filter.OwnerID = &ownerID
	filter.OwnerType = &ownerType

	transactions, total, err := s.listTransactions(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list transactions: %w", err)
	}
	return transactions, total, nil
}

// ExpirePoints expires points that have passed their expiration date.
// Returns the number of points expired.
func (s *Service) ExpirePoints(ctx context.Context) (int64, error) {
	count, err := s.expirePoints(ctx)
	if err != nil {
		return 0, fmt.Errorf("expire points: %w", err)
	}

	if count > 0 {
		s.logger.Info("points expired",
			zap.Int64("count", count),
		)
	}

	return count, nil
}

// Earn Rules

// CreateRule creates a new earn rule.
func (s *Service) CreateRule(ctx context.Context, params CreateRuleParams) (*EarnRule, error) {
	rule, err := s.createRule(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create rule: %w", err)
	}

	s.logger.Info("earn rule created",
		zap.Int64("id", rule.ID),
		zap.String("name", rule.Name),
		zap.String("transaction_type", rule.TransactionType),
	)

	return rule, nil
}

// GetRule retrieves an earn rule by ID.
func (s *Service) GetRule(ctx context.Context, id int64) (*EarnRule, error) {
	rule, err := s.getRule(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get rule: %w", err)
	}
	return rule, nil
}

// GetActiveRule retrieves an active earn rule for a transaction type.
func (s *Service) GetActiveRule(ctx context.Context, transactionType string) (*EarnRule, error) {
	rule, err := s.getActiveRule(ctx, transactionType)
	if err != nil {
		return nil, fmt.Errorf("get active rule: %w", err)
	}
	return rule, nil
}

// UpdateRule updates an earn rule.
func (s *Service) UpdateRule(ctx context.Context, id int64, params UpdateRuleParams) (*EarnRule, error) {
	rule, err := s.updateRule(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update rule: %w", err)
	}

	s.logger.Info("earn rule updated",
		zap.Int64("id", rule.ID),
	)

	return rule, nil
}

// ListRules lists earn rules with filters.
func (s *Service) ListRules(ctx context.Context, filter RuleFilter) ([]EarnRule, int64, error) {
	rules, total, err := s.listRules(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list rules: %w", err)
	}
	return rules, total, nil
}

// GetCustomerBalance retrieves the points balance for a customer.
func (s *Service) GetCustomerBalance(ctx context.Context, customerID string) (*PointsBalance, error) {
	return s.GetBalance(ctx, customerID, OwnerTypeCustomer)
}

// GetBusinessBalance retrieves the points balance for a business.
func (s *Service) GetBusinessBalance(ctx context.Context, businessID string) (*PointsBalance, error) {
	return s.GetBalance(ctx, businessID, OwnerTypeBusiness)
}

// ListCustomerTransactions lists points transactions for a customer.
func (s *Service) ListCustomerTransactions(ctx context.Context, customerID string, filter TransactionFilter) ([]PointsTransaction, int64, error) {
	return s.ListTransactions(ctx, customerID, OwnerTypeCustomer, filter)
}

// ListBusinessTransactions lists points transactions for a business.
func (s *Service) ListBusinessTransactions(ctx context.Context, businessID string, filter TransactionFilter) ([]PointsTransaction, int64, error) {
	return s.ListTransactions(ctx, businessID, OwnerTypeBusiness, filter)
}
