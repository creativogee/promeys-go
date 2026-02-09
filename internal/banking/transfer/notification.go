package transfer

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/promeys/promeys-go/internal/banking/notifytemplate"
	"github.com/promeys/promeys-go/internal/operations/notification"
)

// TransferNotificationInput is display data for the recipient transfer_success push template.
type TransferNotificationInput struct {
	RecipientID   string
	RecipientType string // "customer" | "business"
	Country       string
	Currency      string
	Amount        decimal.Decimal
	Reference     string
	Narration     *string
	SenderName    string
	SenderPhone   string
}

// BuildTransferNotificationInput loads sender display fields and recipient ids for enqueueing transfer_success.
func (s *Service) BuildTransferNotificationInput(ctx context.Context, params CreateTransferParams) (*TransferNotificationInput, error) {
	var recID string
	var recType string
	switch {
	case params.RecipientCustomerID != nil && *params.RecipientCustomerID != "":
		recID = *params.RecipientCustomerID
		recType = "customer"
	case params.RecipientBusinessID != nil && *params.RecipientBusinessID != "":
		recID = *params.RecipientBusinessID
		recType = "business"
	default:
		return nil, fmt.Errorf("recipient not resolved")
	}

	name, phone, err := s.lookupSenderDisplay(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("sender display: %w", err)
	}

	return &TransferNotificationInput{
		RecipientID:   recID,
		RecipientType: recType,
		Country:       params.Country,
		Currency:      params.Currency,
		Amount:        params.Amount,
		Reference:     params.Reference,
		Narration:     params.Narration,
		SenderName:    name,
		SenderPhone:   phone,
	}, nil
}

func (s *Service) lookupSenderDisplay(ctx context.Context, params CreateTransferParams) (name string, phone string, err error) {
	if params.SenderCustomerID != nil && *params.SenderCustomerID != "" {
		var fn, ln sql.NullString
		var pn string
		err = s.db.QueryRowContext(ctx, `
			SELECT COALESCE(first_name, ''), COALESCE(last_name, ''), phone_number
			FROM customer WHERE id = $1
		`, *params.SenderCustomerID).Scan(&fn, &ln, &pn)

		if err != nil {
			return "", "", fmt.Errorf("lookup sender customer: %w", err)
		}

		name = strings.TrimSpace(fn.String + " " + ln.String)

		if name == "" {
			name = "Someone"
		}

		return name, pn, nil
	}

	if params.SenderBusinessID != nil && *params.SenderBusinessID != "" {
		var n, pn string
		err = s.db.QueryRowContext(ctx, `
			SELECT name, phone_number FROM business WHERE id = $1
		`, *params.SenderBusinessID).Scan(&n, &pn)

		if err != nil {
			return "", "", fmt.Errorf("lookup sender business: %w", err)
		}

		if strings.TrimSpace(n) == "" {
			n = "Someone"
		}

		return n, pn, nil
	}

	return "", "", fmt.Errorf("no sender")
}

// EnqueueTransferSuccessPush queues transfer_success via push.
func EnqueueTransferSuccessPush(ctx context.Context, svc *notification.Service, outbox notification.OutboxAppender, in *TransferNotificationInput) error {
	if outbox == nil || svc == nil || in == nil {
		return nil
	}
	return notification.EnqueuePush(ctx, svc, outbox, nil, notification.PushEnqueueParams{
		TemplateName:  "transfer_success",
		Country:       in.Country,
		RecipientID:   in.RecipientID,
		RecipientType: in.RecipientType,
		Metadata:      transferMustacheMetadata(in),
		Entity:        "transfer",
		EntityID:      in.Reference,
		Priority:      "normal",
	})
}

func transferMustacheMetadata(in *TransferNotificationInput) map[string]interface{} {
	f, _ := in.Amount.Float64()
	m := map[string]interface{}{
		"reference":        in.Reference,
		"amount":           f,
		"amount_formatted": notifytemplate.AmountDisplay(in.Amount, in.Currency),
		"currency":         in.Currency,
		"sender_name":      in.SenderName,
		"transferred_at":   time.Now().Format("Jan 2, 2006, 3:04 PM"),
	}
	if strings.TrimSpace(in.SenderPhone) != "" {
		m["sender_phone"] = in.SenderPhone
	}
	if in.Narration != nil && *in.Narration != "" {
		m["narration"] = *in.Narration
	}
	return m
}
