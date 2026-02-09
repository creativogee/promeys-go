package product

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides product functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new product service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// Create creates a new product.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Product, error) {
	product, err := s.create(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create product: %w", err)
	}

	s.logger.Info("product created",
		zap.String("id", product.ID),
		zap.String("business_id", product.BusinessID),
		zap.String("name", product.Name),
	)

	return product, nil
}

// Get retrieves a product by ID.
func (s *Service) Get(ctx context.Context, id string) (*Product, error) {
	product, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get product: %w", err)
	}
	return product, nil
}

// GetByBusiness retrieves a product by ID with business validation.
func (s *Service) GetByBusiness(ctx context.Context, businessID, productID string) (*Product, error) {
	product, err := s.getByBusiness(ctx, businessID, productID)
	if err != nil {
		return nil, fmt.Errorf("get product by business: %w", err)
	}
	return product, nil
}

// List retrieves a paginated list of products.
func (s *Service) List(ctx context.Context, filter Filter) ([]Product, int64, error) {
	products, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	return products, total, nil
}

// Update updates a product.
func (s *Service) Update(ctx context.Context, id string, params UpdateParams) (*Product, error) {
	product, err := s.update(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update product: %w", err)
	}

	s.logger.Info("product updated",
		zap.String("id", product.ID),
	)

	return product, nil
}

// Delete soft-deletes a product.
func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.softDelete(ctx, id); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}

	s.logger.Info("product deleted",
		zap.String("id", id),
	)

	return nil
}

// Restock adds inventory to a product.
func (s *Service) Restock(ctx context.Context, businessID string, params RestockParams) (*Product, error) {
	if params.Quantity <= 0 {
		return nil, ErrInvalidQuantity
	}

	// Validate ownership
	if err := s.ValidateOwnership(ctx, params.ProductID, businessID); err != nil {
		return nil, fmt.Errorf("restock product: %w", err)
	}

	// Update quantity
	before, after, err := s.updateQuantity(ctx, params.ProductID, params.Quantity)
	if err != nil {
		return nil, fmt.Errorf("restock product: %w", err)
	}

	// Create movement record
	_, err = s.createMovement(ctx, TrackMovementParams{
		BusinessID:   businessID,
		ProductID:    params.ProductID,
		MovementType: MovementTypeRestock,
		Quantity:     params.Quantity,
		Amount:       decimal.Zero,
	}, before, after)
	if err != nil {
		return nil, fmt.Errorf("create restock movement: %w", err)
	}

	s.logger.Info("product restocked",
		zap.String("product_id", params.ProductID),
		zap.Int("quantity", params.Quantity),
	)

	return s.get(ctx, params.ProductID)
}

// AdjustQuantity adjusts product inventory (can be positive or negative).
func (s *Service) AdjustQuantity(ctx context.Context, businessID string, params AdjustQuantityParams) (*Product, error) {
	if params.Quantity == 0 {
		return nil, ErrInvalidQuantity
	}

	// Validate ownership
	if err := s.ValidateOwnership(ctx, params.ProductID, businessID); err != nil {
		return nil, fmt.Errorf("adjust quantity: %w", err)
	}

	// Check if negative adjustment would result in negative stock
	if params.Quantity < 0 {
		currentQty, _, _, err := s.getProductQuantity(ctx, params.ProductID)
		if err != nil {
			return nil, fmt.Errorf("adjust quantity: %w", err)
		}
		if currentQty+params.Quantity < 0 {
			return nil, ErrInsufficientStock
		}
	}

	// Update quantity
	before, after, err := s.updateQuantity(ctx, params.ProductID, params.Quantity)
	if err != nil {
		return nil, fmt.Errorf("adjust product quantity: %w", err)
	}

	// Create movement record with reason in metadata
	metadata := []byte(fmt.Sprintf(`{"reason": %q}`, params.Reason))
	_, err = s.createMovement(ctx, TrackMovementParams{
		BusinessID:   businessID,
		ProductID:    params.ProductID,
		MovementType: MovementTypeAdjustment,
		Quantity:     params.Quantity,
		Amount:       decimal.Zero,
		Metadata:     metadata,
	}, before, after)
	if err != nil {
		return nil, fmt.Errorf("create adjustment movement: %w", err)
	}

	s.logger.Info("product quantity adjusted",
		zap.String("product_id", params.ProductID),
		zap.Int("quantity", params.Quantity),
		zap.String("reason", params.Reason),
	)

	return s.get(ctx, params.ProductID)
}

// TrackSale tracks a sale movement for a product.
func (s *Service) TrackSale(ctx context.Context, params TrackMovementParams) error {
	if params.Quantity <= 0 {
		return ErrInvalidQuantity
	}

	// Check stock availability
	currentQty, price, currency, err := s.getProductQuantity(ctx, params.ProductID)
	if err != nil {
		return fmt.Errorf("track sale: %w", err)
	}
	if currentQty < params.Quantity {
		return ErrInsufficientStock
	}

	// Update quantity (negative for sale)
	before, after, err := s.updateQuantity(ctx, params.ProductID, -params.Quantity)
	if err != nil {
		return fmt.Errorf("track sale: %w", err)
	}

	// Calculate amount if not provided
	amount := params.Amount
	if amount.IsZero() {
		amount = price.Mul(decimal.NewFromInt(int64(params.Quantity)))
	}
	if params.Currency == "" {
		params.Currency = currency
	}

	// Create movement record
	_, err = s.createMovement(ctx, TrackMovementParams{
		BusinessID:   params.BusinessID,
		ProductID:    params.ProductID,
		Reference:    params.Reference,
		MovementType: MovementTypeSale,
		Quantity:     params.Quantity,
		Amount:       amount,
		Currency:     params.Currency,
		OccurredAt:   params.OccurredAt,
		Metadata:     params.Metadata,
	}, before, after)
	if err != nil {
		return fmt.Errorf("create sale movement: %w", err)
	}

	s.logger.Debug("product sale tracked",
		zap.String("product_id", params.ProductID),
		zap.Int("quantity", params.Quantity),
	)

	return nil
}

