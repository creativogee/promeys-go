package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/banking/reconciliation"
	"github.com/promeys/promeys-go/internal/banking/schedule"
	"github.com/promeys/promeys-go/internal/banking/token"
	"github.com/promeys/promeys-go/internal/operations/discovery"
	"github.com/promeys/promeys-go/internal/operations/inquiry"
	"github.com/promeys/promeys-go/internal/operations/notification"
	"github.com/promeys/promeys-go/internal/operations/subscription"
	"github.com/promeys/promeys-go/internal/platform/cron"
	"github.com/promeys/promeys-go/internal/platform/kafka"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// CronRegistry holds all cron job handlers and their dependencies.
type CronRegistry struct {
	db                    *postgres.DB
	outbox                *kafka.Outbox
	producer              *kafka.Producer
	subscriptionService   *subscription.Service
	discoveryService      *discovery.Service
	inquiryService        *inquiry.Service
	tokenService          *token.Service
	scheduleService       *schedule.Service
	reconciliationService *reconciliation.Service
	notificationService   *notification.Service
	logger                *zap.Logger
}

// NewCronRegistry creates a new cron registry.
func NewCronRegistry(
	db *postgres.DB,
	outbox *kafka.Outbox,
	producer *kafka.Producer,
	subscriptionService *subscription.Service,
	discoveryService *discovery.Service,
	inquiryService *inquiry.Service,
	tokenService *token.Service,
	scheduleService *schedule.Service,
	reconciliationService *reconciliation.Service,
	notificationService *notification.Service,
	logger *zap.Logger,
) *CronRegistry {
	return &CronRegistry{
		db:                    db,
		outbox:                outbox,
		producer:              producer,
		subscriptionService:   subscriptionService,
		discoveryService:      discoveryService,
		inquiryService:        inquiryService,
		tokenService:          tokenService,
		scheduleService:       scheduleService,
		reconciliationService: reconciliationService,
		notificationService:   notificationService,
		logger:                logger,
	}
}

// RegisterAll registers all cron jobs with the scheduler.
func (r *CronRegistry) RegisterAll(scheduler *cron.Scheduler) error {
	jobs := []cron.Job{
		// Subscription billing jobs
		{
			Name:     "process_invoices",
			Schedule: "*/30 * * * * *", // Every 30 seconds
			Handler:  r.processInvoices,
		},
		{
			Name:     "billing_reminders",
			Schedule: "0 0 9 * * *", // Daily at 9am
			Handler:  r.sendBillingReminders,
		},
		{
			Name:     "outstanding_reminders",
			Schedule: "0 0 9 * * *", // Daily at 9am
			Handler:  r.sendOutstandingPaymentReminders,
		},
		{
			Name:     "escalate_invoices",
			Schedule: "0 0 3 * * *", // Daily at 3am
			Handler:  r.escalateUnpaidInvoices,
		},

		// Schedule polling
		{
			Name:     "poll_due_schedules",
			Schedule: "*/10 * * * * *", // Every 10 seconds
			Handler:  r.pollDueSchedules,
		},

		// Token expiration
		{
			Name:     "process_expired_tokens",
			Schedule: "0 * * * * *", // Every minute
			Handler:  r.processExpiredTokens,
		},

		// Discovery/popularity
		{
			Name:     "popularity_leaderboard",
			Schedule: "0 0 0 * * *", // Daily at midnight
			Handler:  r.processDailyPopularityLeaderboard,
		},

		// Inquiries
		{
			Name:     "expire_inquiries",
			Schedule: "0 * * * * *", // Every minute
			Handler:  r.expireInquiries,
		},
		{
			Name:     "daily_reconciliation",
			Schedule: "0 30 19 * * *", // Daily at 7:30pm
			Handler:  r.processDailyReconciliation,
		},
	}

	for _, job := range jobs {
		if err := scheduler.Register(job); err != nil {
			return err
		}
	}

	return nil
}

// =============================================================================
// Subscription Billing Jobs
// =============================================================================

