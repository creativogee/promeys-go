package exchange

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides exchange rate functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new exchange rate service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// Create creates a new exchange rate.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Rate, error) {
	// Validate rate is positive
	if params.Rate.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidRate
	}

	rate, err := s.create(ctx, params)
	if err != nil {
		if errors.Is(err, ErrDuplicateRate) {
			return s.getRate(ctx, params.Country, params.BaseCurrency, params.TargetCurrency, params.RateDate)
		}
		return nil, fmt.Errorf("create exchange rate: %w", err)
	}

	s.logger.Info("exchange rate created",
		zap.Int64("id", rate.ID),
		zap.String("country", rate.Country),
		zap.String("base_currency", rate.BaseCurrency),
		zap.String("target_currency", rate.TargetCurrency),
		zap.String("rate", rate.Rate.String()),
	)

	return rate, nil
}

// GetByID retrieves an exchange rate by ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*Rate, error) {
	rate, err := s.getByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get exchange rate: %w", err)
	}
	return rate, nil
}

// GetRate retrieves an exchange rate for a specific country, currency pair, and date.
// Uses the database function get_exchange_rate() for efficient lookup.
func (s *Service) GetRate(ctx context.Context, country, baseCurrency, targetCurrency string, date time.Time) (*Rate, error) {
	rate, err := s.getRate(ctx, country, baseCurrency, targetCurrency, date)
	if err != nil {
		return nil, fmt.Errorf("get exchange rate: %w", err)
	}
	return rate, nil
}

// GetLatestRate retrieves the most recent exchange rate for a country and currency pair.
// Uses the database function get_latest_exchange_rate() for efficient lookup.
func (s *Service) GetLatestRate(ctx context.Context, country, baseCurrency, targetCurrency string) (*Rate, error) {
	rate, err := s.getLatestRate(ctx, country, baseCurrency, targetCurrency)
	if err != nil {
		return nil, fmt.Errorf("get latest exchange rate: %w", err)
	}
	return rate, nil
}

// List lists exchange rates with optional filtering.
func (s *Service) List(ctx context.Context, filter Filter) ([]Rate, int64, error) {
	rates, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list exchange rates: %w", err)
	}
	return rates, total, nil
}

// Update updates an exchange rate.
func (s *Service) Update(ctx context.Context, id int64, params UpdateParams) (*Rate, error) {
	// Validate rate if provided
	if params.Rate != nil && params.Rate.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidRate
	}

	// Verify rate exists
	_, err := s.getByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("update exchange rate: %w", err)
	}

	rate, err := s.update(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update exchange rate: %w", err)
	}

	s.logger.Info("exchange rate updated",
		zap.Int64("id", rate.ID),
		zap.String("rate", rate.Rate.String()),
	)

	return rate, nil
}

// Delete deletes an exchange rate.
func (s *Service) Delete(ctx context.Context, id int64) error {
	// Verify rate exists
	_, err := s.getByID(ctx, id)
	if err != nil {
		return fmt.Errorf("delete exchange rate: %w", err)
	}

	if err := s.delete(ctx, id); err != nil {
		return fmt.Errorf("delete exchange rate: %w", err)
	}

	s.logger.Info("exchange rate deleted", zap.Int64("id", id))

	return nil
}

// Convert converts an amount from base to target currency.
func (s *Service) Convert(ctx context.Context, country, baseCurrency, targetCurrency string, amount decimal.Decimal) (decimal.Decimal, error) {
	// If same currency, return the amount
	if baseCurrency == targetCurrency {
		return amount, nil
	}

	rate, err := s.GetLatestRate(ctx, country, baseCurrency, targetCurrency)
	if err != nil {
		return decimal.Zero, fmt.Errorf("convert currency: %w", err)
	}

	return amount.Mul(rate.Rate), nil
}
