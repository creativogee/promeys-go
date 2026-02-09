package sponsor

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// Handler handles HTTP requests for sponsor operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new sponsor handler.
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// --- Sponsor Handlers ---

// CreateSponsor handles creating a new sponsor.
func (h *Handler) CreateSponsor(w http.ResponseWriter, r *http.Request) {
	var params CreateSponsorParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	// Validate required fields
	if params.Code == "" {
		httputil.BadRequest(w, "code is required")
		return
	}
	if params.Name == "" {
		httputil.BadRequest(w, "name is required")
		return
	}
	if params.Country == "" {
		httputil.BadRequest(w, "country is required")
		return
	}
	if params.APIBaseURL == "" {
		httputil.BadRequest(w, "api_base_url is required")
		return
	}

	sponsor, err := h.service.CreateSponsor(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, sponsor)
}

// GetSponsor handles getting a sponsor by ID.
func (h *Handler) GetSponsor(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if idStr == "" {
		httputil.BadRequest(w, "id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid id")
		return
	}

	sponsor, err := h.service.GetSponsor(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, sponsor)
}

// ListSponsors handles listing sponsors.
func (h *Handler) ListSponsors(w http.ResponseWriter, r *http.Request) {
	filter := h.parseSponsorFilter(r)

	sponsors, total, err := h.service.ListSponsors(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, sponsors, filter.Page, filter.Limit(), total)
}

// UpdateSponsor handles updating a sponsor.
func (h *Handler) UpdateSponsor(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if idStr == "" {
		httputil.BadRequest(w, "id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid id")
		return
	}

	var params UpdateSponsorParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	sponsor, err := h.service.UpdateSponsor(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, sponsor)
}

// ActivateSponsor handles activating a sponsor.
func (h *Handler) ActivateSponsor(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if idStr == "" {
		httputil.BadRequest(w, "id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid id")
		return
	}

	if err := h.service.ActivateSponsor(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "sponsor activated"})
}

// DeactivateSponsor handles deactivating a sponsor.
func (h *Handler) DeactivateSponsor(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if idStr == "" {
		httputil.BadRequest(w, "id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid id")
		return
	}

	if err := h.service.DeactivateSponsor(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "sponsor deactivated"})
}

// --- Nostro Account Handlers ---

