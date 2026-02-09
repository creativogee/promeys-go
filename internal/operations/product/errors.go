package product

import "errors"

var (
	// ErrProductNotFound is returned when a product is not found.
	ErrProductNotFound = errors.New("product not found")

	// ErrProductAlreadyExists is returned when a product with this SKU already exists.
	ErrProductAlreadyExists = errors.New("product with this SKU already exists")

	// ErrInsufficientStock is returned when there is not enough stock.
	ErrInsufficientStock = errors.New("insufficient stock")

	// ErrUnauthorized is returned when not authorized to access a product.
	ErrUnauthorized = errors.New("not authorized to access this product")

	// ErrInvalidQuantity is returned when an invalid quantity is provided.
	ErrInvalidQuantity = errors.New("invalid quantity")

	// ErrMovementNotFound is returned when a product movement is not found.
	ErrMovementNotFound = errors.New("product movement not found")
)
