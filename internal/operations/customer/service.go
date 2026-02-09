package customer

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/nyaruka/phonenumbers"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/operations"
	"github.com/promeys/promeys-go/internal/platform/crypto"
	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/kafka"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

func marshalActivityMeta(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}

// Service provides customer management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
	outbox operations.EventOutbox
}

// NewService creates a new customer service.
// outbox may be nil; if set, Create will write a customer.created event in the same transaction.
func NewService(db *postgres.DB, logger *zap.Logger, outbox operations.EventOutbox) *Service {
	return &Service{
		db:     db,
		logger: logger,
		outbox: outbox,
	}
}

// Create creates a new customer.
// Password is hashed automatically by the database trigger.
// If outbox is set, also writes customer.created to the outbox in the same transaction.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Customer, error) {
	customerID := idgen.New()

	if s.outbox != nil {
		var customer *Customer
		err := s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
			var err error
			customer, err = s.createWithTx(ctx, tx, customerID, params)
			if err != nil {
				return err
			}
			if err := s.track(ctx, tx, Track{
				CustomerID:   customer.ID,
				ActivityType: ActivityAccountCreated,
				Description:  "Customer account created",
			}); err != nil {
				return err
			}
			payload := CustomerCreatedPayload{
				CustomerID:  customer.ID,
				PhoneNumber: customer.PhoneNumber,
				Country:     customer.Country,
				Email:       customer.Email,
				FirstName:   customer.FirstName,
				LastName:    customer.LastName,
				KYCLevel:    int(customer.KYCLevel),
			}
			return s.outbox.Append(ctx, tx, TopicCustomerCreated, "customer", customer.ID, payload, nil)
		})
		if err != nil {
			return nil, fmt.Errorf("create customer: %w", err)
		}

		s.logger.Info("customer created",
			zap.String("customer_id", customer.ID),
			zap.String("phone", customer.PhoneNumber),
		)

		return customer, nil
	}

	var customer *Customer
	err := s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
		var err error
		customer, err = s.createWithTx(ctx, tx, customerID, params)
		if err != nil {
			return err
		}
		return s.track(ctx, tx, Track{
			CustomerID:   customer.ID,
			ActivityType: ActivityAccountCreated,
			Description:  "Customer account created",
		})
	})
	if err != nil {
		return nil, fmt.Errorf("create customer: %w", err)
	}
	s.logger.Info("customer created",
		zap.String("customer_id", customer.ID),
		zap.String("phone", customer.PhoneNumber),
	)
	return customer, nil
}

// GetByID retrieves a customer by ID.
func (s *Service) GetByID(ctx context.Context, id string) (*Customer, error) {
	customer, err := s.getByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get customer by id: %w", err)
	}
	return customer, nil
}

// GetByEmail retrieves a customer by email.
func (s *Service) GetByEmail(ctx context.Context, email string) (*Customer, error) {
	customer, err := s.getByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("get customer by email: %w", err)
	}
	return customer, nil
}

// GetByPhone retrieves a customer by phone number.
func (s *Service) GetByPhone(ctx context.Context, phoneNumber string) (*Customer, error) {
	customer, err := s.getByPhone(ctx, phoneNumber)
	if err != nil {
		return nil, fmt.Errorf("get customer by phone: %w", err)
	}
	return customer, nil
}

// Update updates a customer's profile.
// If outbox is set, also writes customer.updated to the outbox.
func (s *Service) Update(ctx context.Context, id string, params UpdateParams) (*Customer, error) {
	var customer *Customer
	var err error

	if s.outbox != nil {
		err = s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
			customer, err = s.updateWithTx(ctx, tx, id, params)
			if err != nil {
				return err
			}
			if err := s.track(ctx, tx, Track{
				CustomerID:   customer.ID,
				ActivityType: ActivityProfileUpdated,
				Description:  "Profile updated",
			}); err != nil {
				return err
			}
			payload := CustomerUpdatedPayload{CustomerID: customer.ID}
			return s.outbox.Append(ctx, tx, kafka.TopicCustomerUpdated, "customer", customer.ID, payload, nil)
		})
	} else {
		err = s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
			customer, err = s.updateWithTx(ctx, tx, id, params)
			if err != nil {
				return err
			}
			return s.track(ctx, tx, Track{
				CustomerID:   customer.ID,
				ActivityType: ActivityProfileUpdated,
				Description:  "Profile updated",
			})
		})
	}

	if err != nil {
		return nil, fmt.Errorf("update customer: %w", err)
	}

	s.logger.Info("customer updated",
		zap.String("customer_id", customer.ID),
	)

	return customer, nil
}

