package fee

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/promeys/promeys-go/internal/platform/redis"
)

const (
	feeCachePrefix = "fee_config"
	feeCacheTTL    = 1 * time.Hour
)

// Service provides fee config CRUD and fee calculation for banking.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
	cache  *redis.Cache
}

// NewService creates a new banking fee service. redisClient may be nil (no cache).
func NewService(db *postgres.DB, logger *zap.Logger, redisClient *redis.Client) *Service {
	var cache *redis.Cache
	if redisClient != nil {
		cache = redis.NewCache(redisClient, feeCachePrefix)
	}
	return &Service{db: db, logger: logger, cache: cache}
}

// CalculateTransferFees computes sender and recipient fees for a wallet transfer
// using the active fee configs (customer_outbound_transfer, business_outbound_transfer,
// business_inbound_transfer). Missing config returns zero for that fee.
func (s *Service) CalculateTransferFees(ctx context.Context, amount decimal.Decimal, senderIsCustomer, senderIsBusiness, recipientIsCustomer, recipientIsBusiness bool, country, currency string) (*TransferFees, error) {
	out := &TransferFees{}

	if senderIsCustomer {
		cfg, err := s.getActiveFeeConfig(ctx, string(FeeTypeCustomerOutboundTransfer), country, currency)
		if err == nil {
			out.SenderCustomerFeeAmount, err = s.computeFee(cfg, amount)
			if err != nil {
				return nil, fmt.Errorf("customer outbound transfer fee: %w", err)
			}
		} else if err != ErrNoActiveFeeConfig {
			return nil, fmt.Errorf("get customer outbound fee config: %w", err)
		}
	}

	if senderIsBusiness {
		cfg, err := s.getActiveFeeConfig(ctx, string(FeeTypeBusinessOutboundTransfer), country, currency)
		if err == nil {
			out.SenderBusinessFeeAmount, err = s.computeFee(cfg, amount)
			if err != nil {
				return nil, fmt.Errorf("business outbound transfer fee: %w", err)
			}
		} else if err != ErrNoActiveFeeConfig {
			return nil, fmt.Errorf("get business outbound fee config: %w", err)
		}
	}

	if recipientIsCustomer {
		cfg, err := s.getActiveFeeConfig(ctx, string(FeeTypeCustomerInboundTransfer), country, currency)
		if err == nil {
			out.RecipientCustomerFeeAmount, err = s.computeFee(cfg, amount)
			if err != nil {
				return nil, fmt.Errorf("customer inbound transfer fee: %w", err)
			}
		} else if err != ErrNoActiveFeeConfig {
			return nil, fmt.Errorf("get customer inbound fee config: %w", err)
		}
	}

	if recipientIsBusiness {
		cfg, err := s.getActiveFeeConfig(ctx, string(FeeTypeBusinessInboundTransfer), country, currency)
		if err == nil {
			out.RecipientBusinessFeeAmount, err = s.computeFee(cfg, amount)
			if err != nil {
				return nil, fmt.Errorf("business inbound transfer fee: %w", err)
			}
		} else if err != ErrNoActiveFeeConfig {
			return nil, fmt.Errorf("get business inbound fee config: %w", err)
		}
	}

	return out, nil
}

func (s *Service) StampDutyForTransfer(ctx context.Context, principalAmount decimal.Decimal, country, currency string) (decimal.Decimal, error) {
	if !strings.EqualFold(strings.TrimSpace(currency), "NGN") {
		return decimal.Zero, nil
	}
	res, err := s.CalculateFee(ctx, CalculateFeeInput{
		FeeType:  FeeTypeStampDuty,
		Amount:   principalAmount,
		Country:  country,
		Currency: currency,
	})
	if err != nil {
		return decimal.Zero, fmt.Errorf("stamp duty fee config: %w", err)
	}
	return res.FeeAmount, nil
}

// Create creates a new fee config.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Config, error) {
	id := idgen.New()
	config, err := s.create(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("create fee config: %w", err)
	}
	if s.cache != nil {
		_ = s.cache.Delete(ctx, fmt.Sprintf("%s:%s:%s", config.FeeType, config.Country, config.Currency))
	}
	s.logger.Info("fee config created", zap.String("config_id", config.ID), zap.String("fee_type", string(config.FeeType)))
	return config, nil
}

// Get returns a fee config by ID.
func (s *Service) Get(ctx context.Context, id string) (*Config, error) {
	return s.getByID(ctx, id)
}

// List returns a paginated list of fee configs.
func (s *Service) List(ctx context.Context, filter Filter) ([]Config, int64, error) {
	return s.list(ctx, filter)
}

// Update updates a fee config.
func (s *Service) Update(ctx context.Context, id string, params UpdateParams) (*Config, error) {
	config, err := s.update(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update fee config: %w", err)
	}
	if s.cache != nil {
		_ = s.cache.Delete(ctx, fmt.Sprintf("%s:%s:%s", config.FeeType, config.Country, config.Currency))
	}
	s.logger.Info("fee config updated", zap.String("config_id", config.ID), zap.Int("version", config.Version))
	return config, nil
}

// Delete removes a fee config.
func (s *Service) Delete(ctx context.Context, id string) error {
	config, err := s.deleteConfig(ctx, id)
	if err != nil {
		return fmt.Errorf("delete fee config: %w", err)
	}
	if s.cache != nil {
		_ = s.cache.Delete(ctx, fmt.Sprintf("%s:%s:%s", config.FeeType, config.Country, config.Currency))
	}
	s.logger.Info("fee config deleted", zap.String("config_id", id))
	return nil
}

// GetHistory returns version history for a fee config.
func (s *Service) GetHistory(ctx context.Context, feeConfigID string) ([]ConfigHistory, error) {
	return s.getHistory(ctx, feeConfigID)
}

// CalculateFee computes the fee for the given input using the active fee config.
func (s *Service) CalculateFee(ctx context.Context, input CalculateFeeInput) (*CalculateFeeResult, error) {
	cacheKey := fmt.Sprintf("%s:%s:%s", input.FeeType, input.Country, input.Currency)
	var cfg activeFeeConfig
	if s.cache != nil {
		if err := s.cache.Get(ctx, cacheKey, &cfg); err == nil {
			feeAmount, err := s.computeFee(&cfg, input.Amount)
			if err != nil {
				return nil, err
			}
			return &CalculateFeeResult{FeeAmount: feeAmount, FeeType: input.FeeType, FeeName: cfg.FeeName, Method: cfg.CalculationMethod}, nil
		}
	}
	dbCfg, err := s.getActiveFeeConfig(ctx, string(input.FeeType), input.Country, input.Currency)
	if err != nil {
		return nil, err
	}
	cfg = *dbCfg
	if s.cache != nil {
		_ = s.cache.Set(ctx, cacheKey, cfg, feeCacheTTL)
	}
	feeAmount, err := s.computeFee(&cfg, input.Amount)
	if err != nil {
		return nil, err
	}
	return &CalculateFeeResult{FeeAmount: feeAmount, FeeType: input.FeeType, FeeName: cfg.FeeName, Method: cfg.CalculationMethod}, nil
}
