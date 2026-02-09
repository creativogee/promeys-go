package wallet

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for wallet operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new wallet handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// GetCustomerWallets handles listing a customer's wallets.
func (h *Handler) GetCustomerWallets(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	wallets, err := h.service.GetCustomerWallets(r.Context(), userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, wallets)
}

// GetCustomerWallet handles getting a customer's wallet by currency.
func (h *Handler) GetCustomerWallet(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	currency := r.PathValue("currency")
	if currency == "" {
		httputil.BadRequest(w, "currency is required")
		return
	}

	wallet, err := h.service.GetCustomerWallet(r.Context(), userID, currency)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, wallet)
}

// GetCustomerBalance handles getting a customer's wallet balances.
func (h *Handler) GetCustomerBalance(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	// If currency is specified, get balance for that currency only
	currency := r.URL.Query().Get("currency")
	if currency != "" {
		balance, err := h.service.GetCustomerWalletBalances(r.Context(), userID, currency)
		if err != nil {
			h.handleError(w, err)
			return
		}
		httputil.Success(w, balance)
		return
	}

	// Get all balances
	balances, err := h.service.GetAllCustomerBalances(r.Context(), userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, balances)
}

// GetCustomerLedger handles getting a customer's wallet ledger.
func (h *Handler) GetCustomerLedger(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	currency := r.PathValue("currency")
	if currency == "" {
		httputil.BadRequest(w, "currency is required")
		return
	}

	filter := DefaultLedgerFilter()
	if v := r.URL.Query().Get("transaction_type"); v != "" {
		filter.TransactionType = &v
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

	entries, total, err := h.service.GetCustomerLedger(r.Context(), userID, currency, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, entries, filter.Page, filter.Limit(), total)
}

// GetBusinessWallets handles listing a business's wallets.
func (h *Handler) GetBusinessWallets(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	wallets, err := h.service.GetBusinessWallets(r.Context(), userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, wallets)
}

// GetBusinessWallet handles getting a business's wallet by currency.
func (h *Handler) GetBusinessWallet(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	currency := r.PathValue("currency")
	if currency == "" {
		httputil.BadRequest(w, "currency is required")
		return
	}

	wallet, err := h.service.GetBusinessWallet(r.Context(), userID, currency)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, wallet)
}

// GetBusinessBalance handles getting a business's wallet balances.
func (h *Handler) GetBusinessBalance(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	// If currency is specified, get balance for that currency only
	currency := r.URL.Query().Get("currency")
	if currency != "" {
		balance, err := h.service.GetBusinessWalletBalances(r.Context(), userID, currency)
		if err != nil {
			h.handleError(w, err)
			return
		}
		httputil.Success(w, balance)
		return
	}

	// Get all balances
	balances, err := h.service.GetAllBusinessBalances(r.Context(), userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, balances)
}

// GetBusinessLedger handles getting a business's wallet ledger.
func (h *Handler) GetBusinessLedger(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	currency := r.PathValue("currency")
	if currency == "" {
		httputil.BadRequest(w, "currency is required")
		return
	}

	filter := DefaultLedgerFilter()
	if v := r.URL.Query().Get("transaction_type"); v != "" {
		filter.TransactionType = &v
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

	entries, total, err := h.service.GetBusinessLedger(r.Context(), userID, currency, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, entries, filter.Page, filter.Limit(), total)
}

// FreezeCustomerWallet handles freezing a customer's wallet (admin only).
// POST /api/v1/customers/wallets/{currency}/freeze
func (h *Handler) FreezeCustomerWallet(w http.ResponseWriter, r *http.Request) {
	currency := r.PathValue("currency")
	if currency == "" {
		httputil.BadRequest(w, "currency is required")
		return
	}

	var req struct {
		CustomerID string `json:"customer_id"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if err := h.service.FreezeCustomerWallet(r.Context(), req.CustomerID, currency); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"status": "frozen"})
}

// UnfreezeCustomerWallet handles unfreezing a customer's wallet (admin only).
// POST /api/v1/customers/wallets/{currency}/unfreeze
func (h *Handler) UnfreezeCustomerWallet(w http.ResponseWriter, r *http.Request) {
	currency := r.PathValue("currency")
	if currency == "" {
		httputil.BadRequest(w, "currency is required")
		return
	}

	var req struct {
		CustomerID string `json:"customer_id"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if err := h.service.UnfreezeCustomerWallet(r.Context(), req.CustomerID, currency); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"status": "unfrozen"})
}

