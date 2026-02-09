package transaction

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides transaction functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new transaction service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// Create creates a new transaction.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Transaction, error) {
	tx, err := s.create(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create transaction: %w", err)
	}

	s.logger.Info("transaction created",
		zap.String("reference", tx.Reference),
		zap.String("type", tx.TransactionType),
		zap.String("sender_id", tx.SenderID),
		zap.String("status", string(tx.Status)),
	)

	return tx, nil
}

// GetByID retrieves a transaction by ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*Transaction, error) {
	tx, err := s.getByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get transaction: %w", err)
	}
	return tx, nil
}

// GetByReference retrieves a transaction by reference.
func (s *Service) GetByReference(ctx context.Context, reference string) (*Transaction, error) {
	tx, err := s.getByReference(ctx, reference)
	if err != nil {
		return nil, fmt.Errorf("get transaction by reference: %w", err)
	}
	return tx, nil
}

// GetByConsumerReference retrieves a transaction by consumer reference.
func (s *Service) GetByConsumerReference(ctx context.Context, consumerReference string) (*Transaction, error) {
	tx, err := s.getByConsumerReference(ctx, consumerReference)
	if err != nil {
		return nil, fmt.Errorf("get transaction by consumer reference: %w", err)
	}
	return tx, nil
}

// List lists transactions with optional filtering.
func (s *Service) List(ctx context.Context, filter Filter) ([]Transaction, int64, error) {
	transactions, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list transactions: %w", err)
	}
	return transactions, total, nil
}

// ListBySender lists transactions where a party is involved (as sender or recipient).
func (s *Service) ListBySender(ctx context.Context, senderID string, senderType OwnerType, filter Filter) ([]Transaction, int64, error) {
	filter.PartyID = &senderID
	filter.PartyType = &senderType
	return s.List(ctx, filter)
}

// ListByRecipient lists transactions for a recipient.
func (s *Service) ListByRecipient(ctx context.Context, recipientID string, filter Filter) ([]Transaction, int64, error) {
	filter.RecipientID = &recipientID
	return s.List(ctx, filter)
}

// UpdateStatus updates the status of a transaction.
func (s *Service) UpdateStatus(ctx context.Context, reference string, params UpdateStatusParams) (*Transaction, error) {
	// Get current transaction
	current, err := s.getByReference(ctx, reference)
	if err != nil {
		return nil, fmt.Errorf("get transaction: %w", err)
	}

	// Validate status transition
	if err := s.validateStatusTransition(current.Status, params.Status); err != nil {
		return nil, err
	}

	tx, err := s.updateStatus(ctx, current.ID, current.Status, params)
	if err != nil {
		return nil, fmt.Errorf("update transaction status: %w", err)
	}

	s.logger.Info("transaction status updated",
		zap.String("reference", tx.Reference),
		zap.String("from_status", string(current.Status)),
		zap.String("to_status", string(tx.Status)),
	)

	return tx, nil
}

// SetJournalEntryID sets the journal entry ID on a transaction (the journal that settled/caused this transaction).
func (s *Service) SetJournalEntryID(ctx context.Context, reference string, journalEntryID int64) error {
	err := s.setJournalEntryID(ctx, reference, journalEntryID)
	if err != nil {
		return fmt.Errorf("set journal entry ID: %w", err)
	}

	s.logger.Info("journal entry linked to transaction",
		zap.String("reference", reference),
		zap.Int64("journal_entry_id", journalEntryID),
	)

	return nil
}

// GetHistory retrieves state change history for a transaction by reference.
func (s *Service) GetHistory(ctx context.Context, reference string) ([]History, error) {
	history, err := s.getHistory(ctx, reference)
	if err != nil {
		return nil, fmt.Errorf("get transaction history: %w", err)
	}
	return history, nil
}

// validateStatusTransition validates if a status transition is allowed.
func (s *Service) validateStatusTransition(from, to Status) error {
	// Define allowed transitions
	allowedTransitions := map[Status][]Status{
		StatusPending:    {StatusProcessing, StatusConfirmed, StatusCompleted, StatusFailed, StatusExpired},
		StatusProcessing: {StatusConfirmed, StatusCompleted, StatusFailed, StatusExpired},
		StatusConfirmed:  {StatusCompleted, StatusFailed, StatusReversed},
		StatusCompleted:  {StatusReversed},
		StatusFailed:     {}, // Terminal state
		StatusReversed:   {}, // Terminal state
		StatusExpired:    {}, // Terminal state
	}

	allowed, exists := allowedTransitions[from]
	if !exists {
		return ErrInvalidStatus
	}

	for _, s := range allowed {
		if s == to {
			return nil
		}
	}

	return ErrInvalidStatus
}

// ListAll lists all transactions (admin use) with optional filtering.
func (s *Service) ListAll(ctx context.Context, filter AdminFilter) ([]Transaction, int64, error) {
	transactions, total, err := s.listAll(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list all transactions: %w", err)
	}
	return transactions, total, nil
}

// GetTodayCount returns the count and total amount of transactions for today.
func (s *Service) GetTodayCount(ctx context.Context) (*TodayCountResult, error) {
	result, err := s.getTodayCount(ctx)
	if err != nil {
		return nil, fmt.Errorf("get today transaction count: %w", err)
	}
	return result, nil
}
