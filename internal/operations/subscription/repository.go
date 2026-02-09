package subscription

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
)

// create inserts a new subscription into the database.
func (s *Service) create(ctx context.Context, params CreateSubscriptionParams) (*Subscription, error) {
	subID := idgen.New()

	query := `
		INSERT INTO subscription (
			id, business_id, type, feature, polygon_id, pricing_tier_id,
			status, base_monthly_fee, billing_cycle, billing_cycle_start,
			expires_at, next_billing_date, points_balance
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			'active', $7, $8, $9,
			$10, $11, 0
		)
		RETURNING id, business_id, type, feature, polygon_id, pricing_tier_id,
			status, base_monthly_fee, billing_cycle, billing_cycle_start,
			expires_at, next_billing_date, last_billed_at, points_balance,
			points_converted_at, created_at, updated_at
	`

	var sub Subscription
	err := s.db.QueryRowContext(ctx, query,
		subID,
		params.BusinessID,
		params.Type,
		params.Feature,
		params.PolygonID,
		params.PricingTierID,
		params.BaseMonthlyFee,
		params.BillingCycle,
		params.BillingCycleStart,
		params.ExpiresAt,
		params.NextBillingDate,
	).Scan(
		&sub.ID,
		&sub.BusinessID,
		&sub.Type,
		&sub.Feature,
		&sub.PolygonID,
		&sub.PricingTierID,
		&sub.Status,
		&sub.BaseMonthlyFee,
		&sub.BillingCycle,
		&sub.BillingCycleStart,
		&sub.ExpiresAt,
		&sub.NextBillingDate,
		&sub.LastBilledAt,
		&sub.PointsBalance,
		&sub.PointsConvertedAt,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &sub, nil
}

// get retrieves a subscription by ID.
func (s *Service) get(ctx context.Context, id string) (*Subscription, error) {
	query := `
		SELECT id, business_id, type, feature, polygon_id, pricing_tier_id,
			status, base_monthly_fee, billing_cycle, billing_cycle_start,
			expires_at, next_billing_date, last_billed_at, points_balance,
			points_converted_at, created_at, updated_at
		FROM subscription
		WHERE id = $1
	`

	var sub Subscription
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&sub.ID,
		&sub.BusinessID,
		&sub.Type,
		&sub.Feature,
		&sub.PolygonID,
		&sub.PricingTierID,
		&sub.Status,
		&sub.BaseMonthlyFee,
		&sub.BillingCycle,
		&sub.BillingCycleStart,
		&sub.ExpiresAt,
		&sub.NextBillingDate,
		&sub.LastBilledAt,
		&sub.PointsBalance,
		&sub.PointsConvertedAt,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSubscriptionNotFound
		}
		return nil, err
	}

	return &sub, nil
}

