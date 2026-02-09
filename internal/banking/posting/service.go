package posting

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Customer and business ledger account prefixes
var (
	customerLedgerAccountPrefixes = []string{"2.01.001"}
	businessLedgerAccountPrefixes = []string{"2.01.002"}
)

// Service provides posting rule functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new posting service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// GetRule retrieves a posting rule by ID.
func (s *Service) GetRule(ctx context.Context, id int64) (*Rule, error) {
	rule, err := s.getRule(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get posting rule: %w", err)
	}
	return rule, nil
}

// GetActiveRule retrieves an active posting rule by transaction type.
func (s *Service) GetActiveRule(ctx context.Context, transactionType string) (*Rule, error) {
	rule, err := s.getActiveRule(ctx, transactionType)
	if err != nil {
		return nil, fmt.Errorf("get active posting rule: %w", err)
	}
	return rule, nil
}

// ListRules lists posting rules with optional filtering.
func (s *Service) ListRules(ctx context.Context, filter Filter) ([]Rule, int64, error) {
	rules, total, err := s.listRules(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list posting rules: %w", err)
	}
	return rules, total, nil
}

// CreateRule creates a new posting rule.
func (s *Service) CreateRule(ctx context.Context, params CreateParams) (*Rule, error) {
	rule, err := s.createRule(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create posting rule: %w", err)
	}

	s.logger.Info("posting rule created",
		zap.Int64("id", rule.ID),
		zap.String("name", rule.Name),
		zap.String("transaction_type", rule.TransactionType),
	)

	return rule, nil
}

// UpdateRule updates an existing posting rule.
func (s *Service) UpdateRule(ctx context.Context, id int64, params UpdateParams) (*Rule, error) {
	rule, err := s.updateRule(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update posting rule: %w", err)
	}

	s.logger.Info("posting rule updated",
		zap.Int64("id", rule.ID),
		zap.String("name", rule.Name),
		zap.Int("version", rule.Version),
	)

	return rule, nil
}

// BuildEntryLines builds posting entry lines from a rule and context.
// This evaluates templates and resolves all values.
func (s *Service) BuildEntryLines(rule *Rule, ctx Context) ([]EntryLine, error) {
	if len(rule.Config.Lines) == 0 {
		return []EntryLine{}, nil
	}

	var result []EntryLine
	lineNumber := 1

	for _, lineConfig := range rule.Config.Lines {
		if lineConfig.Condition != "" {
			condResult := s.evaluateTemplate(lineConfig.Condition, ctx)
			if !s.isTruthy(condResult) {
				continue
			}
		}

		debitAmount := s.evaluateAmount(lineConfig.DebitAmount, ctx)
		creditAmount := s.evaluateAmount(lineConfig.CreditAmount, ctx)

		// Drop zero/zero lines so the DB-level chk_jel_one_side_only constraint isn't
		// tripped when an amount template evaluates to zero (e.g. fee_amount = 0). This
		// also masks misfires where a condition is missing but the amount template
		// resolves to zero — those lines simply do not contribute to the posting.
		if debitAmount.IsZero() && creditAmount.IsZero() {
			continue
		}

		// Build entry line
		line := EntryLine{
			LineNumber:    lineNumber,
			AccountCode:   lineConfig.AccountCode,
			DebitAmount:   debitAmount,
			CreditAmount:  creditAmount,
			Detach:        lineConfig.Detach,
			SatelliteType: lineConfig.SatelliteType,
		}

		// Resolve customer/business ID
		if lineConfig.CustomerID != "" {
			customerID := s.evaluateString(lineConfig.CustomerID, ctx)
			if customerID != "" {
				line.CustomerID = &customerID
			}
		}
		if lineConfig.BusinessID != "" {
			businessID := s.evaluateString(lineConfig.BusinessID, ctx)
			if businessID != "" {
				line.BusinessID = &businessID
			}
		}

		// Resolve ledger targets
		line.LedgerTargets = s.resolveLedgerTargets(lineConfig.LedgerTargets, lineConfig.AccountCode)

		// Resolve narration
		if lineConfig.LineNarration != "" {
			narration := s.evaluateString(lineConfig.LineNarration, ctx)
			if narration != "" {
				line.LineNarration = &narration
			}
		}

		// Set currency
		if ctx.Currency != "" {
			line.Currency = &ctx.Currency
		}

		// Copy metadata if present
		if ctx.Metadata != nil {
			line.Metadata = ctx.Metadata
		}

		result = append(result, line)
		lineNumber++
	}

	return result, nil
}

