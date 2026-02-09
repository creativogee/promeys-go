package discovery

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/promeys/promeys-go/internal/operations"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for discovery operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new discovery handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// Search handles hybrid business search (authenticated).
func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())
	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	params := operations.DiscoverySearchParams{
		Query: r.URL.Query().Get("q"),
	}
	if v := r.URL.Query().Get("location"); v != "" {
		params.Location = v
	}
	if v := r.URL.Query().Get("category"); v != "" {
		params.Category = v
	}
	params.Page = httputil.QueryParamInt(r, "page", 1)
	params.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	resp, err := h.service.Search(r.Context(), userID, userType, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, resp.Results, resp.Page, resp.PerPage, resp.Total)
}

// ListActiveFeatured handles listing active featured businesses (public).
func (h *Handler) ListActiveFeatured(w http.ResponseWriter, r *http.Request) {
	featured, err := h.service.ListActiveFeatured(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, featured)
}

// DiscoverAtLocation handles GET ?latitude=&longitude= — businesses whose polygon contains the point (authenticated).
func (h *Handler) DiscoverAtLocation(w http.ResponseWriter, r *http.Request) {
	if httputil.GetUserID(r.Context()) == "" {
		httputil.Unauthorized(w, "")
		return
	}
	latStr := r.URL.Query().Get("latitude")
	lngStr := r.URL.Query().Get("longitude")
	if latStr == "" || lngStr == "" {
		httputil.BadRequest(w, "latitude and longitude are required")
		return
	}
	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid latitude")
		return
	}
	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid longitude")
		return
	}
	rows, err := h.service.DiscoverAtLocation(r.Context(), lat, lng)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httputil.Success(w, rows)
}

// GetTopBusinesses handles getting top businesses (public).
func (h *Handler) GetTopBusinesses(w http.ResponseWriter, r *http.Request) {
	filter := DefaultTopBusinessFilter()

	if v := r.URL.Query().Get("date"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			filter.Date = &t
		}
	}

	filter.Limit = httputil.QueryParamInt(r, "limit", 10)

	businesses, err := h.service.GetTopBusinesses(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, businesses)
}

// LogPopularity handles logging a popularity event (authenticated).
func (h *Handler) LogPopularity(w http.ResponseWriter, r *http.Request) {
	var params LogPopularityParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Get customer ID from context if available
	userID := httputil.GetUserID(r.Context())
	userType := httputil.GetUserType(r.Context())
	if userType == "customer" && params.CustomerID == nil {
		params.CustomerID = &userID
	}

	if err := h.service.LogPopularity(r.Context(), params); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// CreateFeatured handles creating a featured business (admin).
func (h *Handler) CreateFeatured(w http.ResponseWriter, r *http.Request) {
	var params CreateFeaturedParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	fb, err := h.service.CreateFeatured(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, fb)
}

// ListFeatured handles listing featured businesses (admin).
func (h *Handler) ListFeatured(w http.ResponseWriter, r *http.Request) {
	filter := DefaultFeaturedFilter()

	if v := r.URL.Query().Get("is_active"); v != "" {
		isActive := v == "true"
		filter.IsActive = &isActive
	}

	filter.Page = httputil.QueryParamInt(r, "page", 1)
	filter.PerPage = httputil.QueryParamInt(r, "per_page", 20)

	featured, total, err := h.service.ListFeatured(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, featured, filter.Page, filter.Limit(), total)
}

// GetFeatured handles getting a featured business by ID (admin).
func (h *Handler) GetFeatured(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "featured business id is required")
		return
	}

	fb, err := h.service.GetFeatured(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, fb)
}

// UpdateFeatured handles updating a featured business (admin).
func (h *Handler) UpdateFeatured(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "featured business id is required")
		return
	}

	var params UpdateFeaturedParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	fb, err := h.service.UpdateFeatured(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, fb)
}

// DeleteFeatured handles deleting a featured business (admin).
func (h *Handler) DeleteFeatured(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httputil.BadRequest(w, "featured business id is required")
		return
	}

	if err := h.service.DeleteFeatured(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.NoContent(w)
}

// CalculateTopBusinesses handles triggering top business calculation (admin).
func (h *Handler) CalculateTopBusinesses(w http.ResponseWriter, r *http.Request) {
	var params struct {
		Date  *string `json:"date,omitempty"`
		Limit int     `json:"limit"`
	}

	if !httputil.BindRequest(w, r, &params) {
		return
	}

	date := time.Now().Truncate(24 * time.Hour)
	if params.Date != nil {
		if t, err := time.Parse("2006-01-02", *params.Date); err == nil {
			date = t
		}
	}

	limit := params.Limit
	if limit <= 0 {
		limit = 100
	}

	if err := h.service.CalculateTopBusinesses(r.Context(), date, limit); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]interface{}{
		"message": "top businesses calculated",
		"date":    date.Format("2006-01-02"),
		"limit":   limit,
	})
}

// handleError maps domain errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrFeaturedNotFound):
		httputil.NotFound(w, "featured business not found")
	case errors.Is(err, ErrFeaturedAlreadyExists):
		httputil.Conflict(w, "business is already featured")
	case errors.Is(err, ErrTopBusinessNotFound):
		httputil.NotFound(w, "top business ranking not found")
	case errors.Is(err, ErrEmptyQuery):
		httputil.BadRequest(w, "q is required")
	default:
		httputil.PanicInternalError(err)
	}
}
