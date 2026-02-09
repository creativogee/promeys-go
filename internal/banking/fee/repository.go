package fee

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/shopspring/decimal"
)

// getActiveFeeConfig returns the active fee config for the given type, country, currency.
// Uses the get_active_fee_config() DB function (fee_config table in operations migration).
func (s *Service) getActiveFeeConfig(ctx context.Context, feeType, country, currency string) (*activeFeeConfig, error) {
	query := `
		SELECT id, fee_type, fee_name, calculation_method,
			static_amount, percentage_rate, minimum_fee, maximum_fee,
			formula_expression, tier_config
		FROM get_active_fee_config($1, $2, $3)
	`

	var cfg activeFeeConfig
	err := s.db.QueryRowContext(ctx, query, feeType, country, currency).Scan(
		&cfg.ID,
		&cfg.FeeType,
		&cfg.FeeName,
		&cfg.CalculationMethod,
		&cfg.StaticAmount,
		&cfg.PercentageRate,
		&cfg.MinimumFee,
		&cfg.MaximumFee,
		&cfg.FormulaExpression,
		&cfg.TierConfig,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNoActiveFeeConfig
		}
		return nil, err
	}
	return &cfg, nil
}

// computeFee calculates the fee amount from config and amount.
func (s *Service) computeFee(cfg *activeFeeConfig, amount decimal.Decimal) (decimal.Decimal, error) {
	var fee decimal.Decimal

	switch cfg.CalculationMethod {
	case CalculationMethodStatic:
		if cfg.StaticAmount != nil {
			fee = *cfg.StaticAmount
		}

	case CalculationMethodPercentage:
		if cfg.PercentageRate != nil {
			fee = amount.Mul(*cfg.PercentageRate)
		}

	case CalculationMethodTiered:
		var err error
		fee, err = s.computeTieredFee(cfg.TierConfig, amount)
		if err != nil {
			return decimal.Zero, err
		}

	case CalculationMethodFormula:
		if cfg.StaticAmount != nil {
			fee = *cfg.StaticAmount
		}

	default:
		return decimal.Zero, ErrInvalidCalculationMethod
	}

	if cfg.MinimumFee != nil && fee.LessThan(*cfg.MinimumFee) {
		fee = *cfg.MinimumFee
	}
	if cfg.MaximumFee != nil && fee.GreaterThan(*cfg.MaximumFee) {
		fee = *cfg.MaximumFee
	}
	return fee, nil
}

func (s *Service) computeTieredFee(tierConfigJSON *json.RawMessage, amount decimal.Decimal) (decimal.Decimal, error) {
	if tierConfigJSON == nil || len(*tierConfigJSON) == 0 {
		return decimal.Zero, nil
	}
	var tc TierConfiguration
	if err := json.Unmarshal(*tierConfigJSON, &tc); err != nil {
		return decimal.Zero, fmt.Errorf("unmarshal tier config: %w", err)
	}
	for _, tier := range tc.Tiers {
		withinMax := tier.MaxAmount == nil || amount.LessThanOrEqual(*tier.MaxAmount)
		if amount.GreaterThanOrEqual(tier.MinAmount) && withinMax {
			switch tier.FeeType {
			case "static":
				return tier.FeeAmount, nil
			case "percentage":
				return amount.Mul(tier.PercentageRate), nil
			}
		}
	}
	return decimal.Zero, nil
}
