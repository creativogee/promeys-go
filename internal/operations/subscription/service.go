package subscription

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/currency"
	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/promeys/promeys-go/internal/platform/redis"
)

// Default zone rate per square meter (₦250/m²).
var defaultZoneRate = decimal.NewFromInt(250)

// Service provides subscription management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
	redis  *redis.Client
}

// NewService creates a new subscription service.
func NewService(db *postgres.DB, logger *zap.Logger, redis *redis.Client) *Service {
	return &Service{
		db:     db,
		logger: logger,
		redis:  redis,
	}
}

// Subscribe creates a new subscription for a business.
func (s *Service) Subscribe(ctx context.Context, params SubscribeParams) (*Subscription, error) {
	// Validate billing cycle
	if params.BillingCycle != BillingCycleMonthly && params.BillingCycle != BillingCycleYearly {
		return nil, ErrInvalidBillingCycle
	}

	// Check for existing active subscription
	exists, err := s.checkActiveSubscription(ctx, params.BusinessID, params.Type)
	if err != nil {
		return nil, fmt.Errorf("check active subscription: %w", err)
	}
	if exists {
		return nil, ErrSubscriptionAlreadyExists
	}


	// Calculate billing dates
	now := time.Now()
	billingCycleStart := now

	var expiresAt time.Time
	switch params.BillingCycle {
	case BillingCycleMonthly:
		expiresAt = now.AddDate(0, 1, 0)
	case BillingCycleYearly:
		expiresAt = now.AddDate(1, 0, 0)
	}

	// Calculate base monthly fee from tier
	baseMonthlyFee := GetTierFee(params.Feature)

	createParams := CreateSubscriptionParams{
		BusinessID:        params.BusinessID,
		Type:              params.Type,
		Feature:           params.Feature,
		PolygonID:         params.PolygonID,
		BaseMonthlyFee:    baseMonthlyFee,
		BillingCycle:      params.BillingCycle,
		BillingCycleStart: billingCycleStart,
		ExpiresAt:         expiresAt,
		NextBillingDate:   expiresAt,
	}

	subscription, err := s.create(ctx, createParams)
	if err != nil {
		return nil, fmt.Errorf("create subscription: %w", err)
	}

	s.logger.Info("subscription created",
		zap.String("subscription_id", subscription.ID),
		zap.String("business_id", subscription.BusinessID),
		zap.String("type", string(subscription.Type)),
	)

	return subscription, nil
}

// Get retrieves a subscription by ID.
func (s *Service) Get(ctx context.Context, id string) (*Subscription, error) {
	subscription, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get subscription: %w", err)
	}
	return subscription, nil
}

// GetByBusiness retrieves an active subscription for a business by type.
func (s *Service) GetByBusiness(ctx context.Context, businessID string, subType SubscriptionType) (*Subscription, error) {
	subscription, err := s.getByBusinessAndType(ctx, businessID, subType)
	if err != nil {
		return nil, fmt.Errorf("get subscription by business: %w", err)
	}
	return subscription, nil
}

// List retrieves a paginated list of subscriptions.
func (s *Service) List(ctx context.Context, filter SubscriptionFilter) ([]Subscription, int64, error) {
	subscriptions, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list subscriptions: %w", err)
	}
	return subscriptions, total, nil
}

// Update updates a subscription.
func (s *Service) Update(ctx context.Context, id string, params UpdateSubscriptionParams) (*Subscription, error) {
	subscription, err := s.update(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update subscription: %w", err)
	}

	s.logger.Info("subscription updated",
		zap.String("subscription_id", subscription.ID),
	)

	return subscription, nil
}

// Cancel cancels a subscription.
func (s *Service) Cancel(ctx context.Context, id string) (*Subscription, error) {
	status := SubscriptionStatusCancelled
	subscription, err := s.update(ctx, id, UpdateSubscriptionParams{
		Status: &status,
	})
	if err != nil {
		return nil, fmt.Errorf("cancel subscription: %w", err)
	}

	s.logger.Info("subscription cancelled",
		zap.String("subscription_id", subscription.ID),
	)

	return subscription, nil
}

// EstimateInvoice calculates an invoice estimate for a subscription.
func (s *Service) EstimateInvoice(ctx context.Context, subscription *Subscription) (*InvoiceEstimate, error) {
	// Derive currency from business country (scales to multi-country)
	country, err := s.getBusinessCountry(ctx, subscription.BusinessID)
	if err != nil {
		country = "" // fallback to default currency
	}
	curr := currency.FromCountry(country)

	// Calculate zone fee
	zoneFee, err := s.calculateZoneFee(ctx, subscription)
	if err != nil {
		// If polygon not found, use zero
		zoneFee = decimal.Zero
	}

	// Calculate tier fee
	tierFee := GetTierFee(subscription.Feature)

	// Total amount due = base fee + zone fee + tier fee
	amountDue := subscription.BaseMonthlyFee.Add(zoneFee).Add(tierFee)

	// For yearly billing, multiply by 12
	if subscription.BillingCycle == BillingCycleYearly {
		amountDue = amountDue.Mul(decimal.NewFromInt(12))
	}

	// Estimate shows what will be due; no payments have been made yet
	return &InvoiceEstimate{
		AmountDue:          amountDue,
		AmountPaid:         decimal.Zero,
		AmountUnpaid:       amountDue,
		Currency:           curr,
		BillingPeriodStart: subscription.BillingCycleStart,
		BillingPeriodEnd:   subscription.ExpiresAt,
		DueAt:              subscription.ExpiresAt,
		ZoneFee:            zoneFee,
		TierFee:            tierFee,
		BaseMonthlyFee:     subscription.BaseMonthlyFee,
	}, nil
}

