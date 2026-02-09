package pocket

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/promeys/promeys-go/internal/banking/notifytemplate"
	"github.com/promeys/promeys-go/internal/operations/notification"
)

// PocketFundingNotifParams is display data for pocket_funding_success.
type PocketFundingNotifParams struct {
	Reference          string
	Amount             decimal.Decimal
	Currency           string
	Country            string
	PocketName         string
	PocketBalanceAfter decimal.Decimal
	WalletBalanceAfter decimal.Decimal
	CustomerID         string
	Narration          *string
}

// PocketWithdrawalNotifParams is display data for pocket_withdrawal_success.
type PocketWithdrawalNotifParams struct {
	Reference          string
	Amount             decimal.Decimal
	Currency           string
	Country            string
	PocketName         string
	PocketBalanceAfter decimal.Decimal
	WalletBalanceAfter decimal.Decimal
	CustomerID         string
	Narration          *string
}

func buildPocketMeta(kind string, reference string, amount decimal.Decimal, currency, pocketName string, pocketAfter, walletAfter decimal.Decimal, narration *string) map[string]interface{} {
	f, _ := amount.Float64()
	pf, _ := pocketAfter.Float64()
	wf, _ := walletAfter.Float64()
	meta := map[string]interface{}{
		"reference":                      reference,
		"amount":                         f,
		"amount_formatted":               notifytemplate.AmountDisplay(amount, currency),
		"currency":                       currency,
		"pocket_name":                    pocketName,
		"pocket_balance_after":           pf,
		"pocket_balance_after_formatted": notifytemplate.AmountDisplay(pocketAfter, currency),
		"wallet_balance_after":           wf,
		"wallet_balance_after_formatted": notifytemplate.AmountDisplay(walletAfter, currency),
	}
	if narration != nil && *narration != "" {
		meta["narration"] = *narration
	}
	ts := time.Now().Format("Jan 2, 2006, 3:04 PM")
	if kind == "withdraw" {
		meta["withdrawn_at"] = ts
	} else {
		meta["funded_at"] = ts
	}
	return meta
}

// EnqueuePocketFundingSuccessPush queues pocket_funding_success via push.
func EnqueuePocketFundingSuccessPush(ctx context.Context, svc *notification.Service, ob notification.OutboxAppender, p *PocketFundingNotifParams) error {
	if ob == nil || svc == nil || p == nil || p.CustomerID == "" {
		return nil
	}
	country := p.Country
	if country == "" {
		country = "NG"
	}
	meta := buildPocketMeta("fund", p.Reference, p.Amount, p.Currency, p.PocketName, p.PocketBalanceAfter, p.WalletBalanceAfter, p.Narration)
	return notification.EnqueuePush(ctx, svc, ob, nil, notification.PushEnqueueParams{
		TemplateName:  "pocket_funding_success",
		Country:       country,
		RecipientID:   p.CustomerID,
		RecipientType: "customer",
		Metadata:      meta,
		Entity:        "pocket",
		EntityID:      p.Reference,
		Priority:      "normal",
	})
}

// EnqueuePocketWithdrawalSuccessPush queues pocket_withdrawal_success via push.
func EnqueuePocketWithdrawalSuccessPush(ctx context.Context, svc *notification.Service, ob notification.OutboxAppender, p *PocketWithdrawalNotifParams) error {
	if ob == nil || svc == nil || p == nil || p.CustomerID == "" {
		return nil
	}
	country := p.Country
	if country == "" {
		country = "NG"
	}
	meta := buildPocketMeta("withdraw", p.Reference, p.Amount, p.Currency, p.PocketName, p.PocketBalanceAfter, p.WalletBalanceAfter, p.Narration)
	return notification.EnqueuePush(ctx, svc, ob, nil, notification.PushEnqueueParams{
		TemplateName:  "pocket_withdrawal_success",
		Country:       country,
		RecipientID:   p.CustomerID,
		RecipientType: "customer",
		Metadata:      meta,
		Entity:        "pocket",
		EntityID:      p.Reference,
		Priority:      "normal",
	})
}
