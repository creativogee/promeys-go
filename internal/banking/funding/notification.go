package funding

import (
	"context"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/promeys/promeys-go/internal/banking/notifytemplate"
	"github.com/promeys/promeys-go/internal/banking/transaction"
	"github.com/promeys/promeys-go/internal/operations/notification"
)

// FundingSuccessNotifParams is display data for the funding_success push template.
type FundingSuccessNotifParams struct {
	Reference     string
	Amount        decimal.Decimal
	Currency      string
	Channel       string
	Provider      string
	Country       string
	RecipientID   string
	RecipientType string // "customer" | "business"
	Narration     string
}

// BuildFundingSuccessNotifParams loads sender + transaction fields after settlement.
func (s *Service) BuildFundingSuccessNotifParams(ctx context.Context, reference string) (*FundingSuccessNotifParams, error) {
	tx, err := s.transaction.GetByReference(ctx, reference)
	if err != nil {
		return nil, err
	}
	ch := ""
	if tx.Channel != nil {
		ch = *tx.Channel
	}
	prov := ""
	if tx.Provider != nil {
		prov = *tx.Provider
	}
	rt := "customer"
	if tx.SenderType == transaction.OwnerTypeBusiness {
		rt = "business"
	}
	narr := ""
	if tx.Narration != nil {
		narr = *tx.Narration
	}
	return &FundingSuccessNotifParams{
		Reference:     reference,
		Amount:        tx.Amount,
		Currency:      tx.Currency,
		Channel:       ch,
		Provider:      prov,
		Country:       tx.Country,
		RecipientID:   tx.SenderID,
		RecipientType: rt,
		Narration:     narr,
	}, nil
}

func displayChannelForFunding(channel string) string {
	c := strings.ToLower(strings.TrimSpace(channel))
	m := map[string]string{
		"virtual_account": "Bank Transfer",
		"direct_debit":    "Direct Debit",
		"card":            "Card Payment",
		"bank_account":    "Bank Transfer",
	}
	if d, ok := m[c]; ok {
		return d
	}
	if c == "" {
		return "Wallet"
	}
	return c
}

// EnqueueFundingSuccessPush queues funding_success via push.
func EnqueueFundingSuccessPush(ctx context.Context, svc *notification.Service, ob notification.OutboxAppender, p *FundingSuccessNotifParams) error {
	if ob == nil || svc == nil || p == nil || p.RecipientID == "" {
		return nil
	}
	country := p.Country
	if country == "" {
		country = "NG"
	}
	displayCh := displayChannelForFunding(p.Channel)
	narration := p.Narration
	if narration == "" {
		narration = "Wallet funded via " + displayCh
	}
	f, _ := p.Amount.Float64()
	meta := map[string]interface{}{
		"reference":        p.Reference,
		"amount":           f,
		"amount_formatted": notifytemplate.AmountDisplay(p.Amount, p.Currency),
		"currency":         p.Currency,
		"channel":          p.Channel,
		"display_channel":  displayCh,
		"funded_at":        time.Now().Format("Jan 2, 2006, 3:04 PM"),
		"narration":        narration,
	}
	if p.Provider != "" {
		meta["provider"] = p.Provider
	}
	return notification.EnqueuePush(ctx, svc, ob, nil, notification.PushEnqueueParams{
		TemplateName:  "funding_success",
		Country:       country,
		RecipientID:   p.RecipientID,
		RecipientType: p.RecipientType,
		Metadata:      meta,
		Entity:        "funding",
		EntityID:      p.Reference,
		Priority:      "normal",
	})
}