// getByBusinessAndType retrieves an active subscription by business ID and type.
func (s *Service) getByBusinessAndType(ctx context.Context, businessID string, subType SubscriptionType) (*Subscription, error) {
	query := `
		SELECT id, business_id, type, feature, polygon_id, pricing_tier_id,
			status, base_monthly_fee, billing_cycle, billing_cycle_start,
			expires_at, next_billing_date, last_billed_at, points_balance,
			points_converted_at, created_at, updated_at
		FROM subscription
		WHERE business_id = $1 AND type = $2 AND status = 'active'
	`

	var sub Subscription
	err := s.db.QueryRowContext(ctx, query, businessID, subType).Scan(
		&sub.ID,
		&sub.BusinessID,
		&sub.Type,
		&sub.Feature,
		&sub.PolygonID,
		&sub.PricingTierID,
		&sub.Status,
		&sub.BaseMonthlyFee,
		&sub.BillingCycle,
		&sub.BillingCycleStart,
		&sub.ExpiresAt,
		&sub.NextBillingDate,
		&sub.LastBilledAt,
		&sub.PointsBalance,
		&sub.PointsConvertedAt,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &sub, nil
}

// list retrieves a paginated list of subscriptions.
func (s *Service) list(ctx context.Context, filter SubscriptionFilter) ([]Subscription, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.BusinessID != nil {
		conditions = append(conditions, fmt.Sprintf("business_id = $%d", argIdx))
		args = append(args, *filter.BusinessID)
		argIdx++
	}

	if filter.Type != nil {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argIdx))
		args = append(args, *filter.Type)
		argIdx++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM subscription " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, business_id, type, feature, polygon_id, pricing_tier_id,
			status, base_monthly_fee, billing_cycle, billing_cycle_start,
			expires_at, next_billing_date, last_billed_at, points_balance,
			points_converted_at, created_at, updated_at
		FROM subscription
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var subscriptions []Subscription
	for rows.Next() {
		var sub Subscription
		if err := rows.Scan(
			&sub.ID,
			&sub.BusinessID,
			&sub.Type,
			&sub.Feature,
			&sub.PolygonID,
			&sub.PricingTierID,
			&sub.Status,
			&sub.BaseMonthlyFee,
			&sub.BillingCycle,
			&sub.BillingCycleStart,
			&sub.ExpiresAt,
			&sub.NextBillingDate,
			&sub.LastBilledAt,
			&sub.PointsBalance,
			&sub.PointsConvertedAt,
			&sub.CreatedAt,
			&sub.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		subscriptions = append(subscriptions, sub)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return subscriptions, total, nil
}

// update updates a subscription.
func (s *Service) update(ctx context.Context, id string, params UpdateSubscriptionParams) (*Subscription, error) {
	var setClauses []string
	var args []any
	argIdx := 1

	if params.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *params.Status)
		argIdx++
	}

	if params.Feature != nil {
		setClauses = append(setClauses, fmt.Sprintf("feature = $%d", argIdx))
		args = append(args, *params.Feature)
		argIdx++
	}

	if len(setClauses) == 0 {
		return s.get(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE subscription
		SET %s
		WHERE id = $%d
		RETURNING id, business_id, type, feature, polygon_id, pricing_tier_id,
			status, base_monthly_fee, billing_cycle, billing_cycle_start,
			expires_at, next_billing_date, last_billed_at, points_balance,
			points_converted_at, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIdx)

	var sub Subscription
	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&sub.ID,
		&sub.BusinessID,
		&sub.Type,
		&sub.Feature,
		&sub.PolygonID,
		&sub.PricingTierID,
		&sub.Status,
		&sub.BaseMonthlyFee,
		&sub.BillingCycle,
		&sub.BillingCycleStart,
		&sub.ExpiresAt,
		&sub.NextBillingDate,
		&sub.LastBilledAt,
		&sub.PointsBalance,
		&sub.PointsConvertedAt,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSubscriptionNotFound
		}
		return nil, err
	}

	return &sub, nil
}

// getInvoice retrieves an invoice by ID.
func (s *Service) getInvoice(ctx context.Context, id string) (*Invoice, error) {
	query := `
		SELECT id, business_id, type, subscription_id, status,
			billing_period_start, billing_period_end, amount_due, amount_paid,
			amount_unpaid, url, currency, due_at, paid_at, last_payment_attempt_at,
			last_payment_at, payment_attempts, escalated_at, metadata,
			created_at, updated_at
		FROM invoice
		WHERE id = $1
	`

	var inv Invoice
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&inv.ID,
		&inv.BusinessID,
		&inv.Type,
		&inv.SubscriptionID,
		&inv.Status,
		&inv.BillingPeriodStart,
		&inv.BillingPeriodEnd,
		&inv.AmountDue,
		&inv.AmountPaid,
		&inv.AmountUnpaid,
		&inv.URL,
		&inv.Currency,
		&inv.DueAt,
		&inv.PaidAt,
		&inv.LastPaymentAttemptAt,
		&inv.LastPaymentAt,
		&inv.PaymentAttempts,
		&inv.EscalatedAt,
		&inv.Metadata,
		&inv.CreatedAt,
		&inv.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvoiceNotFound
		}
		return nil, err
	}

	return &inv, nil
}

