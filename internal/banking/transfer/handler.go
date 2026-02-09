package transfer

import (
	"errors"
	"net/http"

	"github.com/shopspring/decimal"

	"github.com/promeys/promeys-go/internal/operations/notification"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
	idgen "github.com/promeys/promeys-go/internal/platform/id"
)

// Handler handles HTTP requests for transfer operations.
type Handler struct {
	service           *Service
	notificationSvc   *notification.Service
	outbox            notification.OutboxAppender
}

// NewHandler creates a new transfer handler. notificationSvc and/or outbox may be nil to skip post-transfer outbox enqueue.
func NewHandler(service *Service, notificationSvc *notification.Service, outbox notification.OutboxAppender) *Handler {
	return &Handler{
		service:         service,
		notificationSvc: notificationSvc,
		outbox:          outbox,
	}
}

// CreateTransfer handles creating a wallet-to-wallet transfer.
// Sender is always derived from the authenticated user; never from the request body.
func (h *Handler) CreateTransfer(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())

	userType := httputil.GetUserType(r.Context())

	if userID == "" {
		httputil.Unauthorized(w, "")
		return
	}

	if userType != "customer" && userType != "business" {
		httputil.Forbidden(w, "only customers and businesses can initiate transfers")
		return
	}

	var req struct {
		Amount              string         `json:"amount" validate:"required"`
		AccountNumber       string         `json:"account_number"`        // Recipient by NUBAN; use with bank_code
		BankCode            string         `json:"bank_code"`             // Promeys: "001"; required with account_number
		RecipientCustomerID string         `json:"recipient_customer_id"` // Alternative: recipient by customer ID (e.g. from GeoPay)
		RecipientBusinessID string         `json:"recipient_business_id"` // Alternative: recipient by business ID (e.g. from GeoPay)
		Currency            string         `json:"currency"`
		Country             string         `json:"country"`
		Narration           *string        `json:"narration,omitempty"`
		ConsumerReference   *string        `json:"consumer_reference,omitempty"`
		IsGeopay            bool           `json:"is_geopay"`
		GeopayLocation      map[string]any `json:"geopay_location,omitempty"`
		ProductID           *string        `json:"product_id,omitempty"`
	}

	if !httputil.BindRequest(w, r, &req) {
		return
	}

	// Recipient: account_number+bank_code (bank_code required) OR recipient_business_id OR recipient_customer_id (internal, no bank_code)
	byAccount := req.AccountNumber != "" && req.BankCode != ""
	byBusiness := req.RecipientBusinessID != ""
	byCustomer := req.RecipientCustomerID != ""

	if !byAccount && !byBusiness && !byCustomer {
		httputil.BadRequest(w, "provide account_number and bank_code, or recipient_business_id, or recipient_customer_id")
		return
	}

	if (byAccount && byBusiness) || (byAccount && byCustomer) || (byBusiness && byCustomer) {
		httputil.BadRequest(w, "provide only one recipient identifier")
		return
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil || amount.LessThanOrEqual(decimal.Zero) {
		httputil.BadRequest(w, "invalid amount")
		return
	}

	reference := "TRF-" + idgen.New()

	params := CreateTransferParams{
		Amount:            amount,
		Currency:          req.Currency,
		Country:           req.Country,
		Narration:         req.Narration,
		ConsumerReference: req.ConsumerReference,
		IsGeopay:          req.IsGeopay,
		GeopayLocation:    req.GeopayLocation,
		Reference:         reference,
		ProductID:         req.ProductID,
	}

	if byAccount {
		params.AccountNumber = &req.AccountNumber
		params.BankCode = &req.BankCode
	} else if byBusiness {
		params.RecipientBusinessID = &req.RecipientBusinessID
	} else {
		params.RecipientCustomerID = &req.RecipientCustomerID
	}

	if userType == "customer" {
		params.SenderCustomerID = &userID
	} else {
		params.SenderBusinessID = &userID
	}

	if params.Currency == "" {
		params.Currency = "NGN"
	}

	if params.Country == "" {
		params.Country = "NG"
	}

	result, err := h.service.CreateTransfer(r.Context(), params)
	if err != nil {
		h.handleError(w, err)
		return
	}

	if h.notificationSvc != nil && h.outbox != nil {
		if input, err := h.service.BuildTransferNotificationInput(r.Context(), params); err == nil && input != nil {
			_ = EnqueueTransferSuccessPush(r.Context(), h.notificationSvc, h.outbox, input)
		}
	}

	httputil.Success(w, result)
}

// Promeys (001): internal lookup. External banks: NIBSS partner (TODO: with cache for cost savings).
func (h *Handler) LookupAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AccountNumber string `json:"account_number" validate:"required"`
		BankCode      string `json:"bank_code" validate:"required"`
	}

	if !httputil.BindRequest(w, r, &req) {
		return
	}

	result, err := h.service.LookupAccount(r.Context(), req.AccountNumber, req.BankCode)
	if err != nil {
		if errors.Is(err, ErrUnsupportedBankCode) {
			httputil.BadRequest(w, "external bank lookup (NIBSS) not yet implemented; only Promeys (001) supported")
			return
		}
		httputil.PanicInternalError(err)
		return
	}
	httputil.Success(w, result)
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidTransfer):
		httputil.BadRequest(w, "invalid transfer parameters")
	case errors.Is(err, ErrInsufficientBalance):
		httputil.Conflict(w, "insufficient balance")
	case errors.Is(err, ErrPostingFailed):
		httputil.UnprocessableEntity(w, "transfer posting failed")
	case errors.Is(err, ErrAccountNotFound):
		httputil.NotFound(w, "account not found")
	case errors.Is(err, ErrUnsupportedBankCode):
		httputil.BadRequest(w, "unsupported bank code; only Promeys (001) is supported")
	case errors.Is(err, ErrBankCodeRequired):
		httputil.BadRequest(w, "bank_code is required when account_number is provided")
	default:
		httputil.PanicInternalError(err)
	}
}
