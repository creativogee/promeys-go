package lien

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/shopspring/decimal"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for lien operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new lien handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// placeLienRequest represents the request body for placing a lien.
type placeLienRequest struct {
	OwnerID           string           `json:"owner_id" validate:"required"`
	OwnerType         string           `json:"owner_type" validate:"required,oneof=customer business"`
	Amount            decimal.Decimal  `json:"amount" validate:"required,gt=0"`
	Currency          string           `json:"currency" validate:"required"`
	Reason            string           `json:"reason" validate:"required"`
	Description       *string          `json:"description,omitempty"`
	PlacedBy          *string          `json:"placed_by,omitempty"`
	ExpiresAt         *time.Time       `json:"expires_at,omitempty"`
	ConsumerReference *string          `json:"consumer_reference,omitempty"`
	Metadata          *json.RawMessage `json:"metadata,omitempty"`
}

// releaseLienRequest represents the request body for releasing a lien.
type releaseLienRequest struct {
	ReleasedBy    string  `json:"released_by"`
	ReleaseReason *string `json:"release_reason,omitempty"`
}

// extendLienRequest represents the request body for extending a lien.
type extendLienRequest struct {
	ExpiresAt  time.Time `json:"expires_at"`
	ExtendedBy string    `json:"extended_by"`
}

// PlaceLien handles placing a new lien.
// POST /api/v1/liens
func (h *Handler) PlaceLien(w http.ResponseWriter, r *http.Request) {
	var req placeLienRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	ownerType := OwnerType(req.OwnerType)
	params := CreateParams{
		OwnerID:           req.OwnerID,
		OwnerType:         ownerType,
		Amount:            req.Amount,
		Currency:          req.Currency,
		Reason:            req.Reason,
		Description:       req.Description,
		PlacedBy:          req.PlacedBy,
		ExpiresAt:         req.ExpiresAt,
		ConsumerReference: req.ConsumerReference,
	}
	if req.Metadata != nil {
		params.Metadata = *req.Metadata
	}

	lien, err := h.service.PlaceLien(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, lien)
}

// ListLiens handles listing liens with filters.
// GET /api/v1/liens
func (h *Handler) ListLiens(w http.ResponseWriter, r *http.Request) {
	filter := DefaultFilter()

	if v := r.URL.Query().Get("owner_id"); v != "" {
		filter.OwnerID = &v
	}
	if v := r.URL.Query().Get("owner_type"); v != "" {
		ownerType := OwnerType(v)
		filter.OwnerType = &ownerType
	}
	if v := r.URL.Query().Get("wallet_id"); v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			filter.WalletID = &id
		}
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := LienStatus(v)
		filter.Status = &status
	}
	if v := r.URL.Query().Get("currency"); v != "" {
		filter.Currency = &v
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
	if v := r.URL.Query().Get("page"); v != "" {
		if page, err := strconv.Atoi(v); err == nil && page > 0 {
			filter.Page = page
		}
	}
	if v := r.URL.Query().Get("per_page"); v != "" {
		if perPage, err := strconv.Atoi(v); err == nil && perPage > 0 {
			filter.PerPage = perPage
		}
	}

	liens, total, err := h.service.ListLiens(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, liens, filter.Page, filter.Limit(), total)
}

// GetLien handles getting a lien by ID.
// GET /api/v1/liens/{id}
func (h *Handler) GetLien(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid lien ID")
		return
	}

	ownerTypeStr := r.URL.Query().Get("owner_type")
	if ownerTypeStr == "" {
		httputil.BadRequest(w, "owner_type query parameter is required")
		return
	}

	ownerType := OwnerType(ownerTypeStr)
	if ownerType != OwnerTypeCustomer && ownerType != OwnerTypeBusiness {
		httputil.BadRequest(w, "owner_type must be 'customer' or 'business'")
		return
	}

	lien, err := h.service.GetLien(r.Context(), id, ownerType)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, lien)
}

// GetLienByReference handles getting a lien by reference.
// GET /api/v1/liens/reference/{reference}
func (h *Handler) GetLienByReference(w http.ResponseWriter, r *http.Request) {
	reference := r.PathValue("reference")
	if reference == "" {
		httputil.BadRequest(w, "reference is required")
		return
	}

	ownerTypeStr := r.URL.Query().Get("owner_type")
	if ownerTypeStr == "" {
		httputil.BadRequest(w, "owner_type query parameter is required")
		return
	}

	ownerType := OwnerType(ownerTypeStr)
	if ownerType != OwnerTypeCustomer && ownerType != OwnerTypeBusiness {
		httputil.BadRequest(w, "owner_type must be 'customer' or 'business'")
		return
	}

	lien, err := h.service.GetLienByReference(r.Context(), reference, ownerType)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, lien)
}