// evaluateTemplate evaluates a template string against context.
func (s *Service) evaluateTemplate(template string, ctx Context) any {
	if template == "" {
		return nil
	}

	// Check for template syntax: {{ expression }}
	re := regexp.MustCompile(`^\{\{\s*(.+?)\s*\}\}$`)
	match := re.FindStringSubmatch(template)
	if match == nil {
		// Not a template, return literal
		return template
	}

	expression := strings.TrimSpace(match[1])

	// Handle fallback operator: {{ expr || 'default' }}
	if strings.Contains(expression, "||") {
		parts := strings.SplitN(expression, "||", 2)
		primaryExpr := strings.TrimSpace(parts[0])
		fallbackExpr := strings.TrimSpace(parts[1])

		primaryValue := s.evaluateExpression(primaryExpr, ctx)
		if !s.isTruthy(primaryValue) {
			return s.evaluateExpression(fallbackExpr, ctx)
		}
		return primaryValue
	}

	return s.evaluateExpression(expression, ctx)
}

// evaluateExpression evaluates a simple expression against context.
func (s *Service) evaluateExpression(expr string, ctx Context) any {
	expr = strings.TrimSpace(expr)

	// Handle string literals
	if (strings.HasPrefix(expr, `"`) && strings.HasSuffix(expr, `"`)) ||
		(strings.HasPrefix(expr, `'`) && strings.HasSuffix(expr, `'`)) {
		return expr[1 : len(expr)-1]
	}

	// Handle numeric literals
	if num, err := strconv.ParseFloat(expr, 64); err == nil {
		return num
	}

	// Handle boolean literals
	if expr == "true" {
		return true
	}
	if expr == "false" {
		return false
	}

	// Handle null
	if expr == "null" || expr == "nil" {
		return nil
	}

	// Handle logical AND before comparisons (lower precedence — split here first)
	if strings.Contains(expr, "&&") {
		parts := strings.SplitN(expr, "&&", 2)
		left := s.evaluateExpression(strings.TrimSpace(parts[0]), ctx)
		if !s.isTruthy(left) {
			return false
		}
		return s.isTruthy(s.evaluateExpression(strings.TrimSpace(parts[1]), ctx))
	}

	// Handle comparison expressions (>= and <= before > and <)
	if strings.Contains(expr, ">=") {
		parts := strings.SplitN(expr, ">=", 2)
		left := s.toDecimal(s.evaluateExpression(strings.TrimSpace(parts[0]), ctx))
		right := s.toDecimal(s.evaluateExpression(strings.TrimSpace(parts[1]), ctx))
		return left.GreaterThanOrEqual(right)
	}
	if strings.Contains(expr, "<=") {
		parts := strings.SplitN(expr, "<=", 2)
		left := s.toDecimal(s.evaluateExpression(strings.TrimSpace(parts[0]), ctx))
		right := s.toDecimal(s.evaluateExpression(strings.TrimSpace(parts[1]), ctx))
		return left.LessThanOrEqual(right)
	}
	if strings.Contains(expr, "!=") {
		parts := strings.SplitN(expr, "!=", 2)
		left := s.evaluateExpression(strings.TrimSpace(parts[0]), ctx)
		right := s.evaluateExpression(strings.TrimSpace(parts[1]), ctx)
		return !s.isEqual(left, right)
	}
	if strings.Contains(expr, "==") {
		parts := strings.SplitN(expr, "==", 2)
		left := s.evaluateExpression(strings.TrimSpace(parts[0]), ctx)
		right := s.evaluateExpression(strings.TrimSpace(parts[1]), ctx)
		return s.isEqual(left, right)
	}
	if strings.Contains(expr, ">") {
		parts := strings.SplitN(expr, ">", 2)
		left := s.toDecimal(s.evaluateExpression(strings.TrimSpace(parts[0]), ctx))
		right := s.toDecimal(s.evaluateExpression(strings.TrimSpace(parts[1]), ctx))
		return left.GreaterThan(right)
	}
	if strings.Contains(expr, "<") {
		parts := strings.SplitN(expr, "<", 2)
		left := s.toDecimal(s.evaluateExpression(strings.TrimSpace(parts[0]), ctx))
		right := s.toDecimal(s.evaluateExpression(strings.TrimSpace(parts[1]), ctx))
		return left.LessThan(right)
	}

	// Handle context variable lookup
	return s.lookupContextValue(expr, ctx)
}