// listInvoices retrieves a paginated list of invoices.
func (s *Service) listInvoices(ctx context.Context, filter InvoiceFilter) ([]Invoice, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.BusinessID != nil {
		conditions = append(conditions, fmt.Sprintf("business_id = $%d", argIdx))
		args = append(args, *filter.BusinessID)
		argIdx++
	}

	if filter.SubscriptionID != nil {
		conditions = append(conditions, fmt.Sprintf("subscription_id = $%d", argIdx))
		args = append(args, *filter.SubscriptionID)
		argIdx++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}

	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIdx))
		args = append(args, *filter.FromDate)
		argIdx++
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIdx))
		args = append(args, *filter.ToDate)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM invoice " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, business_id, type, subscription_id, status,
			billing_period_start, billing_period_end, amount_due, amount_paid,
			amount_unpaid, url, currency, due_at, paid_at, last_payment_attempt_at,
			last_payment_at, payment_attempts, escalated_at, metadata,
			created_at, updated_at
		FROM invoice
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var invoices []Invoice
	for rows.Next() {
		var inv Invoice
		if err := rows.Scan(
			&inv.ID,
			&inv.BusinessID,
			&inv.Type,
			&inv.SubscriptionID,
			&inv.Status,
			&inv.BillingPeriodStart,
			&inv.BillingPeriodEnd,
			&inv.AmountDue,
			&inv.AmountPaid,
			&inv.AmountUnpaid,
			&inv.URL,
			&inv.Currency,
			&inv.DueAt,
			&inv.PaidAt,
			&inv.LastPaymentAttemptAt,
			&inv.LastPaymentAt,
			&inv.PaymentAttempts,
			&inv.EscalatedAt,
			&inv.Metadata,
			&inv.CreatedAt,
			&inv.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		invoices = append(invoices, inv)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return invoices, total, nil
}

// getPolygonArea retrieves the area of a polygon in square meters.
func (s *Service) getPolygonArea(ctx context.Context, polygonID string) (decimal.Decimal, error) {
	query := `SELECT area_square_meters FROM polygon WHERE id = $1 AND is_active = true`

	var area decimal.Decimal
	err := s.db.QueryRowContext(ctx, query, polygonID).Scan(&area)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return decimal.Zero, ErrPolygonNotFound
		}
		return decimal.Zero, err
	}

	return area, nil
}

// getBusinessCountry returns the country code (ISO 3166-1 alpha-2) for a business.
// Returns empty string if business not found.
func (s *Service) getBusinessCountry(ctx context.Context, businessID string) (string, error) {
	query := `SELECT country FROM business WHERE id = $1`
	var country string
	err := s.db.QueryRowContext(ctx, query, businessID).Scan(&country)
	if err != nil {
		return "", err
	}
	return country, nil
}

