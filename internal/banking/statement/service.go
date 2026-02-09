package statement

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/banking/notifytemplate"
	"github.com/promeys/promeys-go/internal/operations/notification"
	"github.com/promeys/promeys-go/internal/platform/kafka"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides statement management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new statement service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// Generate generates a new account statement for the specified period.
func (s *Service) Generate(ctx context.Context, params GenerateParams) (*StatementDetail, error) {
	// Validate date range
	if params.PeriodEnd.Before(params.PeriodStart) {
		return nil, ErrInvalidDateRange
	}

	// Cannot generate statement for future dates (allow 1 day tolerance)
	tomorrow := time.Now().AddDate(0, 0, 1)
	if params.PeriodEnd.After(tomorrow) {
		return nil, ErrFutureDateRange
	}

	// Set default format
	if params.Format == "" {
		params.Format = StatementFormatPDF
	}

	// Normalize date range to start and end of day
	periodStart := time.Date(params.PeriodStart.Year(), params.PeriodStart.Month(), params.PeriodStart.Day(), 0, 0, 0, 0, params.PeriodStart.Location())
	periodEnd := time.Date(params.PeriodEnd.Year(), params.PeriodEnd.Month(), params.PeriodEnd.Day(), 23, 59, 59, 999999999, params.PeriodEnd.Location())
	params.PeriodStart = periodStart
	params.PeriodEnd = periodEnd

	var detail *StatementDetail
	var err error

	switch params.OwnerType {
	case OwnerTypeCustomer:
		detail, err = s.generateCustomerStatement(ctx, params)
	case OwnerTypeBusiness:
		detail, err = s.generateBusinessStatement(ctx, params)
	default:
		return nil, ErrInvalidOwnerType
	}

	if err != nil {
		return nil, fmt.Errorf("generate statement: %w", err)
	}

	s.logger.Info("statement generated",
		zap.String("reference", detail.Statement.Reference),
		zap.String("owner_id", params.OwnerID),
		zap.String("owner_type", string(params.OwnerType)),
		zap.String("currency", params.Currency),
		zap.Time("period_start", params.PeriodStart),
		zap.Time("period_end", params.PeriodEnd),
		zap.Int("transaction_count", detail.Statement.TransactionCount),
	)

	return detail, nil
}

// GetStatement retrieves a statement by ID.
func (s *Service) GetStatement(ctx context.Context, id int64, ownerType OwnerType) (*Statement, error) {
	stmt, err := s.getStatementByID(ctx, id, ownerType)
	if err != nil {
		return nil, fmt.Errorf("get statement: %w", err)
	}
	return stmt, nil
}

// GetStatementByReference retrieves a statement by its reference.
func (s *Service) GetStatementByReference(ctx context.Context, reference string) (*Statement, error) {
	stmt, err := s.getStatementByReference(ctx, reference)
	if err != nil {
		return nil, fmt.Errorf("get statement by reference: %w", err)
	}
	return stmt, nil
}

// ListStatements lists statements with filters.
func (s *Service) ListStatements(ctx context.Context, filter Filter) ([]Statement, int64, error) {
	statements, total, err := s.listStatements(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list statements: %w", err)
	}
	return statements, total, nil
}

// ListCustomerStatements lists statements for a customer.
func (s *Service) ListCustomerStatements(ctx context.Context, customerID string, filter Filter) ([]Statement, int64, error) {
	filter.OwnerID = &customerID
	ownerType := OwnerTypeCustomer
	filter.OwnerType = &ownerType

	statements, total, err := s.listStatements(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list customer statements: %w", err)
	}
	return statements, total, nil
}

// ListBusinessStatements lists statements for a business.
func (s *Service) ListBusinessStatements(ctx context.Context, businessID string, filter Filter) ([]Statement, int64, error) {
	filter.OwnerID = &businessID
	ownerType := OwnerTypeBusiness
	filter.OwnerType = &ownerType

	statements, total, err := s.listStatements(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list business statements: %w", err)
	}
	return statements, total, nil
}

// GetStatementLines retrieves the transaction lines for a statement.
// This regenerates the lines from the ledger based on the statement period.
func (s *Service) GetStatementLines(ctx context.Context, statementID int64, ownerType OwnerType) ([]StatementLine, error) {
	// Get the statement first
	stmt, err := s.getStatementByID(ctx, statementID, ownerType)
	if err != nil {
		return nil, fmt.Errorf("get statement: %w", err)
	}

	// Get lines from ledger
	lines, err := s.getStatementLinesFromLedger(ctx, stmt)
	if err != nil {
		return nil, fmt.Errorf("get statement lines: %w", err)
	}

	return lines, nil
}

// GetStatementDetail retrieves a statement with its lines.
func (s *Service) GetStatementDetail(ctx context.Context, statementID int64, ownerType OwnerType) (*StatementDetail, error) {
	stmt, err := s.getStatementByID(ctx, statementID, ownerType)
	if err != nil {
		return nil, fmt.Errorf("get statement: %w", err)
	}

	lines, err := s.getStatementLinesFromLedger(ctx, stmt)
	if err != nil {
		return nil, fmt.Errorf("get statement lines: %w", err)
	}

	return &StatementDetail{
		Statement: stmt,
		Lines:     lines,
	}, nil
}

