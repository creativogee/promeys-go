package token

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/promeys/promeys-go/internal/banking/notifytemplate"
	"github.com/promeys/promeys-go/internal/operations/notification"
)

// EnqueueRedemptionApproval notifies the token sender to approve a redemption request.
// This is the only token flow that uses both in-app and push.
func EnqueueRedemptionApproval(ctx context.Context, svc *notification.Service, ob notification.OutboxAppender, p RedemptionApprovalNotifParams) error {
	if ob == nil || svc == nil || p.SenderID == "" {
		return nil
	}
	country := p.Country
	if country == "" {
		country = "NG"
	}
	f, _ := p.Amount.Float64()
	now := time.Now()
	exp := now.Add(5 * time.Minute)
	meta := map[string]interface{}{
		"token_id":         p.TokenID,
		"token_code":       p.TokenCode,
		"amount":           f,
		"amount_formatted": notifytemplate.AmountDisplay(p.Amount, p.Currency),
		"currency":         p.Currency,
		"recipient_id":     p.RequesterID,
		"recipient_name":   p.RequesterName,
		"requested_at":     now.Format("Jan 2, 2006, 3:04 PM"),
		"expires_at":       exp.Format("Jan 2, 2006, 3:04 PM"),
		"token_request_id": p.TokenRequestID,
	}
	if p.RequesterPhone != "" {
		meta["recipient_phone"] = p.RequesterPhone
	}

	// Send in-app notification
	if err := notification.EnqueueInApp(ctx, svc, ob, nil, notification.InAppEnqueueParams{
		TemplateName:  "token_redemption_approval_request",
		Country:       country,
		RecipientID:   p.SenderID,
		RecipientType: "customer",
		Metadata:      meta,
		Entity:        "token_request",
		EntityID:      p.TokenRequestID,
	}); err != nil {
		return err
	}

	// Also send push notification for immediate delivery
	return notification.EnqueuePush(ctx, svc, ob, nil, notification.PushEnqueueParams{
		TemplateName:  "token_redemption_approval_request",
		Country:       country,
		RecipientID:   p.SenderID,
		RecipientType: "customer",
		Metadata:      meta,
		Entity:        "token_request",
		EntityID:      p.TokenRequestID,
		Priority:      "high",
	})
}

// RedemptionApprovalNotifParams is data for token_redemption_approval_request.
type RedemptionApprovalNotifParams struct {
	TokenID        string
	TokenCode      string
	TokenRequestID string
	SenderID       string
	RequesterID    string
	RequesterName  string
	RequesterPhone string
	Amount         decimal.Decimal
	Currency       string
	Country        string
}

// EnqueueRedemptionSuccessPush notifies the recipient that a token was redeemed (push only).
func EnqueueRedemptionSuccessPush(ctx context.Context, svc *notification.Service, ob notification.OutboxAppender, p RedemptionSuccessNotifParams) error {
	if ob == nil || svc == nil || p.RecipientID == "" {
		return nil
	}
	country := p.Country
	if country == "" {
		country = "NG"
	}
	f, _ := p.Amount.Float64()
	meta := map[string]interface{}{
		"token_id":         p.TokenID,
		"token_code":       p.TokenCode,
		"amount":           f,
		"amount_formatted": notifytemplate.AmountDisplay(p.Amount, p.Currency),
		"currency":         p.Currency,
		"sender_name":      p.SenderName,
		"recipient_name":   p.RecipientName,
		"redeemed_at":      time.Now().Format("Jan 2, 2006, 3:04 PM"),
	}
	if p.SenderPhone != "" {
		meta["sender_phone"] = p.SenderPhone
	}
	if p.RecipientPhone != "" {
		meta["recipient_phone"] = p.RecipientPhone
	}
	if p.Reference != "" {
		meta["reference"] = p.Reference
	}
	return notification.EnqueuePush(ctx, svc, ob, nil, notification.PushEnqueueParams{
		TemplateName:  "token_redemption_success",
		Country:       country,
		RecipientID:   p.RecipientID,
		RecipientType: p.RecipientType,
		Metadata:      meta,
		Entity:        "token",
		EntityID:      p.TokenID,
		Priority:      "normal",
	})
}

// RedemptionSuccessNotifParams is data for token_redemption_success.
type RedemptionSuccessNotifParams struct {
	TokenID        string
	TokenCode      string
	Amount         decimal.Decimal
	Currency       string
	Country        string
	SenderName     string
	SenderPhone    string
	RecipientID    string
	RecipientType  string // "customer" | "business"
	RecipientName  string
	RecipientPhone string
	Reference      string
}

// EnqueueRedemptionRejectionPush notifies the recipient that a redemption was rejected (push).
func EnqueueRedemptionRejectionPush(ctx context.Context, svc *notification.Service, ob notification.OutboxAppender, p RedemptionRejectionNotifParams) error {
	if ob == nil || svc == nil || p.RecipientID == "" {
		return nil
	}
	country := p.Country
	if country == "" {
		country = "NG"
	}
	f, _ := p.Amount.Float64()
	meta := map[string]interface{}{
		"token_id":         p.TokenID,
		"token_code":       p.TokenCode,
		"amount":           f,
		"amount_formatted": notifytemplate.AmountDisplay(p.Amount, p.Currency),
		"currency":         p.Currency,
		"sender_name":      p.SenderName,
		"rejected_at":      time.Now().Format("Jan 2, 2006, 3:04 PM"),
		"token_request_id": p.TokenRequestID,
	}
	if p.SenderPhone != "" {
		meta["sender_phone"] = p.SenderPhone
	}
	if p.RejectionReason != nil && *p.RejectionReason != "" {
		meta["rejection_reason"] = *p.RejectionReason
	}
	return notification.EnqueuePush(ctx, svc, ob, nil, notification.PushEnqueueParams{
		TemplateName:  "token_redemption_rejection",
		Country:       country,
		RecipientID:   p.RecipientID,
		RecipientType: p.RecipientType,
		Metadata:      meta,
		Entity:        "token_request",
		EntityID:      p.TokenRequestID,
		Priority:      "high",
	})
}

