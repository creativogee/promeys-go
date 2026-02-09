package product

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/shopspring/decimal"
)

// create inserts a new product into the database.
func (s *Service) create(ctx context.Context, params CreateParams) (*Product, error) {
	id := idgen.New()

	query := `
		INSERT INTO product (
			id, business_id, category, name, description, thumbnail,
			sku, unit, price, currency, country, quantity, is_active, metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, TRUE, $13
		)
		RETURNING id, business_id, category, name, description, thumbnail,
			sku, unit, price, currency, country, quantity, is_active, metadata, created_at, updated_at
	`

	var p Product
	err := s.db.QueryRowContext(ctx, query,
		id, params.BusinessID, params.Category, params.Name, params.Description, params.Thumbnail,
		params.SKU, params.Unit, params.Price, params.Currency, params.Country, params.Quantity, params.Metadata,
	).Scan(
		&p.ID, &p.BusinessID, &p.Category, &p.Name, &p.Description, &p.Thumbnail,
		&p.SKU, &p.Unit, &p.Price, &p.Currency, &p.Country, &p.Quantity, &p.IsActive, &p.Metadata, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "uq_product_sku") {
			return nil, ErrProductAlreadyExists
		}
		return nil, err
	}

	return &p, nil
}

// get retrieves a product by ID.
func (s *Service) get(ctx context.Context, id string) (*Product, error) {
	query := `
		SELECT id, business_id, category, name, description, thumbnail,
			sku, unit, price, currency, country, quantity, is_active, metadata, created_at, updated_at
		FROM product
		WHERE id = $1
	`

	var p Product
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID, &p.BusinessID, &p.Category, &p.Name, &p.Description, &p.Thumbnail,
		&p.SKU, &p.Unit, &p.Price, &p.Currency, &p.Country, &p.Quantity, &p.IsActive, &p.Metadata, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}

	return &p, nil
}

// getByBusiness retrieves a product by ID with business validation.
func (s *Service) getByBusiness(ctx context.Context, businessID, productID string) (*Product, error) {
	query := `
		SELECT id, business_id, category, name, description, thumbnail,
			sku, unit, price, currency, country, quantity, is_active, metadata, created_at, updated_at
		FROM product
		WHERE id = $1 AND business_id = $2
	`

	var p Product
	err := s.db.QueryRowContext(ctx, query, productID, businessID).Scan(
		&p.ID, &p.BusinessID, &p.Category, &p.Name, &p.Description, &p.Thumbnail,
		&p.SKU, &p.Unit, &p.Price, &p.Currency, &p.Country, &p.Quantity, &p.IsActive, &p.Metadata, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}

	return &p, nil
}

// list retrieves a paginated list of products.
func (s *Service) list(ctx context.Context, filter Filter) ([]Product, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.BusinessID != nil {
		conditions = append(conditions, fmt.Sprintf("business_id = $%d", argIdx))
		args = append(args, *filter.BusinessID)
		argIdx++
	}

	if filter.Category != nil {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argIdx))
		args = append(args, *filter.Category)
		argIdx++
	}

	if filter.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *filter.IsActive)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM product " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, business_id, category, name, description, thumbnail,
			sku, unit, price, currency, country, quantity, is_active, metadata, created_at, updated_at
		FROM product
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

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(
			&p.ID, &p.BusinessID, &p.Category, &p.Name, &p.Description, &p.Thumbnail,
			&p.SKU, &p.Unit, &p.Price, &p.Currency, &p.Country, &p.Quantity, &p.IsActive, &p.Metadata, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// update updates a product.
func (s *Service) update(ctx context.Context, id string, params UpdateParams) (*Product, error) {
	var setClauses []string
	var args []any
	argIdx := 1

	if params.Category != nil {
		setClauses = append(setClauses, fmt.Sprintf("category = $%d", argIdx))
		args = append(args, *params.Category)
		argIdx++
	}

	if params.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *params.Name)
		argIdx++
	}

	if params.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *params.Description)
		argIdx++
	}

	if params.Thumbnail != nil {
		setClauses = append(setClauses, fmt.Sprintf("thumbnail = $%d", argIdx))
		args = append(args, *params.Thumbnail)
		argIdx++
	}

	if params.SKU != nil {
		setClauses = append(setClauses, fmt.Sprintf("sku = $%d", argIdx))
		args = append(args, *params.SKU)
		argIdx++
	}

	if params.Unit != nil {
		setClauses = append(setClauses, fmt.Sprintf("unit = $%d", argIdx))
		args = append(args, *params.Unit)
		argIdx++
	}

	if params.Price != nil {
		setClauses = append(setClauses, fmt.Sprintf("price = $%d", argIdx))
		args = append(args, *params.Price)
		argIdx++
	}

	if params.Quantity != nil {
		setClauses = append(setClauses, fmt.Sprintf("quantity = $%d", argIdx))
		args = append(args, *params.Quantity)
		argIdx++
	}

	if params.IsActive != nil {
		setClauses = append(setClauses, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *params.IsActive)
		argIdx++
	}

	if params.Metadata != nil {
		setClauses = append(setClauses, fmt.Sprintf("metadata = $%d", argIdx))
		args = append(args, params.Metadata)
		argIdx++
	}

	if len(setClauses) == 0 {
		return s.get(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE product
		SET %s
		WHERE id = $%d
		RETURNING id, business_id, category, name, description, thumbnail,
			sku, unit, price, currency, country, quantity, is_active, metadata, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIdx)

	var p Product
	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&p.ID, &p.BusinessID, &p.Category, &p.Name, &p.Description, &p.Thumbnail,
		&p.SKU, &p.Unit, &p.Price, &p.Currency, &p.Country, &p.Quantity, &p.IsActive, &p.Metadata, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		if strings.Contains(err.Error(), "uq_product_sku") {
			return nil, ErrProductAlreadyExists
		}
		return nil, err
	}

	return &p, nil
}

