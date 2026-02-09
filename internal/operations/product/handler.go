package product

import (
	"errors"
	"net/http"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for product operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new product handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// CreateProduct handles creating a product.
func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var params CreateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	params.BusinessID = userID

	product, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, product)
}

// GetProduct handles getting a product by ID.
func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "product id is required")
		return
	}

	product, err := h.service.GetByBusiness(r.Context(), userID, id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, product)
}

// ListProducts handles listing products.
func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultFilter()
	filter.BusinessID = &userID

	if v := r.URL.Query().Get("category"); v != "" {
		filter.Category = &v
	}
	if v := r.URL.Query().Get("is_active"); v != "" {
		isActive := v == "true"
		filter.IsActive = &isActive
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	products, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, products, filter.Page, filter.Limit(), total)
}

// ListProductsForCustomer lists products for a business (customer storefront; read-only catalog).
func (h *Handler) ListProductsForCustomer(w http.ResponseWriter, r *http.Request) {
	businessID := r.URL.Query().Get("business_id")
	if businessID == "" {
		httputil.BadRequest(w, "business_id is required")
		return
	}

	filter := DefaultFilter()
	filter.BusinessID = &businessID
	isActive := true
	filter.IsActive = &isActive

	if v := r.URL.Query().Get("category"); v != "" {
		filter.Category = &v
	}
	if v := r.URL.Query().Get("is_active"); v != "" {
		active := v == "true"
		filter.IsActive = &active
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	products, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, products, filter.Page, filter.Limit(), total)
}

// UpdateProduct handles updating a product.
func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "product id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), id, userID); err != nil {
		h.handleError(w, err)
		return
	}

	var params UpdateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	product, err := h.service.Update(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, product)
}

// DeleteProduct handles deleting a product.
func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "product id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), id, userID); err != nil {
		h.handleError(w, err)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// RestockProduct handles restocking a product.
func (h *Handler) RestockProduct(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "product id is required")
		return
	}

	var params struct {
		Quantity int `json:"quantity" validate:"required,gt=0"`
	}
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	product, err := h.service.Restock(r.Context(), userID, RestockParams{
		ProductID: id,
		Quantity:  params.Quantity,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, product)
}

// AdjustProductQuantity handles adjusting product quantity.
func (h *Handler) AdjustProductQuantity(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "product id is required")
		return
	}

	var params struct {
		Quantity int    `json:"quantity" validate:"required"`
		Reason   string `json:"reason"`
	}
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	product, err := h.service.AdjustQuantity(r.Context(), userID, AdjustQuantityParams{
		ProductID: id,
		Quantity:  params.Quantity,
		Reason:    params.Reason,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, product)
}

// ListProductMovements handles listing product movements.
func (h *Handler) ListProductMovements(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "product id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), id, userID); err != nil {
		h.handleError(w, err)
		return
	}

	filter := DefaultMovementFilter()
	filter.BusinessID = &userID
	filter.ProductID = &id

	if v := r.URL.Query().Get("movement_type"); v != "" {
		mt := MovementType(v)
		filter.MovementType = &mt
	}
	if v := r.URL.Query().Get("from_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.FromDate = &t
		}
	}
	if v := r.URL.Query().Get("to_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.ToDate = &t
		}
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	movements, total, err := h.service.ListMovements(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, movements, filter.Page, filter.Limit(), total)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrProductNotFound):
		httputil.NotFound(w, "product not found")
	case errors.Is(err, ErrProductAlreadyExists):
		httputil.Conflict(w, "product with this SKU already exists")
	case errors.Is(err, ErrInsufficientStock):
		httputil.BadRequest(w, "insufficient stock")
	case errors.Is(err, ErrUnauthorized):
		httputil.NotFound(w, "product not found")
	case errors.Is(err, ErrInvalidQuantity):
		httputil.BadRequest(w, "invalid quantity")
	default:
		httputil.PanicInternalError(err)
	}
}