// ReleaseLien handles releasing a lien.
// POST /api/v1/liens/{id}/release
func (h *Handler) ReleaseLien(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid lien ID")
		return
	}

	var req releaseLienRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.ReleasedBy == "" {
		httputil.BadRequest(w, "released_by is required")
		return
	}

	ownerTypeStr := r.URL.Query().Get("owner_type")
	if ownerTypeStr == "" {
		httputil.BadRequest(w, "owner_type query parameter is required")
		return
	}

	ownerType := OwnerType(ownerTypeStr)
	if ownerType != OwnerTypeCustomer && ownerType != OwnerTypeBusiness {
		httputil.BadRequest(w, "owner_type must be 'customer' or 'business'")
		return
	}

	// Get lien to retrieve reference
	lien, err := h.service.GetLien(r.Context(), id, ownerType)
	if err != nil {
		h.handleError(w, err)
		return
	}

	params := ReleaseParams{
		ReleasedBy:    req.ReleasedBy,
		ReleaseReason: req.ReleaseReason,
	}

	if err := h.service.ReleaseLien(r.Context(), lien.LienReference, ownerType, params); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "lien released successfully"})
}

// ExtendLien handles extending a lien's expiration.
// PATCH /api/v1/liens/{id}/extend
func (h *Handler) ExtendLien(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid lien ID")
		return
	}

	var req extendLienRequest
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if req.ExpiresAt.IsZero() {
		httputil.BadRequest(w, "expires_at is required")
		return
	}
	if req.ExtendedBy == "" {
		httputil.BadRequest(w, "extended_by is required")
		return
	}

	ownerTypeStr := r.URL.Query().Get("owner_type")
	if ownerTypeStr == "" {
		httputil.BadRequest(w, "owner_type query parameter is required")
		return
	}

	ownerType := OwnerType(ownerTypeStr)
	if ownerType != OwnerTypeCustomer && ownerType != OwnerTypeBusiness {
		httputil.BadRequest(w, "owner_type must be 'customer' or 'business'")
		return
	}

	params := ExtendParams{
		ExpiresAt:  req.ExpiresAt,
		ExtendedBy: req.ExtendedBy,
	}

	if err := h.service.ExtendLien(r.Context(), id, ownerType, params); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "lien extended successfully"})
}

// ListWalletLiens handles listing liens for a specific wallet.
// GET /api/v1/wallets/{id}/liens
func (h *Handler) ListWalletLiens(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	walletID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid wallet ID")
		return
	}

	ownerTypeStr := r.URL.Query().Get("owner_type")
	if ownerTypeStr == "" {
		httputil.BadRequest(w, "owner_type query parameter is required")
		return
	}

	ownerType := OwnerType(ownerTypeStr)
	if ownerType != OwnerTypeCustomer && ownerType != OwnerTypeBusiness {
		httputil.BadRequest(w, "owner_type must be 'customer' or 'business'")
		return
	}

	liens, err := h.service.ListActiveLiensByWallet(r.Context(), walletID, ownerType)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, liens)
}

// GetWalletLienSummary handles getting lien summary for a wallet.
// GET /api/v1/wallets/{id}/liens/summary
func (h *Handler) GetWalletLienSummary(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	walletID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid wallet ID")
		return
	}

	ownerTypeStr := r.URL.Query().Get("owner_type")
	if ownerTypeStr == "" {
		httputil.BadRequest(w, "owner_type query parameter is required")
		return
	}

	ownerType := OwnerType(ownerTypeStr)
	if ownerType != OwnerTypeCustomer && ownerType != OwnerTypeBusiness {
		httputil.BadRequest(w, "owner_type must be 'customer' or 'business'")
		return
	}

	summary, err := h.service.GetLienSummary(r.Context(), walletID, ownerType)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, summary)
}

// GetGlobalSummary handles getting cross-wallet lien summary statistics (admin).
// GET /api/v1/admin/liens/summary
func (h *Handler) GetGlobalSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.service.GetGlobalSummary(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, summary)
}

// ListGlobalLiens handles listing all liens across wallets with filters (admin).
// GET /api/v1/admin/liens
func (h *Handler) ListGlobalLiens(w http.ResponseWriter, r *http.Request) {
	filter := DefaultGlobalFilter()

	if v := r.URL.Query().Get("owner_type"); v != "" {
		ownerType := OwnerType(v)
		filter.OwnerType = &ownerType
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := LienStatus(v)
		filter.Status = &status
	}
	if v := r.URL.Query().Get("currency"); v != "" {
		filter.Currency = &v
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
	if v := r.URL.Query().Get("page"); v != "" {
		if page, err := strconv.Atoi(v); err == nil && page > 0 {
			filter.Page = page
		}
	}
	if v := r.URL.Query().Get("per_page"); v != "" {
		if perPage, err := strconv.Atoi(v); err == nil && perPage > 0 {
			filter.PerPage = perPage
		}
	}

	liens, total, err := h.service.ListGlobalLiens(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, liens, filter.Page, filter.Limit(), total)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "lien not found")
	case errors.Is(err, ErrAlreadyReleased):
		httputil.Conflict(w, "lien already released")
	case errors.Is(err, ErrAlreadyExpired):
		httputil.Conflict(w, "lien already expired")
	case errors.Is(err, ErrInsufficientBalance):
		httputil.UnprocessableEntity(w, "insufficient balance for lien")
	case errors.Is(err, ErrWalletNotFound):
		httputil.NotFound(w, "wallet not found")
	case errors.Is(err, ErrInvalidOwnerType):
		httputil.BadRequest(w, "invalid owner type")
	case errors.Is(err, ErrInvalidStatus):
		httputil.Conflict(w, "invalid lien status for operation")
	case errors.Is(err, ErrInvalidExpiresAt):
		httputil.BadRequest(w, "expiration date must be in the future")
	default:
		httputil.PanicInternalError(err)
	}
}