// checkActiveSubscription checks if a business already has an active subscription of the given type.
func (s *Service) checkActiveSubscription(ctx context.Context, businessID string, subType SubscriptionType) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM subscription
			WHERE business_id = $1 AND type = $2 AND status = 'active'
		)
	`

	var exists bool
	err := s.db.QueryRowContext(ctx, query, businessID, subType).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

// getDueForBilling retrieves active subscriptions where next_billing_date <= now.
func (s *Service) getDueForBilling(ctx context.Context, limit int) ([]Subscription, error) {
	query := `
		SELECT id, business_id, type, feature, polygon_id, pricing_tier_id,
			status, base_monthly_fee, billing_cycle, billing_cycle_start,
			expires_at, next_billing_date, last_billed_at, points_balance,
			points_converted_at, created_at, updated_at
		FROM subscription
		WHERE status = 'active'
			AND next_billing_date <= NOW()
		ORDER BY next_billing_date ASC
		LIMIT $1
		FOR UPDATE SKIP LOCKED
	`

	rows, err := s.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.scanSubscriptions(rows)
}

// getSubscriptionsDueInDays retrieves active subscriptions where next_billing_date is in N days.
func (s *Service) getSubscriptionsDueInDays(ctx context.Context, daysBeforeDue int, limit int) ([]Subscription, error) {
	query := `
		SELECT id, business_id, type, feature, polygon_id, pricing_tier_id,
			status, base_monthly_fee, billing_cycle, billing_cycle_start,
			expires_at, next_billing_date, last_billed_at, points_balance,
			points_converted_at, created_at, updated_at
		FROM subscription
		WHERE status = 'active'
			AND next_billing_date::date = (CURRENT_DATE + $1 * INTERVAL '1 day')::date
		ORDER BY next_billing_date ASC
		LIMIT $2
	`

	rows, err := s.db.QueryContext(ctx, query, daysBeforeDue, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.scanSubscriptions(rows)
}

// createInvoice creates a new invoice.
func (s *Service) createInvoice(ctx context.Context, params CreateInvoiceParams) (*Invoice, error) {
	invoiceID := idgen.New()

	query := `
		INSERT INTO invoice (
			id, business_id, type, subscription_id, status,
			billing_period_start, billing_period_end, amount_due, amount_paid,
			amount_unpaid, url, currency, due_at, metadata
		) VALUES (
			$1, $2, $3, $4, 'pending',
			$5, $6, $7, 0, $7,
			$8, $9, $10, COALESCE($11, '{}'::jsonb)
		)
		RETURNING id, business_id, type, subscription_id, status,
			billing_period_start, billing_period_end, amount_due, amount_paid,
			amount_unpaid, url, currency, due_at, paid_at, last_payment_attempt_at,
			last_payment_at, payment_attempts, escalated_at, metadata,
			created_at, updated_at
	`

	var inv Invoice
	err := s.db.QueryRowContext(ctx, query,
		invoiceID,
		params.BusinessID,
		params.Type,
		params.SubscriptionID,
		params.BillingPeriodStart,
		params.BillingPeriodEnd,
		params.AmountDue,
		params.URL,
		params.Currency,
		params.DueAt,
		params.Metadata,
	).Scan(
		&inv.ID,
		&inv.BusinessID,
		&inv.Type,
		&inv.SubscriptionID,
		&inv.Status,
		&inv.BillingPeriodStart,
		&inv.BillingPeriodEnd,
		&inv.AmountDue,
		&inv.AmountPaid,
		&inv.AmountUnpaid,
		&inv.URL,
		&inv.Currency,
		&inv.DueAt,
		&inv.PaidAt,
		&inv.LastPaymentAttemptAt,
		&inv.LastPaymentAt,
		&inv.PaymentAttempts,
		&inv.EscalatedAt,
		&inv.Metadata,
		&inv.CreatedAt,
		&inv.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &inv, nil
}

// updateInvoice updates an invoice.
func (s *Service) updateInvoice(ctx context.Context, id string, params UpdateInvoiceParams) (*Invoice, error) {
	var setClauses []string
	var args []any
	argIdx := 1

	if params.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *params.Status)
		argIdx++
	}

	if params.AmountPaid != nil {
		setClauses = append(setClauses, fmt.Sprintf("amount_paid = $%d", argIdx))
		args = append(args, *params.AmountPaid)
		argIdx++
		setClauses = append(setClauses, fmt.Sprintf("amount_unpaid = amount_due - $%d", argIdx-1))
	}

	if params.PaidAt != nil {
		setClauses = append(setClauses, fmt.Sprintf("paid_at = $%d", argIdx))
		args = append(args, *params.PaidAt)
		argIdx++
	}

	if params.LastPaymentAttemptAt != nil {
		setClauses = append(setClauses, fmt.Sprintf("last_payment_attempt_at = $%d", argIdx))
		args = append(args, *params.LastPaymentAttemptAt)
		argIdx++
		setClauses = append(setClauses, "payment_attempts = payment_attempts + 1")
	}

	if params.EscalatedAt != nil {
		setClauses = append(setClauses, fmt.Sprintf("escalated_at = $%d", argIdx))
		args = append(args, *params.EscalatedAt)
		argIdx++
	}

	if len(setClauses) == 0 {
		return s.getInvoice(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE invoice
		SET %s
		WHERE id = $%d
		RETURNING id, business_id, type, subscription_id, status,
			billing_period_start, billing_period_end, amount_due, amount_paid,
			amount_unpaid, url, currency, due_at, paid_at, last_payment_attempt_at,
			last_payment_at, payment_attempts, escalated_at, metadata,
			created_at, updated_at
	`, strings.Join(setClauses, ", "), argIdx)

	var inv Invoice
	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&inv.ID,
		&inv.BusinessID,
		&inv.Type,
		&inv.SubscriptionID,
		&inv.Status,
		&inv.BillingPeriodStart,
		&inv.BillingPeriodEnd,
		&inv.AmountDue,
		&inv.AmountPaid,
		&inv.AmountUnpaid,
		&inv.URL,
		&inv.Currency,
		&inv.DueAt,
		&inv.PaidAt,
		&inv.LastPaymentAttemptAt,
		&inv.LastPaymentAt,
		&inv.PaymentAttempts,
		&inv.EscalatedAt,
		&inv.Metadata,
		&inv.CreatedAt,
		&inv.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvoiceNotFound
		}
		return nil, err
	}

	return &inv, nil
}