// FreezeBusinessWallet handles freezing a business's wallet (admin only).
// POST /api/v1/businesses/wallets/{currency}/freeze
func (h *Handler) FreezeBusinessWallet(w http.ResponseWriter, r *http.Request) {
	currency := r.PathValue("currency")
	if currency == "" {
		httputil.BadRequest(w, "currency is required")
		return
	}

	var req struct {
		BusinessID string `json:"business_id"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if err := h.service.FreezeBusinessWallet(r.Context(), req.BusinessID, currency); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"status": "frozen"})
}

// UnfreezeBusinessWallet handles unfreezing a business's wallet (admin only).
// POST /api/v1/businesses/wallets/{currency}/unfreeze
func (h *Handler) UnfreezeBusinessWallet(w http.ResponseWriter, r *http.Request) {
	currency := r.PathValue("currency")
	if currency == "" {
		httputil.BadRequest(w, "currency is required")
		return
	}

	var req struct {
		BusinessID string `json:"business_id"`
	}
	if !httputil.BindRequest(w, r, &req) {
		return
	}

	if err := h.service.UnfreezeBusinessWallet(r.Context(), req.BusinessID, currency); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"status": "unfrozen"})
}

// ListAllLedgerEntries handles listing all wallet ledger entries (admin).
func (h *Handler) ListAllLedgerEntries(w http.ResponseWriter, r *http.Request) {
	filter := DefaultGlobalLedgerFilter()

	if v := r.URL.Query().Get("owner_type"); v != "" {
		ownerType := WalletType(v)
		filter.OwnerType = &ownerType
	}
	if v := r.URL.Query().Get("owner_id"); v != "" {
		filter.OwnerID = &v
	}
	if v := r.URL.Query().Get("currency"); v != "" {
		filter.Currency = &v
	}
	if v := r.URL.Query().Get("transaction_type"); v != "" {
		filter.TransactionType = &v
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

	entries, total, err := h.service.ListAllLedgerEntries(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, entries, filter.Page, filter.Limit(), total)
}

// ListAllWallets handles listing all wallets (admin).
func (h *Handler) ListAllWallets(w http.ResponseWriter, r *http.Request) {
	filter := DefaultWalletFilter()

	if v := r.URL.Query().Get("owner_type"); v != "" {
		ownerType := WalletType(v)
		filter.OwnerType = &ownerType
	}
	if v := r.URL.Query().Get("owner_id"); v != "" {
		filter.OwnerID = &v
	}
	if v := r.URL.Query().Get("currency"); v != "" {
		filter.Currency = &v
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := WalletStatus(v)
		filter.Status = &status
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

	wallets, total, err := h.service.ListAllWallets(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, wallets, filter.Page, filter.Limit(), total)
}

// GetWalletByID handles getting a wallet by ID (admin).
func (h *Handler) GetWalletByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid wallet ID")
		return
	}

	wallet, err := h.service.GetWalletByID(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, wallet)
}

// GetWalletTransactions handles getting transactions for a wallet by ID (admin).
func (h *Handler) GetWalletTransactions(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	walletID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid wallet ID")
		return
	}

	ownerTypeStr := r.URL.Query().Get("owner_type")
	if ownerTypeStr == "" {
		httputil.BadRequest(w, "owner_type is required")
		return
	}
	ownerType := WalletType(ownerTypeStr)
	if ownerType != WalletTypeCustomer && ownerType != WalletTypeBusiness {
		httputil.BadRequest(w, "invalid owner_type")
		return
	}

	filter := DefaultTransactionFilter()
	if v := r.URL.Query().Get("transaction_type"); v != "" {
		filter.TransactionType = &v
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

	entries, total, err := h.service.GetWalletTransactions(r.Context(), walletID, ownerType, filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, entries, filter.Page, filter.Limit(), total)
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.NotFound(w, "wallet not found")
	case errors.Is(err, ErrAlreadyExists):
		httputil.Conflict(w, "wallet already exists")
	case errors.Is(err, ErrInsufficientBalance):
		httputil.UnprocessableEntity(w, "insufficient balance")
	case errors.Is(err, ErrWalletFrozen):
		httputil.Forbidden(w, "wallet is frozen")
	case errors.Is(err, ErrWalletClosed):
		httputil.Forbidden(w, "wallet is closed")
	case errors.Is(err, ErrLienNotFound):
		httputil.NotFound(w, "lien not found")
	case errors.Is(err, ErrLienAlreadyReleased):
		httputil.Conflict(w, "lien already released")
	case errors.Is(err, ErrLienExpired):
		httputil.Conflict(w, "lien has expired")
	default:
		httputil.PanicInternalError(err)
	}
}