func (r *CronRegistry) processInvoices(ctx context.Context) error {
	r.logger.Debug("checking for subscriptions to invoice")

	const batchSize = 50

	// Get subscriptions due for billing
	subscriptions, err := r.subscriptionService.GetDueForBilling(ctx, batchSize)
	if err != nil {
		r.logger.Error("failed to get subscriptions due for billing", zap.Error(err))
		return nil // Don't fail the cron job
	}

	if len(subscriptions) == 0 {
		return nil
	}

	r.logger.Info("processing invoices",
		zap.Int("count", len(subscriptions)),
	)

	for _, sub := range subscriptions {
		// Calculate invoice amount
		estimate, err := r.subscriptionService.EstimateInvoice(ctx, &sub)
		if err != nil {
			r.logger.Error("failed to estimate invoice",
				zap.String("subscription_id", sub.ID),
				zap.Error(err),
			)
			continue
		}

		// Create invoice
		invoiceURL := fmt.Sprintf("/api/v1/invoices/%s", idgen.New())
		metadata, _ := json.Marshal(map[string]any{
			"zone_fee":         estimate.ZoneFee.String(),
			"tier_fee":         estimate.TierFee.String(),
			"base_monthly_fee": estimate.BaseMonthlyFee.String(),
		})

		invoice, err := r.subscriptionService.CreateInvoice(ctx, subscription.CreateInvoiceParams{
			BusinessID:         sub.BusinessID,
			Type:               subscription.InvoiceTypeSubscription,
			SubscriptionID:     &sub.ID,
			BillingPeriodStart: sub.BillingCycleStart,
			BillingPeriodEnd:   sub.ExpiresAt,
			AmountDue:          estimate.AmountDue,
			URL:                invoiceURL,
			Currency:           estimate.Currency,
			DueAt:              sub.ExpiresAt,
			Metadata:           metadata,
		})

		if err != nil {
			r.logger.Error("failed to create invoice",
				zap.String("subscription_id", sub.ID),
				zap.Error(err),
			)
			continue
		}

		// Update subscription billing dates
		if err := r.subscriptionService.UpdateSubscriptionBillingDates(ctx, sub.ID); err != nil {
			r.logger.Error("failed to update billing dates",
				zap.String("subscription_id", sub.ID),
				zap.Error(err),
			)
		}

		// Queue notification via outbox
		if err := r.queueInvoiceNotification(ctx, invoice, &sub); err != nil {
			r.logger.Warn("failed to queue invoice notification",
				zap.String("invoice_id", invoice.ID),
				zap.Error(err),
			)
		}

		r.logger.Info("invoice created",
			zap.String("subscription_id", sub.ID),
			zap.String("invoice_id", invoice.ID),
			zap.String("amount_due", estimate.AmountDue.String()),
		)
	}

	return nil
}

func (r *CronRegistry) queueInvoiceNotification(ctx context.Context, invoice *subscription.Invoice, sub *subscription.Subscription) error {
	return notification.EnqueueInApp(ctx, r.notificationService, r.outbox, nil, notification.InAppEnqueueParams{
		TemplateName:  "system_plain",
		Country:       "NG",
		RecipientID:   sub.BusinessID,
		RecipientType: "business",
		Metadata: map[string]interface{}{
			"subject": "New Invoice Generated",
			"body": fmt.Sprintf(
				"A new invoice for %s %s has been generated for your subscription. Due date: %s",
				invoice.Currency, invoice.AmountDue.String(), invoice.DueAt.Format("2006-01-02"),
			),
			"invoice_id":      invoice.ID,
			"subscription_id": sub.ID,
			"amount_due":      invoice.AmountDue.String(),
		},
		Entity:   "invoice",
		EntityID: invoice.ID,
	})
}

