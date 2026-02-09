package journal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides journal entry functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new journal service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// Post creates and posts a journal entry using the stored procedure.
// This is the primary method for all financial transactions.
func (s *Service) Post(ctx context.Context, params PostParams) (*PostResult, error) {
	result, err := s.post(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("post journal entry: %w", err)
	}

	if result.Success {
		s.logger.Info("journal entry posted",
			zap.String("reference", params.Reference),
			zap.String("transaction_type", params.TransactionType),
			zap.Int64p("journal_entry_id", result.JournalEntryID),
			zap.Stringp("entry_number", result.EntryNumber),
		)
	} else {
		s.logger.Warn("journal entry posting failed",
			zap.String("reference", params.Reference),
			zap.Stringp("error", result.Error),
		)
	}

	return result, nil
}

// PostTx creates and posts a journal entry within an existing transaction.
// Use this when the journal entry must be part of a larger atomic operation.
func (s *Service) PostTx(ctx context.Context, tx *postgres.Tx, params PostParams) (*PostResult, error) {
	result, err := s.postTx(ctx, tx, params)
	if err != nil {
		return nil, fmt.Errorf("post journal entry: %w", err)
	}

	if result.Success {
		s.logger.Info("journal entry posted (in tx)",
			zap.String("reference", params.Reference),
			zap.String("transaction_type", params.TransactionType),
			zap.Int64p("journal_entry_id", result.JournalEntryID),
			zap.Stringp("entry_number", result.EntryNumber),
		)
	} else {
		s.logger.Warn("journal entry posting failed (in tx)",
			zap.String("reference", params.Reference),
			zap.Stringp("error", result.Error),
		)
	}

	return result, nil
}

// GetEntry retrieves a journal entry by ID.
func (s *Service) GetEntry(ctx context.Context, id int64) (*Entry, error) {
	entry, err := s.getEntry(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get journal entry: %w", err)
	}
	return entry, nil
}

// GetEntryByReference retrieves a journal entry by reference.
func (s *Service) GetEntryByReference(ctx context.Context, reference string) (*Entry, error) {
	entry, err := s.getEntryByReference(ctx, reference)
	if err != nil {
		return nil, fmt.Errorf("get journal entry by reference: %w", err)
	}
	return entry, nil
}

// GetEntryByEntryNumber retrieves a journal entry by entry number.
func (s *Service) GetEntryByEntryNumber(ctx context.Context, entryNumber string) (*Entry, error) {
	entry, err := s.getEntryByEntryNumber(ctx, entryNumber)
	if err != nil {
		return nil, fmt.Errorf("get journal entry by entry number: %w", err)
	}
	return entry, nil
}

// ListEntries lists journal entries with optional filtering.
func (s *Service) ListEntries(ctx context.Context, filter Filter) ([]Entry, int64, error) {
	entries, total, err := s.listEntries(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list journal entries: %w", err)
	}
	return entries, total, nil
}

// GetLines retrieves lines for a journal entry.
func (s *Service) GetLines(ctx context.Context, journalEntryID int64) ([]Line, error) {
	lines, err := s.getLines(ctx, journalEntryID)
	if err != nil {
		return nil, fmt.Errorf("get journal entry lines: %w", err)
	}
	return lines, nil
}

// GetEntryWithLines retrieves a journal entry with its lines.
func (s *Service) GetEntryWithLines(ctx context.Context, id int64) (*Entry, error) {
	entry, err := s.getEntry(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get journal entry: %w", err)
	}

	lines, err := s.getLines(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get journal entry lines: %w", err)
	}

	entry.Lines = lines
	return entry, nil
}

// TraceEntry traces a journal entry through the system.
// Returns the journal entry along with its impact on GL, wallet ledgers, and related transactions.
func (s *Service) TraceEntry(ctx context.Context, id int64) (*TraceResult, error) {
	trace, err := s.traceEntry(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("trace journal entry: %w", err)
	}
	return trace, nil
}