// softDelete sets is_active to false.
func (s *Service) softDelete(ctx context.Context, id string) error {
	query := `UPDATE product SET is_active = FALSE, updated_at = NOW() WHERE id = $1`
	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrProductNotFound
	}

	return nil
}

// updateQuantity updates the product quantity atomically.
func (s *Service) updateQuantity(ctx context.Context, productID string, delta int) (int, int, error) {
	query := `
		UPDATE product
		SET quantity = quantity + $2, updated_at = NOW()
		WHERE id = $1
		RETURNING quantity - $2, quantity
	`

	var before, after int
	err := s.db.QueryRowContext(ctx, query, productID, delta).Scan(&before, &after)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, 0, ErrProductNotFound
		}
		return 0, 0, err
	}

	return before, after, nil
}

// createMovement creates a movement record.
func (s *Service) createMovement(ctx context.Context, params TrackMovementParams, before, after int) (*Movement, error) {
	id := idgen.New()

	occurredAt := time.Now()
	if params.OccurredAt != nil {
		occurredAt = *params.OccurredAt
	}

	// Get product currency if not specified
	currency := params.Currency
	if currency == "" {
		product, err := s.get(ctx, params.ProductID)
		if err != nil {
			return nil, err
		}
		currency = product.Currency
	}

	query := `
		INSERT INTO product_movement (
			id, business_id, product_id, reference, movement_type,
			quantity_change, quantity_before, quantity_after, amount, currency, occurred_at, metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
		)
		RETURNING id, business_id, product_id, reference, movement_type,
			quantity_change, quantity_before, quantity_after, amount, currency, occurred_at, metadata, created_at, updated_at
	`

	var m Movement
	err := s.db.QueryRowContext(ctx, query,
		id, params.BusinessID, params.ProductID, params.Reference, params.MovementType,
		params.Quantity, before, after, params.Amount, currency, occurredAt, params.Metadata,
	).Scan(
		&m.ID, &m.BusinessID, &m.ProductID, &m.Reference, &m.MovementType,
		&m.QuantityChange, &m.QuantityBefore, &m.QuantityAfter, &m.Amount, &m.Currency, &m.OccurredAt, &m.Metadata, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &m, nil
}

// updateQuantityTx updates the product quantity atomically within an existing transaction.
func (s *Service) updateQuantityTx(ctx context.Context, tx *postgres.Tx, productID string, delta int) (int, int, error) {
	query := `
		UPDATE product
		SET quantity = quantity + $2, updated_at = NOW()
		WHERE id = $1
		RETURNING quantity - $2, quantity
	`

	var before, after int
	err := tx.QueryRowContext(ctx, query, productID, delta).Scan(&before, &after)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, 0, ErrProductNotFound
		}
		return 0, 0, err
	}

	return before, after, nil
}

