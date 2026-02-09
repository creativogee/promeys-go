package pocket

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/banking/journal"
	"github.com/promeys/promeys-go/internal/banking/posting"
	"github.com/promeys/promeys-go/internal/banking/wallet"
	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides pocket functionality.
type Service struct {
	db      *postgres.DB
	logger  *zap.Logger
	journal *journal.Service
	posting *posting.Service
	wallet  *wallet.Service
}

// NewService creates a new pocket service.
func NewService(db *postgres.DB, logger *zap.Logger, journalService *journal.Service, postingService *posting.Service, walletService *wallet.Service) *Service {
	return &Service{
		db:      db,
		logger:  logger,
		journal: journalService,
		posting: postingService,
		wallet:  walletService,
	}
}

// Create creates a new pocket.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Pocket, error) {
	pocket, err := s.create(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create pocket: %w", err)
	}

	s.logger.Info("pocket created",
		zap.Int64("id", pocket.ID),
		zap.String("customer_id", pocket.CustomerID),
		zap.String("name", pocket.PocketName),
	)

	return pocket, nil
}

// GetByID retrieves a pocket by ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*Pocket, error) {
	pocket, err := s.getByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get pocket: %w", err)
	}
	return pocket, nil
}

// GetByIDAndCustomer retrieves a pocket by ID and customer ID.
func (s *Service) GetByIDAndCustomer(ctx context.Context, id int64, customerID string) (*Pocket, error) {
	pocket, err := s.getByIDAndCustomer(ctx, id, customerID)
	if err != nil {
		return nil, fmt.Errorf("get pocket: %w", err)
	}
	return pocket, nil
}

// ListByCustomer lists pockets for a customer.
func (s *Service) ListByCustomer(ctx context.Context, customerID string, filter Filter) ([]Pocket, int64, error) {
	filter.CustomerID = &customerID
	activeStatus := StatusActive
	filter.Status = &activeStatus

	pockets, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list pockets: %w", err)
	}
	return pockets, total, nil
}

// Update updates a pocket.
func (s *Service) Update(ctx context.Context, id int64, customerID string, params UpdateParams) (*Pocket, error) {
	// Verify ownership and status
	pocket, err := s.getByIDAndCustomer(ctx, id, customerID)
	if err != nil {
		return nil, fmt.Errorf("get pocket: %w", err)
	}

	if pocket.Status != StatusActive {
		return nil, ErrPocketClosed
	}

	updated, err := s.update(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update pocket: %w", err)
	}

	s.logger.Info("pocket updated",
		zap.Int64("id", updated.ID),
		zap.String("name", updated.PocketName),
	)

	return updated, nil
}

// GetBalance retrieves the balance of a pocket.
func (s *Service) GetBalance(ctx context.Context, id int64, customerID string) (*Balance, error) {
	// Verify ownership
	pocket, err := s.getByIDAndCustomer(ctx, id, customerID)
	if err != nil {
		return nil, fmt.Errorf("get pocket: %w", err)
	}

	balance, err := s.getBalance(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get pocket balance: %w", err)
	}

	balance.PocketName = pocket.PocketName
	balance.Currency = pocket.Currency

	return balance, nil
}

