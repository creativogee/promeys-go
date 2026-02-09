package inquiry

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/operations"
	"github.com/promeys/promeys-go/internal/platform/kafka"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// InquiryCreatedPayload is published after an inquiry is persisted.
type InquiryCreatedPayload struct {
	InquiryID        string  `json:"inquiry_id"`
	RequesterID      string  `json:"requester_id"`
	RequesterType    string  `json:"requester_type"`
	TargetBusinessID string  `json:"target_business_id"`
	Title            string  `json:"title"`
	Amount           *string `json:"amount,omitempty"`
	Currency         string  `json:"currency"`
}

// Service handles inquiries.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
	outbox operations.EventOutbox
}

// NewService creates an inquiry service. outbox may be nil.
func NewService(db *postgres.DB, logger *zap.Logger, outbox operations.EventOutbox) *Service {
	return &Service{db: db, logger: logger, outbox: outbox}
}

// Create creates an inquiry and publishes inquiry.created when outbox is configured.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Inquiry, error) {
	// Validate at least one contact sharing toggle is enabled
	if !params.SharePhone && !params.ShareEmail {
		return nil, ErrContactRequired
	}

	if err := s.validateTargetBusiness(ctx, params.TargetBusinessID); err != nil {
		return nil, err
	}

	// Fetch requester contact info from profile
	phone, email, err := s.getRequesterContacts(ctx, params.RequesterID, params.RequesterType)
	if err != nil {
		return nil, err
	}

	// Validate selected contacts exist in profile
	if params.SharePhone && phone == nil {
		return nil, ErrContactMissing
	}
	if params.ShareEmail && email == nil {
		return nil, ErrContactMissing
	}

	// Build contact snapshot based on toggles
	var phoneToSave, emailToSave *string
	if params.SharePhone {
		phoneToSave = phone
	}
	if params.ShareEmail {
		emailToSave = email
	}

	exp := time.Now().UTC().Add(7 * 24 * time.Hour)

	var in *Inquiry
	err = s.db.WithTx(ctx, nil, func(tx *postgres.Tx) error {
		var err error
		in, err = s.insertWithTx(ctx, tx, params, &exp, phoneToSave, emailToSave)
		if err != nil {
			return err
		}
		if s.outbox != nil {
			payload := InquiryCreatedPayload{
				InquiryID:        in.ID,
				RequesterID:      in.RequesterID,
				RequesterType:    string(in.RequesterType),
				TargetBusinessID: in.TargetBusinessID,
				Title:            in.Title,
				Currency:         in.Currency,
			}
			if in.Amount != nil {
				a := in.Amount.String()
				payload.Amount = &a
			}
			return s.outbox.Append(ctx, tx, kafka.TopicInquiryCreated, "inquiry", in.ID, payload, nil)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("create inquiry: %w", err)
	}

	s.logger.Info("inquiry created", zap.String("inquiry_id", in.ID), zap.String("target", in.TargetBusinessID))
	return in, nil
}

// getRequesterContacts fetches phone and email from customer or business table
func (s *Service) getRequesterContacts(ctx context.Context, requesterID string, requesterType RequesterType) (*string, *string, error) {
	var phone, email sql.NullString
	var err error

	switch requesterType {
	case RequesterCustomer:
		err = s.db.QueryRowContext(ctx,
			`SELECT phone_number, email FROM customer WHERE id = $1`,
			requesterID).Scan(&phone, &email)
	case RequesterBusiness:
		err = s.db.QueryRowContext(ctx,
			`SELECT phone_number, email FROM business WHERE id = $1`,
			requesterID).Scan(&phone, &email)
	default:
		return nil, nil, fmt.Errorf("invalid requester type")
	}

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, ErrNotFound
		}
		return nil, nil, fmt.Errorf("fetch requester contacts: %w", err)
	}

	var phonePtr, emailPtr *string
	if phone.Valid && phone.String != "" {
		p := phone.String
		phonePtr = &p
	}
	if email.Valid && email.String != "" {
		e := email.String
		emailPtr = &e
	}

	return phonePtr, emailPtr, nil
}

// GetByID returns an inquiry and optionally marks pending -> viewed for the vendor.
// Contact info is redacted based on visibility rules.
func (s *Service) GetByID(ctx context.Context, id string, viewerID string, viewerType string, isTargetVendor bool) (*Inquiry, error) {
	in, err := s.getByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if !s.canAccess(in, viewerID, viewerType) {
		return nil, ErrUnauthorized
	}

	if isTargetVendor && in.TargetBusinessID == viewerID && in.Status == StatusPending {
		if err := s.setViewedIfPending(ctx, id); err != nil {
			return nil, fmt.Errorf("mark viewed: %w", err)
		}
		in, err = s.getByID(ctx, id)
		if err != nil {
			return nil, err
		}
	}

	// Apply contact visibility rules
	s.redactContactsIfNeeded(in, viewerID, viewerType)

	return in, nil
}

// redactContactsIfNeeded removes contact info based on visibility rules:
// - Only visible to target business
// - Only visible when status is pending or viewed
func (s *Service) redactContactsIfNeeded(in *Inquiry, viewerID string, viewerType string) {
	// Only target business can see contacts
	if in.TargetBusinessID != viewerID || viewerType != "business" {
		in.RequesterPhone = nil
		in.RequesterEmail = nil
		return
	}

	// Only visible when status is pending or viewed
	if in.Status != StatusPending && in.Status != StatusViewed {
		in.RequesterPhone = nil
		in.RequesterEmail = nil
	}
}

func (s *Service) canAccess(in *Inquiry, userID string, userType string) bool {
	if in.RequesterID == userID && string(in.RequesterType) == userType {
		return true
	}
	if in.TargetBusinessID == userID && userType == "business" {
		return true
	}
	return false
}

// List lists inquiries for the requester or target vendor.
// Contact info is redacted for non-target viewers or non-active inquiries.
func (s *Service) List(ctx context.Context, userID string, userType RequesterType, filter Filter) ([]Inquiry, int64, error) {
	list, total, err := s.list(ctx, userID, userType, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list inquiries: %w", err)
	}

	// Apply contact redaction for each inquiry
	for i := range list {
		s.redactContactsIfNeeded(&list[i], userID, string(userType))
	}

	return list, total, nil
}

// Close marks an inquiry closed (vendor only).
func (s *Service) Close(ctx context.Context, id string, vendorBusinessID string) error {
	in, err := s.getByID(ctx, id)
	if err != nil {
		return err
	}
	if in.TargetBusinessID != vendorBusinessID {
		return ErrUnauthorized
	}
	if err := s.updateStatus(ctx, id, StatusClosed); err != nil {
		return fmt.Errorf("close inquiry: %w", err)
	}
	return nil
}

// Cancel marks an inquiry cancelled (requester only).
func (s *Service) Cancel(ctx context.Context, id string, requesterID string, requesterType RequesterType) error {
	in, err := s.getByID(ctx, id)
	if err != nil {
		return err
	}
	if in.RequesterID != requesterID || in.RequesterType != requesterType {
		return ErrUnauthorized
	}
	if err := s.updateStatus(ctx, id, StatusCancelled); err != nil {
		return fmt.Errorf("cancel inquiry: %w", err)
	}
	return nil
}

// ExpireStale marks expired inquiries (cron).
func (s *Service) ExpireStale(ctx context.Context) (int64, error) {
	n, err := s.expireStale(ctx, time.Now().UTC())
	if err != nil {
		return 0, fmt.Errorf("expire inquiries: %w", err)
	}
	return n, nil
}