// RedemptionRejectionNotifParams is data for token_redemption_rejection.
type RedemptionRejectionNotifParams struct {
	TokenID         string
	TokenCode       string
	TokenRequestID  string
	Amount          decimal.Decimal
	Currency        string
	Country         string
	SenderName      string
	SenderPhone     string
	RecipientID     string
	RecipientType   string
	RejectionReason *string
}

// TokenCreatedHoldNotifParams is data for token_created_hold notification.
type TokenCreatedHoldNotifParams struct {
	TokenID       string
	TokenCode     string
	SenderID      string
	Amount        decimal.Decimal
	Currency      string
	Country       string
	LienReference string
	ExpiresAt     time.Time
}

// EnqueueTokenCreatedHold notifies the sender that a token has been created and funds are on hold (push only).
func EnqueueTokenCreatedHold(ctx context.Context, svc *notification.Service, ob notification.OutboxAppender, p TokenCreatedHoldNotifParams) error {
	if ob == nil || svc == nil || p.SenderID == "" {
		return nil
	}
	country := p.Country
	if country == "" {
		country = "NG"
	}

	meta := map[string]interface{}{
		"token_id":         p.TokenID,
		"token_code":       p.TokenCode,
		"amount":           p.Amount.String(), // Decimal string for precision
		"amount_formatted": notifytemplate.AmountDisplay(p.Amount, p.Currency),
		"currency":         p.Currency,
		"lien_reference":   p.LienReference,
		"expires_at":       p.ExpiresAt.Format("Jan 2, 2006, 3:04 PM"),
	}

	return notification.EnqueuePush(ctx, svc, ob, nil, notification.PushEnqueueParams{
		TemplateName:  "token_created_hold",
		Country:       country,
		RecipientID:   p.SenderID,
		RecipientType: "customer",
		Metadata:      meta,
		Entity:        "token",
		EntityID:      p.TokenID,
		Priority:      "normal",
	})
}

// TokenCancelledNotifParams is data for token_cancelled notification.
type TokenCancelledNotifParams struct {
	TokenID   string
	TokenCode string
	SenderID  string
	Amount    decimal.Decimal
	Currency  string
	Country   string
}

// EnqueueTokenCancelled notifies the sender that a token has been cancelled and funds released (push only).
func EnqueueTokenCancelled(ctx context.Context, svc *notification.Service, ob notification.OutboxAppender, p TokenCancelledNotifParams) error {
	if ob == nil || svc == nil || p.SenderID == "" {
		return nil
	}
	country := p.Country
	if country == "" {
		country = "NG"
	}

	meta := map[string]interface{}{
		"token_id":         p.TokenID,
		"token_code":       p.TokenCode,
		"amount":           p.Amount.String(), // Decimal string for precision
		"amount_formatted": notifytemplate.AmountDisplay(p.Amount, p.Currency),
		"currency":         p.Currency,
		"cancelled_at":     time.Now().Format("Jan 2, 2006, 3:04 PM"),
	}

	return notification.EnqueuePush(ctx, svc, ob, nil, notification.PushEnqueueParams{
		TemplateName:  "token_cancelled",
		Country:       country,
		RecipientID:   p.SenderID,
		RecipientType: "customer",
		Metadata:      meta,
		Entity:        "token",
		EntityID:      p.TokenID,
		Priority:      "normal",
	})
}

// TokenExpiredNotifParams is data for token_expired notification.
type TokenExpiredNotifParams struct {
	TokenID   string
	TokenCode string
	SenderID  string
	Amount    decimal.Decimal
	Currency  string
	Country   string
}

// EnqueueTokenExpired notifies the sender that a token has expired and funds released (push only).
func EnqueueTokenExpired(ctx context.Context, svc *notification.Service, ob notification.OutboxAppender, p TokenExpiredNotifParams) error {
	if ob == nil || svc == nil || p.SenderID == "" {
		return nil
	}
	country := p.Country
	if country == "" {
		country = "NG"
	}

	meta := map[string]interface{}{
		"token_id":         p.TokenID,
		"token_code":       p.TokenCode,
		"amount":           p.Amount.String(), // Decimal string for precision
		"amount_formatted": notifytemplate.AmountDisplay(p.Amount, p.Currency),
		"currency":         p.Currency,
		"expired_at":       time.Now().Format("Jan 2, 2006, 3:04 PM"),
	}

	return notification.EnqueuePush(ctx, svc, ob, nil, notification.PushEnqueueParams{
		TemplateName:  "token_expired",
		Country:       country,
		RecipientID:   p.SenderID,
		RecipientType: "customer",
		Metadata:      meta,
		Entity:        "token",
		EntityID:      p.TokenID,
		Priority:      "normal",
	})
}
