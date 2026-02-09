package reconciliation

import (
	"context"
	"errors"
	"fmt"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides reconciliation functionality.
type Service struct {
	db      *postgres.DB
	logger  *zap.Logger
	matcher *Matcher
}

// NewService creates a new reconciliation service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:      db,
		logger:  logger,
		matcher: NewMatcher(),
	}
}

// CreateSession creates a new reconciliation session.
func (s *Service) CreateSession(ctx context.Context, params CreateSessionParams) (*ReconciliationSession, error) {
	if params.PeriodEnd.Before(params.PeriodStart) {
		return nil, ErrInvalidDateRange
	}

	sessionID := idgen.New()

	session, err := s.createSession(ctx, sessionID, params)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	s.logger.Info("reconciliation session created",
		zap.String("session_id", sessionID),
		zap.Int64("nostro_account_id", params.NostroAccountID),
		zap.Time("period_start", params.PeriodStart),
		zap.Time("period_end", params.PeriodEnd),
	)

	return session, nil
}

// GetSession retrieves a reconciliation session by ID.
func (s *Service) GetSession(ctx context.Context, id int64) (*ReconciliationSession, error) {
	session, err := s.getSessionByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
	}
	return session, nil
}

// GetSessionBySessionID retrieves a reconciliation session by session ID.
func (s *Service) GetSessionBySessionID(ctx context.Context, sessionID string) (*ReconciliationSession, error) {
	session, err := s.getSessionBySessionID(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("get session by session id: %w", err)
	}
	return session, nil
}

// ListSessions lists reconciliation sessions with filters.
func (s *Service) ListSessions(ctx context.Context, filter SessionFilter) ([]ReconciliationSession, int64, error) {
	sessions, total, err := s.listSessions(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list sessions: %w", err)
	}
	return sessions, total, nil
}

// CompleteSession marks a reconciliation session as complete.
func (s *Service) CompleteSession(ctx context.Context, id int64, completedBy string) error {
	session, err := s.getSessionByID(ctx, id)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}

	if session.CompletedAt != nil {
		return ErrAlreadyCompleted
	}
	if session.ApprovedAt == nil {
		return ErrApprovalRequired
	}

	if err := s.completeSession(ctx, id, completedBy); err != nil {
		return fmt.Errorf("complete session: %w", err)
	}

	s.logger.Info("reconciliation session completed",
		zap.Int64("id", id),
		zap.String("completed_by", completedBy),
	)

	return nil
}

// CancelSession cancels a reconciliation session.
func (s *Service) CancelSession(ctx context.Context, id int64) error {
	session, err := s.getSessionByID(ctx, id)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}

	if session.CompletedAt != nil {
		return ErrAlreadyCompleted
	}

	if err := s.deleteSession(ctx, id); err != nil {
		return fmt.Errorf("cancel session: %w", err)
	}

	s.logger.Info("reconciliation session cancelled",
		zap.Int64("id", id),
	)

	return nil
}

// ImportInternalTransactions imports internal transactions into the reconciliation session.
func (s *Service) ImportInternalTransactions(ctx context.Context, sessionID int64) (int, error) {
	session, err := s.getSessionByID(ctx, sessionID)
	if err != nil {
		return 0, fmt.Errorf("get session: %w", err)
	}

	if session.CompletedAt != nil {
		return 0, ErrAlreadyCompleted
	}

	count, err := s.importInternalTransactions(ctx, session)
	if err != nil {
		return 0, fmt.Errorf("import internal transactions: %w", err)
	}

	s.logger.Info("internal transactions imported",
		zap.Int64("session_id", sessionID),
		zap.Int("count", count),
	)

	return count, nil
}

// ImportExternalTransactions imports external statement entries into the reconciliation session.
func (s *Service) ImportExternalTransactions(ctx context.Context, sessionID int64) (int, error) {
	session, err := s.getSessionByID(ctx, sessionID)
	if err != nil {
		return 0, fmt.Errorf("get session: %w", err)
	}

	if session.CompletedAt != nil {
		return 0, ErrAlreadyCompleted
	}

	count, err := s.importExternalTransactions(ctx, session)
	if err != nil {
		return 0, fmt.Errorf("import external transactions: %w", err)
	}

	s.logger.Info("external transactions imported",
		zap.Int64("session_id", sessionID),
		zap.Int("count", count),
	)

	return count, nil
}