func (r *CronRegistry) sendBillingReminders(ctx context.Context) error {
	r.logger.Debug("sending billing reminders")

	const batchSize = 100

	// Send reminders for 7, 3, and 1 day before billing
	reminderDays := []int{7, 3, 1}

	for _, days := range reminderDays {
		subscriptions, err := r.subscriptionService.GetDueReminders(ctx, days, batchSize)
		if err != nil {
			r.logger.Error("failed to get subscriptions for reminders",
				zap.Int("days_before", days),
				zap.Error(err),
			)
			continue
		}

		for _, sub := range subscriptions {
			// Estimate the upcoming invoice amount
			estimate, err := r.subscriptionService.EstimateInvoice(ctx, &sub)
			if err != nil {
				r.logger.Warn("failed to estimate invoice for reminder",
					zap.String("subscription_id", sub.ID),
					zap.Error(err),
				)
				continue
			}

			err = notification.EnqueueInApp(ctx, r.notificationService, r.outbox, nil, notification.InAppEnqueueParams{
				TemplateName:  "system_plain",
				Country:       "NG",
				RecipientID:   sub.BusinessID,
				RecipientType: "business",
				Metadata: map[string]interface{}{
					"subject": fmt.Sprintf("Billing Reminder - %d Days", days),
					"body": fmt.Sprintf(
						"Your subscription payment of NGN %s is due in %d days on %s.",
						estimate.AmountDue.String(), days, sub.NextBillingDate.Format("2006-01-02"),
					),
					"subscription_id": sub.ID,
					"days_until_due":  days,
					"amount_due":      estimate.AmountDue.String(),
				},
				Entity:   "business",
				EntityID: sub.BusinessID,
			})
			if err != nil {
				r.logger.Warn("failed to queue billing reminder",
					zap.String("subscription_id", sub.ID),
					zap.Error(err),
				)
			}
		}

		if len(subscriptions) > 0 {
			r.logger.Info("billing reminders queued",
				zap.Int("days_before", days),
				zap.Int("count", len(subscriptions)),
			)
		}
	}

	return nil
}

func (r *CronRegistry) sendOutstandingPaymentReminders(ctx context.Context) error {
	r.logger.Debug("sending outstanding payment reminders")

	const batchSize = 100

	// Send reminders for invoices overdue by 1, 3, and 7 days
	overdueDays := []int{1, 3, 7}

	for _, days := range overdueDays {
		invoices, err := r.subscriptionService.GetOverdueInvoices(ctx, days, batchSize)
		if err != nil {
			r.logger.Error("failed to get overdue invoices",
				zap.Int("days_overdue", days),
				zap.Error(err),
			)
			continue
		}

		for _, inv := range invoices {
			err := notification.EnqueueInApp(ctx, r.notificationService, r.outbox, nil, notification.InAppEnqueueParams{
				TemplateName:  "system_plain",
				Country:       "NG",
				RecipientID:   inv.BusinessID,
				RecipientType: "business",
				Metadata: map[string]interface{}{
					"subject": fmt.Sprintf("Payment Overdue - %d Days", days),
					"body": fmt.Sprintf(
						"Your invoice payment of %s %s is %d days overdue. Please settle to avoid service disruption.",
						inv.Currency, inv.AmountUnpaid.String(), days,
					),
					"invoice_id":    inv.ID,
					"days_overdue":  days,
					"amount_unpaid": inv.AmountUnpaid.String(),
				},
				Entity:   "business",
				EntityID: inv.BusinessID,
			})
			if err != nil {
				r.logger.Warn("failed to queue overdue reminder",
					zap.String("invoice_id", inv.ID),
					zap.Error(err),
				)
			}
		}

		if len(invoices) > 0 {
			r.logger.Info("overdue reminders queued",
				zap.Int("days_overdue", days),
				zap.Int("count", len(invoices)),
			)
		}
	}

	return nil
}