// UpdateStatementStatus updates the status of a statement.
// Used by background workers after PDF generation.
func (s *Service) UpdateStatementStatus(ctx context.Context, id int64, ownerType OwnerType, status StatementStatus, fileURL *string) error {
	err := s.updateStatementStatus(ctx, id, ownerType, status, fileURL)
	if err != nil {
		return fmt.Errorf("update statement status: %w", err)
	}

	s.logger.Info("statement status updated",
		zap.Int64("id", id),
		zap.String("status", string(status)),
	)

	return nil
}

// RecipientEmail returns the primary email for the statement owner (customer or business).
func (s *Service) RecipientEmail(ctx context.Context, ownerID string, ownerType OwnerType) (string, error) {
	switch ownerType {
	case OwnerTypeBusiness:
		var email string
		err := s.db.QueryRowContext(ctx, `SELECT email FROM business WHERE id = $1`, ownerID).Scan(&email)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return "", fmt.Errorf("business not found")
			}
			return "", err
		}
		return email, nil
	default:
		var ns sql.NullString
		err := s.db.QueryRowContext(ctx, `SELECT email FROM customer WHERE id = $1`, ownerID).Scan(&ns)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return "", fmt.Errorf("customer not found")
			}
			return "", err
		}
		if !ns.Valid || ns.String == "" {
			return "", nil
		}
		return ns.String, nil
	}
}

// EnqueueStatementDocumentJob appends a document pipeline job to the transactional outbox (topic=document).
// The worker renders the statement HTML template to PDF, then enqueues an email on the notification topic.
func (s *Service) EnqueueStatementDocumentJob(ctx context.Context, ob notification.OutboxAppender, detail *StatementDetail, recipientEmail string) error {
	if ob == nil || detail == nil || detail.Statement == nil {
		return nil
	}
	if recipientEmail == "" {
		return nil
	}

	stmt := detail.Statement
	country := stmt.Country
	if country == "" {
		country = "NG"
	}

	var meta struct {
		AccountName   string `json:"account_name"`
		AccountNumber string `json:"account_number"`
	}
	_ = json.Unmarshal(stmt.Metadata, &meta)

	periodStart := stmt.PeriodStart.Format("Jan 2, 2006")
	periodEnd := stmt.PeriodEnd.Format("Jan 2, 2006")
	generatedDate := time.Now().Format("Jan 2, 2006")

	totalMovement := stmt.TotalCredits.Add(stmt.TotalDebits)

	lineToRow := func(line StatementLine) map[string]interface{} {
		isDebit := line.CreditAmount.GreaterThan(decimal.Zero)
		var amt decimal.Decimal
		if isDebit {
			amt = line.CreditAmount
		} else {
			amt = line.DebitAmount
		}
		return map[string]interface{}{
			"transaction_type": line.TransactionType,
			"narration":        line.Description,
			"initiated_at":     line.TransactionDate.Format("Jan 2, 3:04 PM"),
			"is_debit":         isDebit,
			"from_to":          "",
			"total_amount":     notifytemplate.AmountDisplay(amt, stmt.Currency),
			"balance_after":    notifytemplate.AmountDisplay(line.RunningBalance, stmt.Currency),
		}
	}

	txRows := make([]map[string]interface{}, 0, len(detail.Lines))
	for _, line := range detail.Lines {
		txRows = append(txRows, lineToRow(line))
	}

	merged := map[string]interface{}{
		"reference":       stmt.Reference,
		"period_start":    periodStart,
		"period_end":      periodEnd,
		"account_name":    meta.AccountName,
		"account_number":  meta.AccountNumber,
		"currency":        stmt.Currency,
		"country":         country,
		"recipient_email": recipientEmail,
		"recipient_id":    stmt.OwnerID,
		"recipient_type":  string(stmt.OwnerType),
		"opening_balance": notifytemplate.AmountDisplay(stmt.OpeningBalance, stmt.Currency),
		"closing_balance": notifytemplate.AmountDisplay(stmt.ClosingBalance, stmt.Currency),
		"total_movement":  notifytemplate.AmountDisplay(totalMovement, stmt.Currency),
		"generated_date":  generatedDate,
		"requested_by":    "",
		"transactions":    txRows,
	}
	if stmt.RequestedBy != nil {
		merged["requested_by"] = *stmt.RequestedBy
	}

	payload := DocumentTopicPayload{
		Document: DocumentJobDocument{
			TemplateName: "statement",
			TemplateType: "document",
			ContentType:  "application/pdf",
			Country:      country,
			Name:         fmt.Sprintf("bank-statement-%s.pdf", stmt.Reference),
		},
		Notification: &DocumentJobNotification{
			TemplateName: "statement_generated",
			TemplateType: "email",
			Country:      country,
		},
		Metadata: merged,
	}

	return ob.Append(ctx, nil, kafka.TopicDocument, "statement", stmt.Reference, payload, nil)
}
