package fundingmethod

import (
	"context"
	"errors"
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/virtualaccount"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// VirtualAccountCreator creates a virtual_account record when a permanent VA funding method is created.
type VirtualAccountCreator interface {
	CreateVirtualAccountForFundingMethod(ctx context.Context, fm *FundingMethod, dva *virtualaccount.CreateForFundingMethodResult) error
}

// Handler handles HTTP requests for funding method operations.
type Handler struct {
	service    *Service
	vaProvider virtualaccount.Provider
	vaCreator  VirtualAccountCreator
}

// NewHandler creates a new funding method handler.
func NewHandler(service *Service, vaProvider virtualaccount.Provider, vaCreator VirtualAccountCreator) *Handler {
	return &Handler{
		service:    service,
		vaProvider: vaProvider,
		vaCreator:  vaCreator,
	}
}

// CreateCustomerFundingMethod handles creating a funding method for a customer.
func (h *Handler) CreateCustomerFundingMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var params CreateFundingMethodParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	params.OwnerID = userID
	params.OwnerType = OwnerTypeCustomer

	fm, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// For VA funding method: if permanent, partner bank issues account_number; otherwise dynamic VA per initiate
	if params.Type == MethodTypeVirtualAccount && h.vaProvider != nil && params.Permanent != nil && *params.Permanent {
		dva, err := h.vaProvider.CreateForFundingMethod(r.Context(), virtualaccount.CreateForFundingMethodParams{
			FundingMethodID: fm.ID,
			OwnerID:         userID,
			OwnerType:       string(OwnerTypeCustomer),
			Currency:        params.Currency,
			Country:         params.Country,
			AccountName:     "Promeys/Virtual Account",
			Provider:        fm.Provider,
		})
		if err != nil {
			httputil.PanicInternalError(err)
		}
		fm, err = h.service.Update(r.Context(), fm.ID, UpdateFundingMethodParams{
			AccountNumber: &dva.AccountNumber,
			AccountName:   &dva.AccountName,
			BankName:      &dva.BankName,
			BankCode:      &dva.BankCode,
		})
		if err != nil {
			httputil.PanicInternalError(err)
		}
		if h.vaCreator != nil {
			if err := h.vaCreator.CreateVirtualAccountForFundingMethod(r.Context(), fm, dva); err != nil {
				h.handleVACreatorError(w, err)
				return
			}
		}
	}

	httputil.Created(w, fm)
}

// CreateBusinessFundingMethod handles creating a funding method for a business.
func (h *Handler) CreateBusinessFundingMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	var params CreateFundingMethodParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	params.OwnerID = userID
	params.OwnerType = OwnerTypeBusiness

	fm, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	// For VA funding method: if permanent, partner bank issues account_number; otherwise dynamic VA per initiate
	if params.Type == MethodTypeVirtualAccount && h.vaProvider != nil && params.Permanent != nil && *params.Permanent {
		dva, err := h.vaProvider.CreateForFundingMethod(r.Context(), virtualaccount.CreateForFundingMethodParams{
			FundingMethodID: fm.ID,
			OwnerID:         userID,
			OwnerType:       string(OwnerTypeBusiness),
			Currency:        params.Currency,
			Country:         params.Country,
			AccountName:     "Promeys/Virtual Account",
			Provider:        fm.Provider,
		})
		if err != nil {
			httputil.PanicInternalError(err)
		}
		fm, err = h.service.Update(r.Context(), fm.ID, UpdateFundingMethodParams{
			AccountNumber: &dva.AccountNumber,
			AccountName:   &dva.AccountName,
			BankName:      &dva.BankName,
			BankCode:      &dva.BankCode,
		})
		if err != nil {
			httputil.PanicInternalError(err)
		}
		if h.vaCreator != nil {
			if err := h.vaCreator.CreateVirtualAccountForFundingMethod(r.Context(), fm, dva); err != nil {
				h.handleVACreatorError(w, err)
				return
			}
		}
	}

	httputil.Created(w, fm)
}

// GetCustomerFundingMethod handles getting a funding method for a customer.
func (h *Handler) GetCustomerFundingMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "funding method id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), id, userID, OwnerTypeCustomer); err != nil {
		h.handleError(w, err)
		return
	}

	fm, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, fm)
}