// TrackSaleTx tracks a sale movement within an existing database transaction.
func (s *Service) TrackSaleTx(ctx context.Context, tx *postgres.Tx, params TrackMovementParams) error {
	if params.Quantity <= 0 {
		return ErrInvalidQuantity
	}

	// Check stock availability
	currentQty, price, currency, err := s.getProductQuantityTx(ctx, tx, params.ProductID)
	if err != nil {
		return fmt.Errorf("track sale tx: %w", err)
	}
	if currentQty < params.Quantity {
		return ErrInsufficientStock
	}

	// Update quantity (negative for sale)
	before, after, err := s.updateQuantityTx(ctx, tx, params.ProductID, -params.Quantity)
	if err != nil {
		return fmt.Errorf("track sale tx: %w", err)
	}

	// Calculate amount if not provided
	amount := params.Amount
	if amount.IsZero() {
		amount = price.Mul(decimal.NewFromInt(int64(params.Quantity)))
	}
	if params.Currency == "" {
		params.Currency = currency
	}

	// Create movement record
	_, err = s.createMovementTx(ctx, tx, TrackMovementParams{
		BusinessID:   params.BusinessID,
		ProductID:    params.ProductID,
		Reference:    params.Reference,
		MovementType: MovementTypeSale,
		Quantity:     params.Quantity,
		Amount:       amount,
		Currency:     params.Currency,
		OccurredAt:   params.OccurredAt,
		Metadata:     params.Metadata,
	}, before, after)
	if err != nil {
		return fmt.Errorf("create sale movement tx: %w", err)
	}

	s.logger.Debug("product sale tracked (tx)",
		zap.String("product_id", params.ProductID),
		zap.Int("quantity", params.Quantity),
	)

	return nil
}

// TrackRefundTx tracks a refund movement within an existing database transaction.
func (s *Service) TrackRefundTx(ctx context.Context, tx *postgres.Tx, params TrackMovementParams) error {
	if params.Quantity <= 0 {
		return ErrInvalidQuantity
	}

	// Update quantity (positive for refund)
	before, after, err := s.updateQuantityTx(ctx, tx, params.ProductID, params.Quantity)
	if err != nil {
		return fmt.Errorf("track refund tx: %w", err)
	}

	// Create movement record
	_, err = s.createMovementTx(ctx, tx, TrackMovementParams{
		BusinessID:   params.BusinessID,
		ProductID:    params.ProductID,
		Reference:    params.Reference,
		MovementType: MovementTypeRefund,
		Quantity:     params.Quantity,
		Amount:       params.Amount,
		Currency:     params.Currency,
		OccurredAt:   params.OccurredAt,
		Metadata:     params.Metadata,
	}, before, after)
	if err != nil {
		return fmt.Errorf("create refund movement tx: %w", err)
	}

	s.logger.Debug("product refund tracked (tx)",
		zap.String("product_id", params.ProductID),
		zap.Int("quantity", params.Quantity),
	)

	return nil
}

// TrackRefund tracks a refund movement for a product.
func (s *Service) TrackRefund(ctx context.Context, params TrackMovementParams) error {
	if params.Quantity <= 0 {
		return ErrInvalidQuantity
	}

	// Update quantity (positive for refund)
	before, after, err := s.updateQuantity(ctx, params.ProductID, params.Quantity)
	if err != nil {
		return fmt.Errorf("track refund: %w", err)
	}

	// Create movement record
	_, err = s.createMovement(ctx, TrackMovementParams{
		BusinessID:   params.BusinessID,
		ProductID:    params.ProductID,
		Reference:    params.Reference,
		MovementType: MovementTypeRefund,
		Quantity:     params.Quantity,
		Amount:       params.Amount,
		Currency:     params.Currency,
		OccurredAt:   params.OccurredAt,
		Metadata:     params.Metadata,
	}, before, after)
	if err != nil {
		return fmt.Errorf("create refund movement: %w", err)
	}

	s.logger.Debug("product refund tracked",
		zap.String("product_id", params.ProductID),
		zap.Int("quantity", params.Quantity),
	)

	return nil
}

// ListMovements retrieves a paginated list of movements.
func (s *Service) ListMovements(ctx context.Context, filter MovementFilter) ([]Movement, int64, error) {
	movements, total, err := s.listMovements(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list movements: %w", err)
	}
	return movements, total, nil
}

// ValidateOwnership validates that a business owns a product.
func (s *Service) ValidateOwnership(ctx context.Context, productID, businessID string) error {
	product, err := s.get(ctx, productID)
	if err != nil {
		return fmt.Errorf("validate product ownership: %w", err)
	}

	if product.BusinessID != businessID {
		return ErrUnauthorized
	}

	return nil
}