// UpdateKYC updates a customer's KYC data.
// If outbox is set, also writes customer.kyc_updated to the outbox.
func (s *Service) UpdateKYC(ctx context.Context, id string, params UpdateKYCParams) (*Customer, error) {
	// Hash BVN if provided using Argon2id
	var bvnHash *string
	if params.BVN != nil && *params.BVN != "" {
		hash, err := crypto.HashIdentity(*params.BVN)
		if err != nil {
			return nil, fmt.Errorf("hash bvn: %w", err)
		}
		bvnHash = &hash
	}

	// Hash NIN if provided using Argon2id
	var ninHash *string
	if params.NIN != nil && *params.NIN != "" {
		hash, err := crypto.HashIdentity(*params.NIN)
		if err != nil {
			return nil, fmt.Errorf("hash nin: %w", err)
		}
		ninHash = &hash
	}

	var customer *Customer
	var err error

	if s.outbox != nil {
		err = s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
			customer, err = s.updateKYCWithTx(ctx, tx, id, bvnHash, ninHash, params.KYCLevel)
			if err != nil {
				return err
			}
			if err := s.track(ctx, tx, Track{
				CustomerID:   customer.ID,
				ActivityType: ActivityKYCUpdated,
				Description:  "KYC profile updated",
				Metadata:     marshalActivityMeta(map[string]int{"kyc_level": int(customer.KYCLevel)}),
			}); err != nil {
				return err
			}
			payload := CustomerKYCUpdatedPayload{CustomerID: customer.ID, KYCLevel: int(customer.KYCLevel)}
			return s.outbox.Append(ctx, tx, kafka.TopicCustomerKYCUpdated, "customer", customer.ID, payload, nil)
		})
	} else {
		err = s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
			customer, err = s.updateKYCWithTx(ctx, tx, id, bvnHash, ninHash, params.KYCLevel)
			if err != nil {
				return err
			}
			return s.track(ctx, tx, Track{
				CustomerID:   customer.ID,
				ActivityType: ActivityKYCUpdated,
				Description:  "KYC profile updated",
				Metadata:     marshalActivityMeta(map[string]int{"kyc_level": int(customer.KYCLevel)}),
			})
		})
	}

	if err != nil {
		return nil, fmt.Errorf("update customer kyc: %w", err)
	}

	s.logger.Info("customer kyc updated",
		zap.String("customer_id", customer.ID),
		zap.Int("kyc_level", int(customer.KYCLevel)),
	)

	return customer, nil
}

// UpdateKYCLevel updates only the KYC level for a customer.
// This implements the operations.CustomerService interface.
// If outbox is set, also writes customer.kyc_updated to the outbox.
func (s *Service) UpdateKYCLevel(ctx context.Context, id string, level int) error {
	var err error

	if s.outbox != nil {
		err = s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
			_, err = s.updateKYCWithTx(ctx, tx, id, nil, nil, KYCLevel(level))
			if err != nil {
				return err
			}
			if err := s.track(ctx, tx, Track{
				CustomerID:   id,
				ActivityType: ActivityKYCUpdated,
				Description:  fmt.Sprintf("KYC tier updated to %d", level),
				Metadata:     marshalActivityMeta(map[string]int{"kyc_level": level}),
			}); err != nil {
				return err
			}
			payload := CustomerKYCUpdatedPayload{CustomerID: id, KYCLevel: level}
			return s.outbox.Append(ctx, tx, kafka.TopicCustomerKYCUpdated, "customer", id, payload, nil)
		})
	} else {
		err = s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
			if _, e := s.updateKYCWithTx(ctx, tx, id, nil, nil, KYCLevel(level)); e != nil {
				return e
			}
			return s.track(ctx, tx, Track{
				CustomerID:   id,
				ActivityType: ActivityKYCUpdated,
				Description:  fmt.Sprintf("KYC tier updated to %d", level),
				Metadata:     marshalActivityMeta(map[string]int{"kyc_level": level}),
			})
		})
	}

	if err != nil {
		return fmt.Errorf("update kyc level: %w", err)
	}
	return nil
}