func (r *CronRegistry) escalateUnpaidInvoices(ctx context.Context) error {
	r.logger.Debug("escalating unpaid invoices")

	const batchSize = 100
	const escalationDays = 7

	invoices, err := r.subscriptionService.GetOverdueInvoices(ctx, escalationDays, batchSize)
	if err != nil {
		r.logger.Error("failed to get invoices for escalation", zap.Error(err))
		return nil
	}

	escalatedCount := 0
	for _, inv := range invoices {
		if err := r.subscriptionService.EscalateInvoice(ctx, inv.ID); err != nil {
			r.logger.Error("failed to escalate invoice",
				zap.String("invoice_id", inv.ID),
				zap.Error(err),
			)
			continue
		}

		err := notification.EnqueueInApp(ctx, r.notificationService, r.outbox, nil, notification.InAppEnqueueParams{
			TemplateName:  "system_plain",
			Country:       "NG",
			RecipientID:   inv.BusinessID,
			RecipientType: "business",
			Metadata: map[string]interface{}{
				"subject": "Invoice Escalated to Collections",
				"body": fmt.Sprintf(
					"Your invoice of %s %s has been escalated to collections due to non-payment. Please contact support immediately.",
					inv.Currency, inv.AmountUnpaid.String(),
				),
				"invoice_id":    inv.ID,
				"amount_unpaid": inv.AmountUnpaid.String(),
			},
			Entity:   "business",
			EntityID: inv.BusinessID,
		})
		if err != nil {
			r.logger.Warn("failed to queue escalation notification",
				zap.String("invoice_id", inv.ID),
				zap.Error(err),
			)
		}

		escalatedCount++
	}

	if escalatedCount > 0 {
		r.logger.Info("invoices escalated to collections",
			zap.Int("count", escalatedCount),
		)
	}

	return nil
}

// =============================================================================
// Schedule Polling Job
// =============================================================================

func (r *CronRegistry) pollDueSchedules(ctx context.Context) error {
	r.logger.Debug("polling for due schedules")

	schedules, err := r.scheduleService.GetDueSchedules(ctx)
	if err != nil {
		r.logger.Error("failed to get due schedules", zap.Error(err))
		return nil
	}

	if len(schedules) == 0 {
		return nil
	}

	r.logger.Info("processing due schedules",
		zap.Int("count", len(schedules)),
	)

	for _, sch := range schedules {
		// Parse the schedule config for amount calculation
		var config map[string]any
		if len(sch.Config) > 0 {
			if err := json.Unmarshal(sch.Config, &config); err != nil {
				r.logger.Warn("failed to parse schedule config",
					zap.Int64("schedule_id", sch.ID),
					zap.Error(err),
				)
				continue
			}
		}

		// Calculate amount from config
		var calculatedAmount float64
		if amount, ok := config["amount"].(float64); ok {
			calculatedAmount = amount
		} else if amountStr, ok := config["amount"].(string); ok {
			if d, err := decimal.NewFromString(amountStr); err == nil {
				calculatedAmount, _ = d.Float64()
			}
		}

		// Get pocket ID if this is a pocket schedule
		var pocketID string
		if pid, ok := config["pocket_id"].(float64); ok {
			pocketID = fmt.Sprintf("%d", int64(pid))
		} else if pidStr, ok := config["pocket_id"].(string); ok {
			pocketID = pidStr
		}

		// Build the trigger payload
		idempotencyKey := fmt.Sprintf("schedule-%d-%s", sch.ID, time.Now().Format("2006-01-02T15:04:05"))
		payload := map[string]any{
			"schedule_id":       fmt.Sprintf("%d", sch.ID),
			"category":          sch.Category,
			"schedule_type":     config["type"],
			"customer_id":       sch.OwnerID,
			"pocket_id":         pocketID,
			"calculated_amount": calculatedAmount,
			"idempotency_key":   idempotencyKey,
			"trigger_context":   config,
		}

		// Publish to the schedule.triggered topic
		if err := r.outbox.Append(ctx, nil, kafka.TopicScheduleTriggered, "schedule", fmt.Sprintf("%d", sch.ID), payload, nil); err != nil {
			r.logger.Error("failed to publish schedule trigger",
				zap.Int64("schedule_id", sch.ID),
				zap.Error(err),
			)
			continue
		}

		r.logger.Debug("schedule trigger published",
			zap.Int64("schedule_id", sch.ID),
			zap.String("category", sch.Category),
		)
	}

	return nil
}

// =============================================================================
// Token Expiration Job
// =============================================================================