// Fund adds funds to a pocket from the customer's wallet.
// This creates a journal entry that:
// - Debits 2.01.001 Customer Wallet Liabilities (reduces wallet)
// - Credits 2.01.003 Customer Pocket Liabilities (increases pocket)
func (s *Service) Fund(ctx context.Context, id int64, customerID string, params FundParams) (*FundPocketResult, error) {
	if params.Amount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidAmount
	}

	var result *journal.PostResult
	var journalRef string

	err := s.db.WithSerializableTx(ctx, func(tx *postgres.Tx) error {
		// Verify ownership and status with FOR UPDATE lock
		pocket, err := s.getByIDAndCustomerTx(ctx, tx, id, customerID)
		if err != nil {
			return fmt.Errorf("get pocket: %w", err)
		}

		if pocket.Status != StatusActive {
			return ErrPocketClosed
		}

		rule, err := s.posting.GetActiveRule(ctx, "pocket.funding")
		if err != nil {
			return fmt.Errorf("get posting rule: %w", err)
		}

		narration := "Pocket funding"
		if params.Narration != nil && *params.Narration != "" {
			narration = *params.Narration
		}

		entryLines, err := s.posting.BuildEntryLines(rule, posting.Context{
			Amount:     params.Amount,
			CustomerID: &customerID,
			Narration:  &narration,
			Currency:   pocket.Currency,
			Country:    "NG",
			Metadata:   map[string]any{"pocket_id": pocket.ID},
		})
		if err != nil {
			return fmt.Errorf("build entry lines: %w", err)
		}

		lines := posting.ToJournalLineParams(entryLines)
		reference := s.generateReference("POC")
		journalRef = reference

		result, err = s.journal.PostTx(ctx, tx, journal.PostParams{
			Reference:          reference,
			TransactionType:    "pocket.funding",
			Narration:          narration,
			Lines:              lines,
			PostedBy:           customerID,
			PostingRuleID:      &rule.ID,
			PostingRuleVersion: &rule.Version,
			Metadata: map[string]any{
				"pocket_id":   pocket.ID,
				"pocket_name": pocket.PocketName,
				"currency":    pocket.Currency,
				"country":     "NG",
			},
		})
		if err != nil {
			return fmt.Errorf("post journal entry: %w", err)
		}

		if !result.Success {
			if result.Error != nil {
				return fmt.Errorf("%w: %s", ErrPostingFailed, *result.Error)
			}
			return ErrPostingFailed
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("fund pocket: %w", err)
	}

	s.logger.Info("pocket funded",
		zap.Int64("pocket_id", id),
		zap.String("customer_id", customerID),
		zap.String("amount", params.Amount.String()),
		zap.Int64p("journal_entry_id", result.JournalEntryID),
	)

	out, err := s.buildPocketOpResult(ctx, id, customerID, journalRef, params.Amount, params.Narration, result)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Withdraw removes funds from a pocket to the customer's wallet.
// This creates a journal entry that:
// - Debits 2.01.003 Customer Pocket Liabilities (reduces pocket)
// - Credits 2.01.001 Customer Wallet Liabilities (increases wallet)
func (s *Service) Withdraw(ctx context.Context, id int64, customerID string, params WithdrawParams) (*WithdrawPocketResult, error) {
	if params.Amount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidAmount
	}

	var result *journal.PostResult
	var journalRef string

	err := s.db.WithSerializableTx(ctx, func(tx *postgres.Tx) error {
		// Verify ownership and status with FOR UPDATE lock
		pocket, err := s.getByIDAndCustomerTx(ctx, tx, id, customerID)
		if err != nil {
			return fmt.Errorf("get pocket: %w", err)
		}

		if pocket.Status != StatusActive {
			return ErrPocketClosed
		}

		// Check balance with FOR UPDATE lock
		balance, err := s.getBalanceForUpdate(ctx, tx, id)
		if err != nil {
			return fmt.Errorf("get pocket balance: %w", err)
		}

		if balance.Balance.LessThan(params.Amount) {
			return ErrInsufficientBalance
		}

		rule, err := s.posting.GetActiveRule(ctx, "pocket.withdrawal")
		if err != nil {
			return fmt.Errorf("get posting rule: %w", err)
		}

		narration := "Pocket withdrawal"
		if params.Narration != nil && *params.Narration != "" {
			narration = *params.Narration
		}

		entryLines, err := s.posting.BuildEntryLines(rule, posting.Context{
			Amount:     params.Amount,
			CustomerID: &customerID,
			Narration:  &narration,
			Currency:   pocket.Currency,
			Country:    "NG",
			Metadata:   map[string]any{"pocket_id": pocket.ID},
		})
		if err != nil {
			return fmt.Errorf("build entry lines: %w", err)
		}

		lines := posting.ToJournalLineParams(entryLines)
		reference := s.generateReference("POC")
		journalRef = reference

		result, err = s.journal.PostTx(ctx, tx, journal.PostParams{
			Reference:          reference,
			TransactionType:    "pocket.withdrawal",
			Narration:          narration,
			Lines:              lines,
			PostedBy:           customerID,
			PostingRuleID:      &rule.ID,
			PostingRuleVersion: &rule.Version,
			Metadata: map[string]any{
				"pocket_id":   pocket.ID,
				"pocket_name": pocket.PocketName,
				"currency":    pocket.Currency,
				"country":     "NG",
			},
		})
		if err != nil {
			return fmt.Errorf("post journal entry: %w", err)
		}

		if !result.Success {
			if result.Error != nil {
				return fmt.Errorf("%w: %s", ErrPostingFailed, *result.Error)
			}
			return ErrPostingFailed
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("withdraw from pocket: %w", err)
	}

	s.logger.Info("pocket withdrawal",
		zap.Int64("pocket_id", id),
		zap.String("customer_id", customerID),
		zap.String("amount", params.Amount.String()),
		zap.Int64p("journal_entry_id", result.JournalEntryID),
	)

	out, err := s.buildWithdrawPocketResult(ctx, id, customerID, journalRef, params.Amount, params.Narration, result)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Close closes a pocket, withdrawing any remaining balance to the wallet.
func (s *Service) Close(ctx context.Context, id int64, customerID string) error {
	err := s.db.WithSerializableTx(ctx, func(tx *postgres.Tx) error {
		// Verify ownership and status with FOR UPDATE lock
		pocket, err := s.getByIDAndCustomerTx(ctx, tx, id, customerID)
		if err != nil {
			return fmt.Errorf("get pocket: %w", err)
		}

		if pocket.Status != StatusActive {
			return ErrPocketClosed
		}

		// Get balance with FOR UPDATE lock
		balance, err := s.getBalanceForUpdate(ctx, tx, id)
		if err != nil {
			return fmt.Errorf("get pocket balance: %w", err)
		}

		// If there's a balance, withdraw it within this tx using the pocket.withdrawal rule
		if balance.Balance.GreaterThan(decimal.Zero) {
			rule, err := s.posting.GetActiveRule(ctx, "pocket.withdrawal")
			if err != nil {
				return fmt.Errorf("get posting rule: %w", err)
			}

			narration := "Pocket closure - balance withdrawal"
			entryLines, err := s.posting.BuildEntryLines(rule, posting.Context{
				Amount:     balance.Balance,
				CustomerID: &customerID,
				Narration:  &narration,
				Currency:   pocket.Currency,
				Country:    "NG",
				Metadata:   map[string]any{"pocket_id": pocket.ID},
			})
			if err != nil {
				return fmt.Errorf("build entry lines: %w", err)
			}

			lines := posting.ToJournalLineParams(entryLines)
			reference := s.generateReference("POC")

			postResult, err := s.journal.PostTx(ctx, tx, journal.PostParams{
				Reference:          reference,
				TransactionType:    "pocket.withdrawal",
				Narration:          narration,
				Lines:              lines,
				PostedBy:           customerID,
				PostingRuleID:      &rule.ID,
				PostingRuleVersion: &rule.Version,
				Metadata: map[string]any{
					"pocket_id":   pocket.ID,
					"pocket_name": pocket.PocketName,
					"currency":    pocket.Currency,
					"country":     "NG",
				},
			})
			if err != nil {
				return fmt.Errorf("post journal entry: %w", err)
			}

			if !postResult.Success {
				if postResult.Error != nil {
					return fmt.Errorf("%w: %s", ErrPostingFailed, *postResult.Error)
				}
				return ErrPostingFailed
			}
		}

		// Close the pocket within the same tx
		if err := s.closeTx(ctx, tx, id); err != nil {
			return fmt.Errorf("close pocket: %w", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("close pocket: %w", err)
	}

	s.logger.Info("pocket closed",
		zap.Int64("pocket_id", id),
		zap.String("customer_id", customerID),
	)

	return nil
}

// Delete soft-deletes a pocket (must have zero balance).
func (s *Service) Delete(ctx context.Context, id int64, customerID string) error {
	// Verify ownership
	pocket, err := s.getByIDAndCustomer(ctx, id, customerID)
	if err != nil {
		return fmt.Errorf("get pocket: %w", err)
	}

	// Check balance
	balance, err := s.getBalance(ctx, id)
	if err != nil {
		return fmt.Errorf("get pocket balance: %w", err)
	}

	if balance.Balance.GreaterThan(decimal.Zero) {
		return ErrHasBalance
	}

	// Soft delete
	if err := s.delete(ctx, id); err != nil {
		return fmt.Errorf("delete pocket: %w", err)
	}

	s.logger.Info("pocket deleted",
		zap.Int64("pocket_id", pocket.ID),
		zap.String("customer_id", customerID),
	)

	return nil
}

// GetLedger retrieves ledger entries for a pocket.
func (s *Service) GetLedger(ctx context.Context, id int64, customerID string, filter LedgerFilter) ([]LedgerEntry, int64, error) {
	// Verify ownership
	_, err := s.getByIDAndCustomer(ctx, id, customerID)
	if err != nil {
		return nil, 0, fmt.Errorf("get pocket: %w", err)
	}

	entries, total, err := s.getLedger(ctx, id, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("get pocket ledger: %w", err)
	}

	return entries, total, nil
}

func (s *Service) buildPocketOpResult(ctx context.Context, pocketID int64, customerID, journalRef string, amount decimal.Decimal, narration *string, result *journal.PostResult) (*FundPocketResult, error) {
	if s.wallet == nil {
		return nil, fmt.Errorf("wallet service required for pocket fund result")
	}
	p, err := s.getByIDAndCustomer(ctx, pocketID, customerID)
	if err != nil {
		return nil, err
	}
	bal, err := s.getBalance(ctx, pocketID)
	if err != nil {
		return nil, err
	}
	wb, err := s.wallet.GetCustomerBalance(ctx, customerID, p.Currency)
	if err != nil {
		return nil, fmt.Errorf("wallet balance: %w", err)
	}
	var jID int64
	if result != nil && result.JournalEntryID != nil {
		jID = *result.JournalEntryID
	}
	return &FundPocketResult{
		Reference:          journalRef,
		JournalEntryID:     jID,
		PocketID:           pocketID,
		CustomerID:         customerID,
		PocketName:         p.PocketName,
		Currency:           p.Currency,
		Amount:             amount,
		Narration:          narration,
		PocketBalanceAfter: bal.Balance,
		WalletBalanceAfter: wb,
	}, nil
}

func (s *Service) buildWithdrawPocketResult(ctx context.Context, pocketID int64, customerID, journalRef string, amount decimal.Decimal, narration *string, result *journal.PostResult) (*WithdrawPocketResult, error) {
	if s.wallet == nil {
		return nil, fmt.Errorf("wallet service required for pocket withdraw result")
	}
	p, err := s.getByIDAndCustomer(ctx, pocketID, customerID)
	if err != nil {
		return nil, err
	}
	bal, err := s.getBalance(ctx, pocketID)
	if err != nil {
		return nil, err
	}
	wb, err := s.wallet.GetCustomerBalance(ctx, customerID, p.Currency)
	if err != nil {
		return nil, fmt.Errorf("wallet balance: %w", err)
	}
	var jID int64
	if result != nil && result.JournalEntryID != nil {
		jID = *result.JournalEntryID
	}
	return &WithdrawPocketResult{
		Reference:          journalRef,
		JournalEntryID:     jID,
		PocketID:           pocketID,
		CustomerID:         customerID,
		PocketName:         p.PocketName,
		Currency:           p.Currency,
		Amount:             amount,
		Narration:          narration,
		PocketBalanceAfter: bal.Balance,
		WalletBalanceAfter: wb,
	}, nil
}

// generateReference generates a unique reference for pocket operations.
func (s *Service) generateReference(prefix string) string {
	return fmt.Sprintf("%s-%s", prefix, idgen.New())
}