// UpdateStatus updates a customer's status.
// If outbox is set, also writes customer.status_changed to the outbox.
func (s *Service) UpdateStatus(ctx context.Context, id string, status Status) (*Customer, error) {
	var customer *Customer
	var err error

	if s.outbox != nil {
		err = s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
			customer, err = s.updateStatusWithTx(ctx, tx, id, status)
			if err != nil {
				return err
			}
			if err := s.track(ctx, tx, Track{
				CustomerID:   customer.ID,
				ActivityType: ActivityStatusChanged,
				Description:  fmt.Sprintf("Account status changed to %s", customer.Status),
				Metadata:     marshalActivityMeta(map[string]string{"status": string(customer.Status)}),
			}); err != nil {
				return err
			}
			payload := CustomerStatusChangedPayload{CustomerID: customer.ID, Status: string(customer.Status)}
			return s.outbox.Append(ctx, tx, kafka.TopicCustomerStatusChanged, "customer", customer.ID, payload, nil)
		})
	} else {
		err = s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
			customer, err = s.updateStatusWithTx(ctx, tx, id, status)
			if err != nil {
				return err
			}
			return s.track(ctx, tx, Track{
				CustomerID:   customer.ID,
				ActivityType: ActivityStatusChanged,
				Description:  fmt.Sprintf("Account status changed to %s", customer.Status),
				Metadata:     marshalActivityMeta(map[string]string{"status": string(customer.Status)}),
			})
		})
	}

	if err != nil {
		return nil, fmt.Errorf("update customer status: %w", err)
	}

	s.logger.Info("customer status updated",
		zap.String("customer_id", customer.ID),
		zap.String("status", string(customer.Status)),
	)

	return customer, nil
}

// List retrieves a paginated list of customers.
func (s *Service) List(ctx context.Context, filter Filter) ([]Customer, int64, error) {
	customers, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list customers: %w", err)
	}
	return customers, total, nil
}

// VerifyPassword verifies a customer's password.
// Returns the customer if credentials are valid.
func (s *Service) VerifyPassword(ctx context.Context, email, password string) (*Customer, error) {
	customer, err := s.getByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Check account status
	if customer.Status == StatusInactive {
		return nil, ErrAccountSuspended
	}
	if customer.Status == StatusDeleted {
		return nil, ErrAccountDeleted
	}

	// Use database function to compare password
	valid, err := s.comparePassword(ctx, customer.ID, password)
	if err != nil {
		return nil, fmt.Errorf("compare password: %w", err)
	}

	if !valid {
		return nil, ErrInvalidCredentials
	}

	return customer, nil
}

// VerifyPasswordByIdentity verifies a customer's password using email or phone number.
// Identity can be an email address or a phone number (e.g. +2348012345678). Default region NG for phone parsing.
func (s *Service) VerifyPasswordByIdentity(ctx context.Context, identity, password string) (*Customer, error) {
	identity = strings.TrimSpace(identity)
	if identity == "" {
		return nil, ErrInvalidCredentials
	}

	// Try email first
	if strings.Contains(identity, "@") {
		return s.VerifyPassword(ctx, identity, password)
	}

	// Try phone
	num, err := phonenumbers.Parse(identity, "NG")
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	if !phonenumbers.IsValidNumber(num) {
		return nil, ErrInvalidCredentials
	}
	e164 := phonenumbers.Format(num, phonenumbers.E164)
	customer, err := s.getByPhone(ctx, e164)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Check account status
	if customer.Status == StatusInactive {
		return nil, ErrAccountSuspended
	}
	if customer.Status == StatusDeleted {
		return nil, ErrAccountDeleted
	}

	valid, err := s.comparePassword(ctx, customer.ID, password)
	if err != nil {
		return nil, fmt.Errorf("compare password: %w", err)
	}
	if !valid {
		return nil, ErrInvalidCredentials
	}

	return customer, nil
}