// CreateNostroAccount handles creating a new nostro account.
func (h *Handler) CreateNostroAccount(w http.ResponseWriter, r *http.Request) {
	sponsorIDStr := r.PathValue("id")
	if sponsorIDStr == "" {
		httputil.BadRequest(w, "sponsor id is required")
		return
	}

	sponsorID, err := strconv.ParseInt(sponsorIDStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid sponsor id")
		return
	}

	var params CreateNostroAccountParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	params.SponsorID = sponsorID

	// Validate required fields
	if params.SponsorAccountCode == "" {
		httputil.BadRequest(w, "sponsor_account_code is required")
		return
	}
	if params.AccountNumber == "" {
		httputil.BadRequest(w, "account_number is required")
		return
	}
	if params.Name == "" {
		httputil.BadRequest(w, "name is required")
		return
	}
	if params.Type == "" {
		httputil.BadRequest(w, "type is required")
		return
	}
	if params.Currency == "" {
		httputil.BadRequest(w, "currency is required")
		return
	}

	account, err := h.service.CreateNostroAccount(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Created(w, account)
}

// GetNostroAccount handles getting a nostro account by ID.
func (h *Handler) GetNostroAccount(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if idStr == "" {
		httputil.BadRequest(w, "id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid id")
		return
	}

	account, err := h.service.GetNostroAccount(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, account)
}

// ListNostroAccounts handles listing nostro accounts for a sponsor.
func (h *Handler) ListNostroAccounts(w http.ResponseWriter, r *http.Request) {
	sponsorIDStr := r.PathValue("id")
	if sponsorIDStr == "" {
		httputil.BadRequest(w, "sponsor id is required")
		return
	}

	sponsorID, err := strconv.ParseInt(sponsorIDStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid sponsor id")
		return
	}

	accounts, err := h.service.ListNostroAccounts(r.Context(), sponsorID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, accounts)
}

// UpdateNostroAccount handles updating a nostro account.
func (h *Handler) UpdateNostroAccount(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if idStr == "" {
		httputil.BadRequest(w, "id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid id")
		return
	}

	var params UpdateNostroAccountParams
	if !httputil.BindRequest(w, r, &params) {
		return
	}

	account, err := h.service.UpdateNostroAccount(r.Context(), id, params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, account)
}

// SetPrimaryNostroAccount handles setting a nostro account as primary.
func (h *Handler) SetPrimaryNostroAccount(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if idStr == "" {
		httputil.BadRequest(w, "id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid id")
		return
	}

	if err := h.service.SetPrimaryNostroAccount(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, map[string]string{"message": "nostro account set as primary"})
}

// --- Instruction Handlers ---

// GetInstruction handles getting an instruction by ID.
func (h *Handler) GetInstruction(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	if idStr == "" {
		httputil.BadRequest(w, "id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httputil.BadRequest(w, "invalid id")
		return
	}

	instruction, err := h.service.GetInstruction(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Success(w, instruction)
}

// ListInstructions handles listing instructions.
func (h *Handler) ListInstructions(w http.ResponseWriter, r *http.Request) {
	filter := h.parseInstructionFilter(r)

	instructions, total, err := h.service.ListInstructions(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httputil.Paginated(w, instructions, filter.Page, filter.Limit(), total)
}

// --- Helper Methods ---

func (h *Handler) parseSponsorFilter(r *http.Request) SponsorFilter {
	filter := DefaultSponsorFilter()

	if v := r.URL.Query().Get("country"); v != "" {
		filter.Country = &v
	}
	if v := r.URL.Query().Get("is_active"); v != "" {
		if active, err := strconv.ParseBool(v); err == nil {
			filter.IsActive = &active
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

	return filter
}

func (h *Handler) parseInstructionFilter(r *http.Request) InstructionFilter {
	filter := DefaultInstructionFilter()

	if v := r.URL.Query().Get("sponsor_id"); v != "" {
		if sponsorID, err := strconv.ParseInt(v, 10, 64); err == nil {
			filter.SponsorID = &sponsorID
		}
	}
	if v := r.URL.Query().Get("status"); v != "" {
		filter.Status = &v
	}
	if v := r.URL.Query().Get("instruction_type"); v != "" {
		filter.InstructionType = &v
	}
	if v := r.URL.Query().Get("transaction_id"); v != "" {
		filter.TransactionID = &v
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

	return filter
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrSponsorNotFound):
		httputil.NotFound(w, "sponsor not found")
	case errors.Is(err, ErrDuplicateSponsorCode):
		httputil.Conflict(w, "duplicate sponsor code")
	case errors.Is(err, ErrSponsorInactive):
		httputil.UnprocessableEntity(w, "sponsor is inactive")
	case errors.Is(err, ErrNostroAccountNotFound):
		httputil.NotFound(w, "nostro account not found")
	case errors.Is(err, ErrDuplicateNostroAccount):
		httputil.Conflict(w, "duplicate nostro account code")
	case errors.Is(err, ErrNostroAccountInactive):
		httputil.UnprocessableEntity(w, "nostro account is inactive")
	case errors.Is(err, ErrInstructionNotFound):
		httputil.NotFound(w, "instruction not found")
	case errors.Is(err, ErrDuplicateInstruction):
		httputil.Conflict(w, "duplicate instruction reference")
	case errors.Is(err, ErrInvalidInstructionStatus):
		httputil.UnprocessableEntity(w, "invalid instruction status transition")
	case errors.Is(err, ErrInstructionAlreadyCompleted):
		httputil.Conflict(w, "instruction already completed")
	case errors.Is(err, ErrInstructionAlreadyFailed):
		httputil.Conflict(w, "instruction already failed")
	default:
		httputil.PanicInternalError(err)
	}
}