func (r *CronRegistry) processExpiredTokens(ctx context.Context) error {
	r.logger.Debug("checking for expired tokens")

	const batchSize = 100

	// Get expired pending tokens
	tokens, err := r.tokenService.GetExpiredPendingTokens(ctx, batchSize)
	if err != nil {
		r.logger.Error("failed to get expired tokens", zap.Error(err))
		return nil
	}

	if len(tokens) == 0 {
		return nil
	}

	r.logger.Info("processing expired tokens for async lien release",
		zap.Int("count", len(tokens)),
	)

	processedCount := 0
	for _, t := range tokens {
		// Mark token as expired
		expiredToken, err := r.tokenService.MarkTokenExpired(ctx, t.ID)
		if err != nil {
			r.logger.Error("failed to mark token as expired",
				zap.String("token_id", t.ID),
				zap.Error(err),
			)
			continue
		}

		// Publish TOKEN_EXPIRED event to token topic for async lien release
		// Using decimal-string for amount precision
		currency := "NGN"
		if t.Currency != nil {
			currency = *t.Currency
		}

		// Include lien reference for traceability
		var lienRef string
		if expiredToken.LienReference != nil {
			lienRef = *expiredToken.LienReference
		}

		payload := map[string]any{
			"event_type":       "TOKEN_EXPIRED",
			"token_id":         expiredToken.ID,
			"token_code":       expiredToken.Code,
			"sender_id":        expiredToken.SenderID,
			"sender_wallet_id": expiredToken.SenderWalletID,
			"amount":           expiredToken.Amount.String(), // Decimal string for precision
			"currency":         currency,
			"country":          expiredToken.Country,
			"lien_reference":   lienRef,
			"expired_at":       time.Now().UTC().Format(time.RFC3339),
			"idempotency_key":  expiredToken.ID + ":expired:" + time.Now().UTC().Format("20060102"),
		}

		// Publish to token topic for async lien release processing
		if err := r.outbox.Append(ctx, nil, kafka.TopicToken, "token", expiredToken.ID, payload, nil); err != nil {
			r.logger.Error("failed to publish token expired event",
				zap.String("token_id", expiredToken.ID),
				zap.Error(err),
			)
			continue
		}

		processedCount++
	}

	if processedCount > 0 {
		r.logger.Info("expired tokens processed",
			zap.Int("count", processedCount),
		)
	}

	return nil
}

// =============================================================================
// Discovery/Popularity Job
// =============================================================================

func (r *CronRegistry) processDailyPopularityLeaderboard(ctx context.Context) error {
	r.logger.Debug("computing daily popularity leaderboard")

	// Calculate for yesterday
	yesterday := startOfUTCDay(time.Now().AddDate(0, 0, -1))
	const topLimit = 100

	// Use the discovery service to calculate and store top businesses
	if err := r.discoveryService.CalculateTopBusinesses(ctx, yesterday, topLimit); err != nil {
		r.logger.Error("failed to calculate top businesses",
			zap.Time("date", yesterday),
			zap.Error(err),
		)
		return nil
	}

	r.logger.Info("daily popularity leaderboard computed",
		zap.Time("date", yesterday),
		zap.Int("limit", topLimit),
	)

	return nil
}

func (r *CronRegistry) expireInquiries(ctx context.Context) error {
	n, err := r.inquiryService.ExpireStale(ctx)

	if err != nil {
		r.logger.Error("expire inquiries failed", zap.Error(err))
		return nil
	}

	if n > 0 {
		r.logger.Info("expired stale inquiries", zap.Int64("count", n))
	}
	return nil
}

func (r *CronRegistry) processDailyReconciliation(ctx context.Context) error {
	if r.reconciliationService == nil {
		r.logger.Warn("reconciliation service not configured; skipping daily reconciliation job")
		return nil
	}

	runDate := startOfUTCDay(time.Now())
	processed, err := r.reconciliationService.RunScheduledDailyReconciliation(ctx, runDate)
	if err != nil {
		r.logger.Error("daily nostro reconciliation failed",
			zap.Time("run_date", runDate),
			zap.Error(err),
		)
		return nil
	}

	r.logger.Info("daily nostro reconciliation completed",
		zap.Time("run_date", runDate),
		zap.Int("processed_accounts", processed),
	)
	return nil
}

// startOfUTCDay returns the start of the day in UTC.
func startOfUTCDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