// Reverse posts a balanced reversal of an existing posted journal entry.
//
// Behaviour:
//   - The original entry is row-locked FOR UPDATE inside a serializable transaction.
//   - Rejects if the original is not in 'posted' status, is itself a reversal, or
//     already has a reversal entry pointing back at it.
//   - Builds reversal lines by swapping debit/credit per original line and preserving
//     account_code, customer_id, business_id, country, currency, narration, and
//     ledger_targets (inferred from account_code prefix to keep sub-ledgers in sync).
//   - Calls post_journal_entry with p_is_reversal=TRUE and p_reversed_entry_id set,
//     so fee_ledger writes a 'reversed' row linked via reversed_fee_id.
//   - Stamps the original journal_entry.status = 'reversed' (the only status
//     transition prevent_je_update() allows on a posted entry).
func (s *Service) Reverse(ctx context.Context, params ReverseParams) (*ReverseResult, error) {
	if params.EntryID <= 0 {
		return nil, fmt.Errorf("reverse journal entry: %w", ErrNotFound)
	}
	if strings.TrimSpace(params.Reason) == "" {
		return nil, fmt.Errorf("reverse journal entry: reversal reason is required")
	}
	if strings.TrimSpace(params.PostedBy) == "" {
		return nil, fmt.Errorf("reverse journal entry: posted_by is required")
	}

	original, err := s.getEntry(ctx, params.EntryID)
	if err != nil {
		return nil, fmt.Errorf("reverse journal entry: load original: %w", err)
	}
	originalLines, err := s.getLines(ctx, params.EntryID)
	if err != nil {
		return nil, fmt.Errorf("reverse journal entry: load lines: %w", err)
	}
	if len(originalLines) == 0 {
		return nil, fmt.Errorf("reverse journal entry: original has no lines")
	}

	if original.IsReversal {
		return nil, ErrCannotReverseReversal
	}

	reversalLines, err := buildReversalLineParams(originalLines, original.Currency, original.Country)
	if err != nil {
		return nil, fmt.Errorf("reverse journal entry: build reversal lines: %w", err)
	}

	reversalReference := original.Reference + "-REV"
	if params.Reference != nil && strings.TrimSpace(*params.Reference) != "" {
		reversalReference = strings.TrimSpace(*params.Reference)
	}

	reversalReason := params.Reason
	postParams := PostParams{
		Reference:          reversalReference,
		TransactionType:    original.TransactionType,
		Narration:          fmt.Sprintf("Reversal of %s: %s", original.EntryNumber, params.Reason),
		Lines:              reversalLines,
		PostedBy:           params.PostedBy,
		PostingRuleID:      original.PostingRuleID,
		PostingRuleVersion: original.PostingRuleVersion,
	}

	var result *PostResult
	err = s.db.WithSerializableTx(ctx, func(tx *postgres.Tx) error {
		lock, lockErr := s.lockOriginalForReversal(ctx, tx, params.EntryID)
		if lockErr != nil {
			return lockErr
		}
		if lock.Status != StatusPosted {
			return ErrNotPosted
		}
		if lock.IsReversal {
			return ErrCannotReverseReversal
		}
		if lock.ExistingReversalID != nil {
			return ErrAlreadyReversed
		}

		extras := postExtras{
			IsReversal:      true,
			ReversedEntryID: &params.EntryID,
			ReversalReason:  &reversalReason,
		}
		r, postErr := s.postWith(ctx, tx, postParams, extras)
		if postErr != nil {
			return postErr
		}
		if !r.Success {
			errMsg := "posting failed"
			if r.Error != nil {
				errMsg = *r.Error
			}
			return fmt.Errorf("%w: %s", ErrPostingFailed, errMsg)
		}
		if markErr := s.markEntryReversed(ctx, tx, params.EntryID); markErr != nil {
			return fmt.Errorf("mark original reversed: %w", markErr)
		}
		result = r
		return nil
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("reverse journal entry: %w", err)
	}

	s.logger.Info("journal entry reversed",
		zap.Int64("original_entry_id", params.EntryID),
		zap.String("original_reference", original.Reference),
		zap.Int64p("reversal_entry_id", result.JournalEntryID),
		zap.Stringp("reversal_entry_number", result.EntryNumber),
		zap.String("reason", params.Reason),
	)

	return &ReverseResult{
		OriginalEntryID: params.EntryID,
		Reversal:        result,
	}, nil
}

// buildReversalLineParams swaps debit/credit per original line and re-emits ledger
// targets inferred from the account_code prefix so the reversal hits the same
// sub-ledgers as the original (this matters: without ledger_targets the reversal
// would only update the GL and leave the wallet sub-ledgers stale).
func buildReversalLineParams(originalLines []Line, defaultCurrency, defaultCountry string) ([]LineParams, error) {
	if len(originalLines) == 0 {
		return nil, ErrInvalidLines
	}
	out := make([]LineParams, 0, len(originalLines))
	for i, line := range originalLines {
		country := line.Country
		if country == "" {
			country = defaultCountry
		}
		currency := line.Currency
		if currency == "" {
			currency = defaultCurrency
		}

		params := LineParams{
			LineNumber:    i + 1,
			AccountCode:   line.AccountCode,
			DebitAmount:   line.CreditAmount,
			CreditAmount:  line.DebitAmount,
			CustomerID:    line.CustomerID,
			BusinessID:    line.BusinessID,
			LedgerTargets: inferLedgerTargets(line.AccountCode, line.CustomerID, line.BusinessID),
			Country:       &country,
			Currency:      &currency,
		}
		if line.LineNarration != nil && *line.LineNarration != "" {
			rev := "Reversal: " + *line.LineNarration
			params.LineNarration = &rev
		}
		out = append(out, params)
	}
	return out, nil
}

// inferLedgerTargets matches the chart-of-accounts prefix contract enforced by
// post_journal_entry's ledger-target guards (Phase 5 / E1):
//
//	2.01.001%  -> customer_wallet (only if customer_id present)
//	2.01.002%  -> business_wallet (only if business_id present)
//	2.01.003%  -> customer_pocket (only if customer_id present)
func inferLedgerTargets(accountCode string, customerID, businessID *string) []string {
	switch {
	case strings.HasPrefix(accountCode, "2.01.001") && customerID != nil && *customerID != "":
		return []string{"customer_wallet"}
	case strings.HasPrefix(accountCode, "2.01.002") && businessID != nil && *businessID != "":
		return []string{"business_wallet"}
	case strings.HasPrefix(accountCode, "2.01.003") && customerID != nil && *customerID != "":
		return []string{"customer_pocket"}
	default:
		return nil
	}
}