// GetBusinessFundingMethod handles getting a funding method for a business.
func (h *Handler) GetBusinessFundingMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "funding method id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), id, userID, OwnerTypeBusiness); err != nil {
		h.handleError(w, err)
		return
	}

	fm, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, fm)
}

// ListCustomerFundingMethods handles listing funding methods for a customer.
func (h *Handler) ListCustomerFundingMethods(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultFilter()
	filter.OwnerID = &userID
	ownerType := OwnerTypeCustomer
	filter.OwnerType = &ownerType

	if v := r.URL.Query().Get("type"); v != "" {
		methodType := MethodType(v)
		filter.Type = &methodType
	}

	if v := r.URL.Query().Get("status"); v != "" {
		status := MethodStatus(v)
		filter.Status = &status
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	methods, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, methods, filter.Page, filter.Limit(), total)
}

// ListBusinessFundingMethods handles listing funding methods for a business.
func (h *Handler) ListBusinessFundingMethods(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	filter := DefaultFilter()
	filter.OwnerID = &userID
	ownerType := OwnerTypeBusiness
	filter.OwnerType = &ownerType

	if v := r.URL.Query().Get("type"); v != "" {
		methodType := MethodType(v)
		filter.Type = &methodType
	}
	if v := r.URL.Query().Get("status"); v != "" {
		status := MethodStatus(v)
		filter.Status = &status
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	methods, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, methods, filter.Page, filter.Limit(), total)
}

// UpdateCustomerFundingMethod handles updating a funding method for a customer.
func (h *Handler) UpdateCustomerFundingMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "funding method id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), id, userID, OwnerTypeCustomer); err != nil {
		h.handleError(w, err)
		return
	}

	var params UpdateFundingMethodParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	fm, err := h.service.Update(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, fm)
}

// UpdateBusinessFundingMethod handles updating a funding method for a business.
func (h *Handler) UpdateBusinessFundingMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "funding method id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), id, userID, OwnerTypeBusiness); err != nil {
		h.handleError(w, err)
		return
	}

	var params UpdateFundingMethodParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	fm, err := h.service.Update(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, fm)
}

// DeleteCustomerFundingMethod handles deleting a funding method for a customer.
func (h *Handler) DeleteCustomerFundingMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "funding method id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), id, userID, OwnerTypeCustomer); err != nil {
		h.handleError(w, err)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// DeleteBusinessFundingMethod handles deleting a funding method for a business.
func (h *Handler) DeleteBusinessFundingMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "funding method id is required")
		return
	}

	// Validate ownership
	if err := h.service.ValidateOwnership(r.Context(), id, userID, OwnerTypeBusiness); err != nil {
		h.handleError(w, err)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// SetCustomerDefaultFundingMethod handles setting a default funding method for a customer.
func (h *Handler) SetCustomerDefaultFundingMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "funding method id is required")
		return
	}

	fm, err := h.service.SetDefault(r.Context(), id, userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, fm)
}

// SetBusinessDefaultFundingMethod handles setting a default funding method for a business.
func (h *Handler) SetBusinessDefaultFundingMethod(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "funding method id is required")
		return
	}

	fm, err := h.service.SetDefault(r.Context(), id, userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, fm)
}

// handleVACreatorError maps errors from CreateVirtualAccountForFundingMethod.
func (h *Handler) handleVACreatorError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrPermanentVAAlreadyExists):
		httputil.UnprocessableEntity(w,
			"This wallet already has a permanent virtual account for this payment provider. Only one is allowed per wallet.")
	default:
		httputil.PanicInternalError(err)
	}
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrFundingMethodNotFound):
		httputil.NotFound(w, "funding method not found")
	case errors.Is(err, ErrFundingMethodExpired):
		httputil.BadRequest(w, "funding method has expired")
	case errors.Is(err, ErrFundingMethodInactive):
		httputil.BadRequest(w, "funding method is inactive")
	case errors.Is(err, ErrUnauthorized):
		httputil.NotFound(w, "funding method not found")
	case errors.Is(err, ErrCannotDeleteDefault):
		httputil.Conflict(w, "cannot delete default funding method")
	case errors.Is(err, ErrInvalidExpiryDate):
		httputil.BadRequest(w, "invalid expiry date")
	default:
		httputil.PanicInternalError(err)
	}
}