// Delete soft-deletes a customer by setting status to deleted.
// If outbox is set, also writes customer.deleted to the outbox.
func (s *Service) Delete(ctx context.Context, id string) error {
	var err error

	if s.outbox != nil {
		err = s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
			_, err = s.updateStatusWithTx(ctx, tx, id, StatusDeleted)
			if err != nil {
				return err
			}
			if err := s.track(ctx, tx, Track{
				CustomerID:   id,
				ActivityType: ActivityAccountDeleted,
				Description:  "Account marked as deleted",
				Metadata:     marshalActivityMeta(map[string]string{"status": string(StatusDeleted)}),
			}); err != nil {
				return err
			}
			payload := CustomerDeletedPayload{CustomerID: id}
			return s.outbox.Append(ctx, tx, kafka.TopicCustomerDeleted, "customer", id, payload, nil)
		})
	} else {
		err = s.db.WithTx(ctx, postgres.DefaultTxOptions(), func(tx *postgres.Tx) error {
			if _, e := s.updateStatusWithTx(ctx, tx, id, StatusDeleted); e != nil {
				return e
			}
			return s.track(ctx, tx, Track{
				CustomerID:   id,
				ActivityType: ActivityAccountDeleted,
				Description:  "Account marked as deleted",
				Metadata:     marshalActivityMeta(map[string]string{"status": string(StatusDeleted)}),
			})
		})
	}

	if err != nil {
		return fmt.Errorf("delete customer: %w", err)
	}

	s.logger.Info("customer deleted",
		zap.String("customer_id", id),
	)

	return nil
}

// Track appends a customer_activity row outside of another transaction (e.g. customer login).
func (s *Service) Track(ctx context.Context, p Track) error {
	if err := s.track(ctx, nil, p); err != nil {
		return fmt.Errorf("record customer activity: %w", err)
	}
	return nil
}

// GetCustomerWallets retrieves wallets for a customer.
func (s *Service) GetCustomerWallets(ctx context.Context, customerID string) ([]CustomerWalletInfo, error) {
	wallets, err := s.getCustomerWallets(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("get customer wallets: %w", err)
	}
	return wallets, nil
}

// GetCustomerActivities retrieves activities for a customer.
func (s *Service) GetCustomerActivities(ctx context.Context, customerID string, filter ActivityFilter) ([]Activity, int64, error) {
	activities, total, err := s.getCustomerActivities(ctx, customerID, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("get customer activities: %w", err)
	}
	return activities, total, nil
}

// GetCustomerTransactions retrieves transactions for a customer.
func (s *Service) GetCustomerTransactions(ctx context.Context, customerID string, filter TransactionFilter) ([]CustomerTransaction, int64, error) {
	transactions, total, err := s.getCustomerTransactions(ctx, customerID, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("get customer transactions: %w", err)
	}
	return transactions, total, nil
}

// GetCustomer360 returns lifetime settled-transaction aggregates for GET .../admin/customers/{id}/360.
func (s *Service) GetCustomer360(ctx context.Context, customerID string) (*CustomerTransactionStats, error) {
	stats, err := s.getCustomer360Stats(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("get customer 360 stats: %w", err)
	}
	return stats, nil
}

// GetKYCStatus retrieves KYC status for a customer.
func (s *Service) GetKYCStatus(ctx context.Context, customerID string) (*KYCStatus, error) {
	status, err := s.getKYCStatus(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("get kyc status: %w", err)
	}
	return status, nil
}

// GetKYCPendingSummary retrieves summary of pending KYC verifications.
func (s *Service) GetKYCPendingSummary(ctx context.Context) (*KYCPendingSummary, error) {
	summary, err := s.getKYCPendingSummary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get kyc pending summary: %w", err)
	}
	return summary, nil
}

// RequestDocuments requests documents from a customer for KYC.
func (s *Service) RequestDocuments(ctx context.Context, params RequestDocumentsParams) error {
	err := s.requestDocuments(ctx, params)
	if err != nil {
		return fmt.Errorf("request documents: %w", err)
	}
	if err := s.track(ctx, nil, Track{
		CustomerID:   params.CustomerID,
		ActivityType: ActivityDocumentsRequested,
		Description:  "Additional KYC documents requested",
		Metadata:     marshalActivityMeta(map[string][]string{"document_types": params.DocumentTypes}),
	}); err != nil {
		return fmt.Errorf("record customer activity: %w", err)
	}
	return nil
}