// RunAutoMatch runs the automatic matching algorithm on the session.
func (s *Service) RunAutoMatch(ctx context.Context, sessionID int64) ([]MatchResult, error) {
	session, err := s.getSessionByID(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
	}

	if session.CompletedAt != nil {
		return nil, ErrAlreadyCompleted
	}

	// Get unmatched items
	internalItems, err := s.getUnmatchedItems(ctx, sessionID, ItemSourceInternal)
	if err != nil {
		return nil, fmt.Errorf("get internal items: %w", err)
	}

	externalItems, err := s.getUnmatchedItems(ctx, sessionID, ItemSourceExternal)
	if err != nil {
		return nil, fmt.Errorf("get external items: %w", err)
	}

	// Run matching
	matches := s.matcher.Match(internalItems, externalItems)

	if len(matches) == 0 {
		if err := s.updateSessionStats(ctx, sessionID); err != nil {
			return nil, fmt.Errorf("update session stats: %w", err)
		}
		return matches, nil
	}

	// Apply matches and update stats atomically.
	if err := s.db.WithSerializableTx(ctx, func(tx *postgres.Tx) error {
		for _, match := range matches {
			if err := s.applyMatchTx(ctx, tx, sessionID, match); err != nil {
				return fmt.Errorf("apply match internal=%d external=%d: %w", match.InternalItemID, match.ExternalItemID, err)
			}
		}
		if err := s.updateSessionStatsTx(ctx, tx, sessionID); err != nil {
			return fmt.Errorf("update session stats: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	s.logger.Info("auto-match completed",
		zap.Int64("session_id", sessionID),
		zap.Int("matches", len(matches)),
	)

	return matches, nil
}

// ManualMatch manually matches two items.
func (s *Service) ManualMatch(ctx context.Context, params ManualMatchParams) error {
	// Get internal item
	internal, err := s.getItemByID(ctx, params.InternalItemID)
	if err != nil {
		return fmt.Errorf("get internal item: %w", err)
	}

	// Get external item
	external, err := s.getItemByID(ctx, params.ExternalItemID)
	if err != nil {
		return fmt.Errorf("get external item: %w", err)
	}

	// Validate
	if internal.Source == external.Source {
		return ErrItemSourceMismatch
	}

	if internal.SessionID != external.SessionID {
		return ErrCrossSessionMatch
	}

	session, err := s.getSessionByID(ctx, internal.SessionID)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session.CompletedAt != nil {
		return ErrSessionImmutable
	}

	if internal.Status == ItemStatusMatched || external.Status == ItemStatusMatched {
		return ErrAlreadyMatched
	}

	// Apply match
	match := MatchResult{
		InternalItemID: params.InternalItemID,
		ExternalItemID: params.ExternalItemID,
		Confidence:     1.0, // Manual match
		MatchType:      "manual",
	}

	if err := s.applyMatch(ctx, internal.SessionID, match); err != nil {
		return fmt.Errorf("apply match: %w", err)
	}

	// Update session statistics
	if err := s.updateSessionStats(ctx, internal.SessionID); err != nil {
		return fmt.Errorf("update session stats: %w", err)
	}

	s.logger.Info("manual match applied",
		zap.Int64("internal_id", params.InternalItemID),
		zap.Int64("external_id", params.ExternalItemID),
		zap.String("matched_by", params.MatchedBy),
	)

	return nil
}

// UnmatchItem removes a match from an item.
func (s *Service) UnmatchItem(ctx context.Context, itemID int64) error {
	item, err := s.getItemByID(ctx, itemID)
	if err != nil {
		return fmt.Errorf("get item: %w", err)
	}

	session, err := s.getSessionByID(ctx, item.SessionID)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session.CompletedAt != nil {
		return ErrSessionImmutable
	}

	if item.Status != ItemStatusMatched {
		return ErrInvalidItemTransition
	}

	if err := s.unmatchItem(ctx, itemID); err != nil {
		return fmt.Errorf("unmatch item: %w", err)
	}

	// Update session statistics
	if err := s.updateSessionStats(ctx, item.SessionID); err != nil {
		return fmt.Errorf("update session stats: %w", err)
	}

	s.logger.Info("item unmatched",
		zap.Int64("item_id", itemID),
	)

	return nil
}

// MarkException marks an item as an exception.
func (s *Service) MarkException(ctx context.Context, params ExceptionParams) error {
	item, err := s.getItemByID(ctx, params.ItemID)
	if err != nil {
		return fmt.Errorf("get item: %w", err)
	}

	session, err := s.getSessionByID(ctx, item.SessionID)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session.CompletedAt != nil {
		return ErrSessionImmutable
	}

	ageDays := CalculateAgeDays(item.TransactionDate)
	exceptionType := s.matcher.ClassifyException(*item, ageDays)
	if err := s.markException(ctx, params.ItemID, params.Reason, exceptionType); err != nil {
		return fmt.Errorf("mark exception: %w", err)
	}

	// Update session statistics
	if err := s.updateSessionStats(ctx, item.SessionID); err != nil {
		return fmt.Errorf("update session stats: %w", err)
	}

	s.logger.Info("item marked as exception",
		zap.Int64("item_id", params.ItemID),
		zap.String("reason", params.Reason),
	)

	return nil
}

// ListItems lists reconciliation items for a session.
func (s *Service) ListItems(ctx context.Context, sessionID int64, filter ItemFilter) ([]ReconciliationItem, int64, error) {
	filter.SessionID = &sessionID

	items, total, err := s.listItems(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list items: %w", err)
	}
	return items, total, nil
}

// GetSummary returns the reconciliation summary for a session.
func (s *Service) GetSummary(ctx context.Context, sessionID int64) (*ReconciliationSummary, error) {
	summary, err := s.getSummary(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("get summary: %w", err)
	}
	return summary, nil
}

// ApproveMatches approves all matches in a session.
func (s *Service) ApproveMatches(ctx context.Context, sessionID int64, approvedBy string) error {
	session, err := s.getSessionByID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}

	if session.CompletedAt != nil {
		return ErrAlreadyCompleted
	}

	if session.ApprovedAt != nil {
		return nil
	}

	if err := s.approveSession(ctx, sessionID, approvedBy); err != nil {
		return fmt.Errorf("approve session: %w", err)
	}

	s.logger.Info("matches approved",
		zap.Int64("session_id", sessionID),
		zap.String("approved_by", approvedBy),
	)

	return nil
}

// RunScheduledDailyReconciliation runs end-to-end reconciliation for all active nostro accounts.
func (s *Service) RunScheduledDailyReconciliation(ctx context.Context, runDate time.Time) (int, error) {
	accounts, err := s.listActiveNostroAccounts(ctx)
	if err != nil {
		return 0, fmt.Errorf("list active nostro accounts: %w", err)
	}

	if len(accounts) == 0 {
		return 0, nil
	}

	dayStart := time.Date(runDate.Year(), runDate.Month(), runDate.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24*time.Hour - time.Nanosecond)
	processed := 0

	for _, account := range accounts {
		sessionRef := fmt.Sprintf("RECON_%s_%d", dayStart.Format("2006-01-02"), account.NostroAccountID)

		session, err := s.getSessionBySessionID(ctx, sessionRef)
		if err != nil && !errors.Is(err, ErrSessionNotFound) {
			s.logger.Error("scheduled reconciliation session lookup failed",
				zap.String("session_ref", sessionRef),
				zap.Int64("nostro_account_id", account.NostroAccountID),
				zap.Error(err),
			)
			continue
		}

		if errors.Is(err, ErrSessionNotFound) {
			session, err = s.createSession(ctx, sessionRef, CreateSessionParams{
				SponsorID:       account.SponsorID,
				NostroAccountID: account.NostroAccountID,
				AccountCode:     account.AccountCode,
				PeriodStart:     dayStart,
				PeriodEnd:       dayEnd,
				Country:         account.Country,
				Currency:        account.Currency,
				CreatedBy:       "system:cron",
			})
			if err != nil {
				// Handle race with another worker/process creating the same deterministic session ref.
				session, err = s.getSessionBySessionID(ctx, sessionRef)
				if err != nil {
					s.logger.Error("scheduled reconciliation session create failed",
						zap.String("session_ref", sessionRef),
						zap.Int64("nostro_account_id", account.NostroAccountID),
						zap.Error(err),
					)
					continue
				}
			}
		}

		if session.CompletedAt != nil {
			continue
		}

		if _, err := s.ImportInternalTransactions(ctx, session.ID); err != nil {
			s.logger.Error("scheduled reconciliation internal import failed",
				zap.Int64("session_id", session.ID),
				zap.Int64("nostro_account_id", account.NostroAccountID),
				zap.Error(err),
			)
			continue
		}

		if _, err := s.ImportExternalTransactions(ctx, session.ID); err != nil {
			s.logger.Error("scheduled reconciliation external import failed",
				zap.Int64("session_id", session.ID),
				zap.Int64("nostro_account_id", account.NostroAccountID),
				zap.Error(err),
			)
			continue
		}

		matches, err := s.RunAutoMatch(ctx, session.ID)
		if err != nil {
			s.logger.Error("scheduled reconciliation auto-match failed",
				zap.Int64("session_id", session.ID),
				zap.Int64("nostro_account_id", account.NostroAccountID),
				zap.Error(err),
			)
			continue
		}

		if err := s.ApproveMatches(ctx, session.ID, "system:cron"); err != nil {
			s.logger.Error("scheduled reconciliation approve failed",
				zap.Int64("session_id", session.ID),
				zap.Int64("nostro_account_id", account.NostroAccountID),
				zap.Error(err),
			)
			continue
		}

		if err := s.CompleteSession(ctx, session.ID, "system:cron"); err != nil {
			s.logger.Error("scheduled reconciliation complete failed",
				zap.Int64("session_id", session.ID),
				zap.Int64("nostro_account_id", account.NostroAccountID),
				zap.Error(err),
			)
			continue
		}

		processed++
		s.logger.Info("scheduled reconciliation completed",
			zap.Int64("session_id", session.ID),
			zap.String("session_ref", sessionRef),
			zap.Int64("nostro_account_id", account.NostroAccountID),
			zap.Int("match_count", len(matches)),
		)
	}

	return processed, nil
}