// updateBillingDates updates subscription billing dates.
func (s *Service) updateBillingDates(ctx context.Context, id string, lastBilledAt time.Time, expiresAt, nextBillingDate time.Time) error {
	query := `
		UPDATE subscription
		SET last_billed_at = $2,
			expires_at = $3,
			next_billing_date = $4,
			billing_cycle_start = $3,
			updated_at = NOW()
		WHERE id = $1
	`

	result, err := s.db.ExecContext(ctx, query, id, lastBilledAt, expiresAt, nextBillingDate)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrSubscriptionNotFound
	}

	return nil
}

// getOverdueInvoices retrieves pending invoices that are overdue by N days.
func (s *Service) getOverdueInvoices(ctx context.Context, daysOverdue int, limit int) ([]Invoice, error) {
	query := `
		SELECT id, business_id, type, subscription_id, status,
			billing_period_start, billing_period_end, amount_due, amount_paid,
			amount_unpaid, url, currency, due_at, paid_at, last_payment_attempt_at,
			last_payment_at, payment_attempts, escalated_at, metadata,
			created_at, updated_at
		FROM invoice
		WHERE status IN ('pending', 'partially_paid')
			AND due_at < NOW() - $1 * INTERVAL '1 day'
			AND escalated_at IS NULL
		ORDER BY due_at ASC
		LIMIT $2
	`

	rows, err := s.db.QueryContext(ctx, query, daysOverdue, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invoices []Invoice
	for rows.Next() {
		var inv Invoice
		if err := rows.Scan(
			&inv.ID,
			&inv.BusinessID,
			&inv.Type,
			&inv.SubscriptionID,
			&inv.Status,
			&inv.BillingPeriodStart,
			&inv.BillingPeriodEnd,
			&inv.AmountDue,
			&inv.AmountPaid,
			&inv.AmountUnpaid,
			&inv.URL,
			&inv.Currency,
			&inv.DueAt,
			&inv.PaidAt,
			&inv.LastPaymentAttemptAt,
			&inv.LastPaymentAt,
			&inv.PaymentAttempts,
			&inv.EscalatedAt,
			&inv.Metadata,
			&inv.CreatedAt,
			&inv.UpdatedAt,
		); err != nil {
			return nil, err
		}
		invoices = append(invoices, inv)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return invoices, nil
}

// scanSubscriptions is a helper to scan subscription rows.
func (s *Service) scanSubscriptions(rows *sql.Rows) ([]Subscription, error) {
	var subscriptions []Subscription
	for rows.Next() {
		var sub Subscription
		if err := rows.Scan(
			&sub.ID,
			&sub.BusinessID,
			&sub.Type,
			&sub.Feature,
			&sub.PolygonID,
			&sub.PricingTierID,
			&sub.Status,
			&sub.BaseMonthlyFee,
			&sub.BillingCycle,
			&sub.BillingCycleStart,
			&sub.ExpiresAt,
			&sub.NextBillingDate,
			&sub.LastBilledAt,
			&sub.PointsBalance,
			&sub.PointsConvertedAt,
			&sub.CreatedAt,
			&sub.UpdatedAt,
		); err != nil {
			return nil, err
		}
		subscriptions = append(subscriptions, sub)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return subscriptions, nil
}
