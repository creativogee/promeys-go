package ledger

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides General Ledger functionality.
// GL is read-only from the application perspective - updates happen via triggers.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new ledger service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// ListGL lists General Ledger entries with optional filtering.
func (s *Service) ListGL(ctx context.Context, filter GLFilter) ([]GeneralLedgerEntry, int64, error) {
	entries, total, err := s.listGL(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list GL: %w", err)
	}
	return entries, total, nil
}

// GetGLByAccountCode retrieves a GL entry by account code.
func (s *Service) GetGLByAccountCode(ctx context.Context, accountCode string) (*GeneralLedgerEntry, error) {
	entry, err := s.getGLByAccountCode(ctx, accountCode, "NGN") // Default currency
	if err != nil {
		return nil, fmt.Errorf("get GL by account code: %w", err)
	}
	return entry, nil
}

// GetGLByAccountCodeAndCurrency retrieves a GL entry by account code and currency.
func (s *Service) GetGLByAccountCodeAndCurrency(ctx context.Context, accountCode, currency string) (*GeneralLedgerEntry, error) {
	entry, err := s.getGLByAccountCode(ctx, accountCode, currency)
	if err != nil {
		return nil, fmt.Errorf("get GL by account code and currency: %w", err)
	}
	return entry, nil
}

// GetTrialBalance generates a trial balance report.
func (s *Service) GetTrialBalance(ctx context.Context, currency string) (*TrialBalance, error) {
	if currency == "" {
		currency = "NGN"
	}

	tb, err := s.getTrialBalance(ctx, currency)
	if err != nil {
		return nil, fmt.Errorf("get trial balance: %w", err)
	}

	s.logger.Info("trial balance generated",
		zap.String("currency", currency),
		zap.Bool("is_balanced", tb.IsBalanced),
	)

	return tb, nil
}

// GetBalanceSheet generates a balance sheet report.
func (s *Service) GetBalanceSheet(ctx context.Context, currency string) (*BalanceSheet, error) {
	if currency == "" {
		currency = "NGN"
	}

	bs, err := s.getBalanceSheet(ctx, currency)
	if err != nil {
		return nil, fmt.Errorf("get balance sheet: %w", err)
	}

	s.logger.Info("balance sheet generated",
		zap.String("currency", currency),
		zap.Bool("is_balanced", bs.IsBalanced),
	)

	return bs, nil
}

// GetIncomeStatement generates an income statement report.
func (s *Service) GetIncomeStatement(ctx context.Context, currency string, periodStart, periodEnd time.Time) (*IncomeStatement, error) {
	if currency == "" {
		currency = "NGN"
	}

	is, err := s.getIncomeStatement(ctx, currency, periodStart, periodEnd)
	if err != nil {
		return nil, fmt.Errorf("get income statement: %w", err)
	}

	s.logger.Info("income statement generated",
		zap.String("currency", currency),
		zap.Time("period_start", periodStart),
		zap.Time("period_end", periodEnd),
	)

	return is, nil
}