// GetInvoice retrieves an invoice by ID with business validation.
func (s *Service) GetInvoice(ctx context.Context, id, businessID string) (*Invoice, error) {
	invoice, err := s.getInvoice(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get invoice: %w", err)
	}

	// Verify ownership
	if invoice.BusinessID != businessID {
		return nil, ErrInvoiceNotFound
	}

	return invoice, nil
}

// ListInvoices retrieves a paginated list of invoices.
func (s *Service) ListInvoices(ctx context.Context, filter InvoiceFilter) ([]Invoice, int64, error) {
	invoices, total, err := s.listInvoices(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list invoices: %w", err)
	}
	return invoices, total, nil
}

// calculateZoneFee calculates the zone-based fee for a subscription.
func (s *Service) calculateZoneFee(ctx context.Context, subscription *Subscription) (decimal.Decimal, error) {
	if subscription.PolygonID == nil {
		return decimal.Zero, nil
	}

	// Get polygon area
	area, err := s.getPolygonArea(ctx, *subscription.PolygonID)
	if err != nil {
		return decimal.Zero, err
	}

	// Calculate fee: area * rate per square meter
	// TODO: Get zone rate from fee config service
	zoneFee := area.Mul(defaultZoneRate)

	return zoneFee, nil
}

// ValidateOwnership validates that a subscription belongs to a business.
func (s *Service) ValidateOwnership(ctx context.Context, subscriptionID, businessID string) error {
	subscription, err := s.get(ctx, subscriptionID)
	if err != nil {
		return fmt.Errorf("validate subscription ownership: %w", err)
	}

	if subscription.BusinessID != businessID {
		return ErrUnauthorized
	}

	return nil
}

// =============================================================================
// Billing Methods (used by cron jobs)
// =============================================================================

// GetDueForBilling retrieves subscriptions due for billing.
func (s *Service) GetDueForBilling(ctx context.Context, limit int) ([]Subscription, error) {
	subscriptions, err := s.getDueForBilling(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("get due for billing: %w", err)
	}
	return subscriptions, nil
}

// CreateInvoice creates an invoice for a subscription.
func (s *Service) CreateInvoice(ctx context.Context, params CreateInvoiceParams) (*Invoice, error) {
	invoice, err := s.createInvoice(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create invoice: %w", err)
	}

	s.logger.Info("invoice created",
		zap.String("invoice_id", invoice.ID),
		zap.String("business_id", invoice.BusinessID),
		zap.String("amount_due", invoice.AmountDue.String()),
	)

	return invoice, nil
}

// UpdateInvoice updates an invoice.
func (s *Service) UpdateInvoice(ctx context.Context, id string, params UpdateInvoiceParams) (*Invoice, error) {
	invoice, err := s.updateInvoice(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update invoice: %w", err)
	}
	return invoice, nil
}

// UpdateSubscriptionBillingDates updates subscription billing dates after successful billing.
func (s *Service) UpdateSubscriptionBillingDates(ctx context.Context, id string) error {
	subscription, err := s.get(ctx, id)
	if err != nil {
		return fmt.Errorf("get subscription: %w", err)
	}

	// Calculate new billing dates
	now := time.Now()
	var newExpiry time.Time
	switch subscription.BillingCycle {
	case BillingCycleMonthly:
		newExpiry = subscription.ExpiresAt.AddDate(0, 1, 0)
	case BillingCycleYearly:
		newExpiry = subscription.ExpiresAt.AddDate(1, 0, 0)
	default:
		newExpiry = subscription.ExpiresAt.AddDate(0, 1, 0)
	}

	if err := s.updateBillingDates(ctx, id, now, newExpiry, newExpiry); err != nil {
		return fmt.Errorf("update billing dates: %w", err)
	}

	s.logger.Info("subscription billing dates updated",
		zap.String("subscription_id", id),
		zap.Time("new_expiry", newExpiry),
	)

	return nil
}

// GetDueReminders retrieves subscriptions that need billing reminders.
// daysBeforeDue: number of days before billing date (e.g., 7, 3, 1).
func (s *Service) GetDueReminders(ctx context.Context, daysBeforeDue int, limit int) ([]Subscription, error) {
	subscriptions, err := s.getSubscriptionsDueInDays(ctx, daysBeforeDue, limit)
	if err != nil {
		return nil, fmt.Errorf("get due reminders: %w", err)
	}
	return subscriptions, nil
}

// GetOverdueInvoices retrieves invoices that are overdue.
// daysOverdue: minimum number of days past due date.
func (s *Service) GetOverdueInvoices(ctx context.Context, daysOverdue int, limit int) ([]Invoice, error) {
	invoices, err := s.getOverdueInvoices(ctx, daysOverdue, limit)
	if err != nil {
		return nil, fmt.Errorf("get overdue invoices: %w", err)
	}
	return invoices, nil
}

// EscalateInvoice marks an invoice as in collections.
func (s *Service) EscalateInvoice(ctx context.Context, id string) error {
	now := time.Now()
	status := InvoiceStatusInCollections
	_, err := s.updateInvoice(ctx, id, UpdateInvoiceParams{
		Status:      &status,
		EscalatedAt: &now,
	})
	if err != nil {
		return fmt.Errorf("escalate invoice: %w", err)
	}

	s.logger.Info("invoice escalated to collections",
		zap.String("invoice_id", id),
	)

	return nil
}