// createMovementTx creates a movement record within an existing transaction.
func (s *Service) createMovementTx(ctx context.Context, tx *postgres.Tx, params TrackMovementParams, before, after int) (*Movement, error) {
	id := idgen.New()

	occurredAt := time.Now()
	if params.OccurredAt != nil {
		occurredAt = *params.OccurredAt
	}

	currency := params.Currency
	if currency == "" {
		product, err := s.get(ctx, params.ProductID)
		if err != nil {
			return nil, err
		}
		currency = product.Currency
	}

	query := `
		INSERT INTO product_movement (
			id, business_id, product_id, reference, movement_type,
			quantity_change, quantity_before, quantity_after, amount, currency, occurred_at, metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
		)
		RETURNING id, business_id, product_id, reference, movement_type,
			quantity_change, quantity_before, quantity_after, amount, currency, occurred_at, metadata, created_at, updated_at
	`

	var m Movement
	err := tx.QueryRowContext(ctx, query,
		id, params.BusinessID, params.ProductID, params.Reference, params.MovementType,
		params.Quantity, before, after, params.Amount, currency, occurredAt, params.Metadata,
	).Scan(
		&m.ID, &m.BusinessID, &m.ProductID, &m.Reference, &m.MovementType,
		&m.QuantityChange, &m.QuantityBefore, &m.QuantityAfter, &m.Amount, &m.Currency, &m.OccurredAt, &m.Metadata, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &m, nil
}

// getProductQuantityTx retrieves the current quantity for a product within a transaction.
func (s *Service) getProductQuantityTx(ctx context.Context, tx *postgres.Tx, productID string) (int, decimal.Decimal, string, error) {
	query := `SELECT quantity, price, currency FROM product WHERE id = $1`
	var quantity int
	var price decimal.Decimal
	var currency string
	err := tx.QueryRowContext(ctx, query, productID).Scan(&quantity, &price, &currency)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, decimal.Zero, "", ErrProductNotFound
		}
		return 0, decimal.Zero, "", err
	}
	return quantity, price, currency, nil
}

// listMovements retrieves a paginated list of movements.
func (s *Service) listMovements(ctx context.Context, filter MovementFilter) ([]Movement, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.BusinessID != nil {
		conditions = append(conditions, fmt.Sprintf("business_id = $%d", argIdx))
		args = append(args, *filter.BusinessID)
		argIdx++
	}

	if filter.ProductID != nil {
		conditions = append(conditions, fmt.Sprintf("product_id = $%d", argIdx))
		args = append(args, *filter.ProductID)
		argIdx++
	}

	if filter.MovementType != nil {
		conditions = append(conditions, fmt.Sprintf("movement_type = $%d", argIdx))
		args = append(args, *filter.MovementType)
		argIdx++
	}

	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("occurred_at >= $%d", argIdx))
		args = append(args, *filter.FromDate)
		argIdx++
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("occurred_at <= $%d", argIdx))
		args = append(args, *filter.ToDate)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM product_movement " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, business_id, product_id, reference, movement_type,
			quantity_change, quantity_before, quantity_after, amount, currency, occurred_at, metadata, created_at, updated_at
		FROM product_movement
		%s
		ORDER BY occurred_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var movements []Movement
	for rows.Next() {
		var m Movement
		if err := rows.Scan(
			&m.ID, &m.BusinessID, &m.ProductID, &m.Reference, &m.MovementType,
			&m.QuantityChange, &m.QuantityBefore, &m.QuantityAfter, &m.Amount, &m.Currency, &m.OccurredAt, &m.Metadata, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		movements = append(movements, m)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return movements, total, nil
}

// getProductQuantity retrieves the current quantity for a product.
func (s *Service) getProductQuantity(ctx context.Context, productID string) (int, decimal.Decimal, string, error) {
	query := `SELECT quantity, price, currency FROM product WHERE id = $1`
	var quantity int
	var price decimal.Decimal
	var currency string
	err := s.db.QueryRowContext(ctx, query, productID).Scan(&quantity, &price, &currency)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, decimal.Zero, "", ErrProductNotFound
		}
		return 0, decimal.Zero, "", err
	}
	return quantity, price, currency, nil
}