// lookupContextValue looks up a value from context by name.
func (s *Service) lookupContextValue(name string, ctx Context) any {
	switch name {
	case "amount":
		return ctx.Amount
	case "fee_amount":
		return ctx.FeeAmount
	case "recipient_fee_amount":
		return ctx.RecipientFeeAmount
	case "customer_id":
		if ctx.CustomerID != nil {
			return *ctx.CustomerID
		}
		return nil
	case "business_id":
		if ctx.BusinessID != nil {
			return *ctx.BusinessID
		}
		return nil
	case "recipient_id":
		if ctx.RecipientID != nil {
			return *ctx.RecipientID
		}
		return nil
	case "sponsor_reference":
		if ctx.SponsorReference != nil {
			return *ctx.SponsorReference
		}
		return nil
	case "narration":
		if ctx.Narration != nil {
			return *ctx.Narration
		}
		return nil
	case "currency":
		return ctx.Currency
	case "country":
		return ctx.Country
	case "pocket_id":
		if ctx.PocketID != nil {
			return *ctx.PocketID
		}
		return nil
	default:
		// Check metadata
		if ctx.Metadata != nil {
			if val, ok := ctx.Metadata[name]; ok {
				return val
			}
		}
		return nil
	}
}

// evaluateAmount evaluates an amount template and returns a decimal.
func (s *Service) evaluateAmount(template string, ctx Context) decimal.Decimal {
	if template == "" {
		return decimal.Zero
	}

	result := s.evaluateTemplate(template, ctx)
	return s.toDecimal(result)
}

// evaluateString evaluates a string template and returns a string.
func (s *Service) evaluateString(template string, ctx Context) string {
	if template == "" {
		return ""
	}

	result := s.evaluateTemplate(template, ctx)
	if result == nil {
		return ""
	}

	switch v := result.(type) {
	case string:
		return v
	case *string:
		if v != nil {
			return *v
		}
		return ""
	case decimal.Decimal:
		return v.String()
	default:
		return fmt.Sprintf("%v", v)
	}
}

// toDecimal converts a value to decimal.
func (s *Service) toDecimal(val any) decimal.Decimal {
	if val == nil {
		return decimal.Zero
	}

	switch v := val.(type) {
	case decimal.Decimal:
		return v
	case float64:
		return decimal.NewFromFloat(v)
	case int64:
		return decimal.NewFromInt(v)
	case int:
		return decimal.NewFromInt(int64(v))
	case string:
		d, _ := decimal.NewFromString(v)
		return d
	default:
		return decimal.Zero
	}
}

// isTruthy checks if a value is truthy.
func (s *Service) isTruthy(val any) bool {
	if val == nil {
		return false
	}

	switch v := val.(type) {
	case bool:
		return v
	case string:
		return v != ""
	case int, int64:
		return v != 0
	case float64:
		return v != 0
	case decimal.Decimal:
		return !v.IsZero()
	default:
		return true
	}
}

// isEqual checks if two values are equal.
func (s *Service) isEqual(a, b any) bool {
	// Handle nil comparisons
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	// Compare as strings for simplicity
	return fmt.Sprintf("%v", a) == fmt.Sprintf("%v", b)
}

// resolveLedgerTargets resolves ledger targets based on explicit config or account code inference.
func (s *Service) resolveLedgerTargets(targets []string, accountCode string) []string {
	if len(targets) > 0 {
		return targets
	}

	// Infer ledger targets from account code
	var inferred []string

	for _, prefix := range customerLedgerAccountPrefixes {
		if strings.HasPrefix(accountCode, prefix) {
			inferred = append(inferred, "customer_wallet")
			break
		}
	}

	for _, prefix := range businessLedgerAccountPrefixes {
		if strings.HasPrefix(accountCode, prefix) {
			inferred = append(inferred, "business_wallet")
			break
		}
	}

	return inferred
}
