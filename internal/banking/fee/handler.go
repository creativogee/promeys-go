package fee

import (
	"errors"
	"net/http"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP for fee config (admin) and fee calculation.
type Handler struct {
	service *Service
}

// NewHandler returns a new fee handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// CreateFeeConfig creates a fee config.
func (h *Handler) CreateFeeConfig(w http.ResponseWriter, r *http.Request) {
	var params CreateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}
	config, err := h.service.Create(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Created(w, config)
}

// GetFeeConfig returns a fee config by ID.
func (h *Handler) GetFeeConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "fee config id is required")
		return
	}
	config, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Success(w, config)
}

// ListFeeConfigs returns a paginated list of fee configs (admin finance:list via route middleware).
func (h *Handler) ListFeeConfigs(w http.ResponseWriter, r *http.Request) {
	filter := DefaultFilter()
	if v := r.URL.Query().Get("fee_type"); v != "" {
		ft := FeeType(v)
		filter.FeeType = &ft
	}
	if v := r.URL.Query().Get("country"); v != "" {
		filter.Country = &v
	}
	if v := r.URL.Query().Get("currency"); v != "" {
		filter.Currency = &v
	}
	if v := r.URL.Query().Get("is_active"); v != "" {
		active := v == "true"
		filter.IsActive = &active
	}
	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	configs, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Paginated(w, configs, filter.Page, filter.Limit(), total)
}

// GetGeoZoneFeeConfig returns the active Nigeria geo_zone fee row for Geo Pay subscription pricing.
// Authenticated customers and businesses use this; admin CRUD remains on /fee-configs.
func (h *Handler) GetGeoZoneFeeConfig(w http.ResponseWriter, r *http.Request) {
	ft := FeeTypeGeoZone
	country := "NG"
	active := true
	filter := DefaultFilter()
	filter.FeeType = &ft
	filter.Country = &country
	filter.IsActive = &active
	filter.Page = 1
	filter.PerPage = 1

	configs, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}
	if total == 0 || len(configs) == 0 {
		httputil.NotFound(w, "geo zone fee config not found")
		return
	}
	httputil.Success(w, configs[0])
}

// UpdateFeeConfig updates a fee config.
func (h *Handler) UpdateFeeConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "fee config id is required")
		return
	}
	var params UpdateParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}
	config, err := h.service.Update(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Success(w, config)
}

// DeleteFeeConfig deletes a fee config.
func (h *Handler) DeleteFeeConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "fee config id is required")
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}
	httputil.NoContent(w)
}

// GetFeeConfigHistory returns version history for a fee config.
func (h *Handler) GetFeeConfigHistory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "fee config id is required")
		return
	}
	history, err := h.service.GetHistory(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Success(w, history)
}

// CalculateFee computes fee for the given input.
func (h *Handler) CalculateFee(w http.ResponseWriter, r *http.Request) {
	var input CalculateFeeInput
	if !httputil.BindRequest(w, r, &input) {
		return
	}
	result, err := h.service.CalculateFee(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Success(w, result)
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrConfigNotFound):
		httputil.NotFound(w, "fee config not found")
	case errors.Is(err, ErrConfigAlreadyExists):
		httputil.Conflict(w, "fee config already exists for this type/country/currency")
	case errors.Is(err, ErrNoActiveFeeConfig):
		httputil.NotFound(w, "no active fee config found")
	case errors.Is(err, ErrInvalidCalculationMethod):
		httputil.BadRequest(w, "invalid calculation method")
	default:
		httputil.PanicInternalError(err)
	}
}
