package sponsor

import (
	"context"
	"errors"
	"fmt"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides sponsor functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new sponsor service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// --- Sponsor Methods ---

// CreateSponsor creates a new sponsor.
func (s *Service) CreateSponsor(ctx context.Context, params CreateSponsorParams) (*Sponsor, error) {
	sponsor, err := s.createSponsor(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create sponsor: %w", err)
	}

	s.logger.Info("sponsor created",
		zap.Int64("id", sponsor.ID),
		zap.String("code", sponsor.Code),
		zap.String("name", sponsor.Name),
	)

	return sponsor, nil
}

// GetSponsor retrieves a sponsor by ID.
func (s *Service) GetSponsor(ctx context.Context, id int64) (*Sponsor, error) {
	sponsor, err := s.getSponsor(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get sponsor: %w", err)
	}
	return sponsor, nil
}

// GetSponsorByCode retrieves a sponsor by code.
func (s *Service) GetSponsorByCode(ctx context.Context, code string) (*Sponsor, error) {
	sponsor, err := s.getSponsorByCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("get sponsor by code: %w", err)
	}
	return sponsor, nil
}

// ListSponsors lists sponsors with optional filtering.
func (s *Service) ListSponsors(ctx context.Context, filter SponsorFilter) ([]Sponsor, int64, error) {
	sponsors, total, err := s.listSponsors(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list sponsors: %w", err)
	}
	return sponsors, total, nil
}

// UpdateSponsor updates a sponsor.
func (s *Service) UpdateSponsor(ctx context.Context, id int64, params UpdateSponsorParams) (*Sponsor, error) {
	// Verify sponsor exists
	_, err := s.getSponsor(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("update sponsor: %w", err)
	}

	sponsor, err := s.updateSponsor(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update sponsor: %w", err)
	}

	s.logger.Info("sponsor updated", zap.Int64("id", sponsor.ID))

	return sponsor, nil
}

// ActivateSponsor activates a sponsor.
func (s *Service) ActivateSponsor(ctx context.Context, id int64) error {
	// Verify sponsor exists
	_, err := s.getSponsor(ctx, id)
	if err != nil {
		return fmt.Errorf("activate sponsor: %w", err)
	}

	if err := s.setSponsorActive(ctx, id, true); err != nil {
		return fmt.Errorf("activate sponsor: %w", err)
	}

	s.logger.Info("sponsor activated", zap.Int64("id", id))

	return nil
}

// DeactivateSponsor deactivates a sponsor.
func (s *Service) DeactivateSponsor(ctx context.Context, id int64) error {
	// Verify sponsor exists
	_, err := s.getSponsor(ctx, id)
	if err != nil {
		return fmt.Errorf("deactivate sponsor: %w", err)
	}

	if err := s.setSponsorActive(ctx, id, false); err != nil {
		return fmt.Errorf("deactivate sponsor: %w", err)
	}

	s.logger.Info("sponsor deactivated", zap.Int64("id", id))

	return nil
}

// --- Nostro Account Methods ---

// CreateNostroAccount creates a new nostro account.
func (s *Service) CreateNostroAccount(ctx context.Context, params CreateNostroAccountParams) (*NostroAccount, error) {
	// Verify sponsor exists and is active
	sponsor, err := s.getSponsor(ctx, params.SponsorID)
	if err != nil {
		return nil, fmt.Errorf("create nostro account: %w", err)
	}
	if !sponsor.IsActive {
		return nil, ErrSponsorInactive
	}

	account, err := s.createNostroAccount(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create nostro account: %w", err)
	}

	s.logger.Info("nostro account created",
		zap.Int64("id", account.ID),
		zap.Int64("sponsor_id", account.SponsorID),
		zap.String("account_number", account.AccountNumber),
	)

	return account, nil
}

// GetNostroAccount retrieves a nostro account by ID.
func (s *Service) GetNostroAccount(ctx context.Context, id int64) (*NostroAccount, error) {
	account, err := s.getNostroAccount(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get nostro account: %w", err)
	}
	return account, nil
}

// GetPrimaryNostroAccount retrieves the primary nostro account for a sponsor and currency.
func (s *Service) GetPrimaryNostroAccount(ctx context.Context, sponsorID int64, currency string) (*NostroAccount, error) {
	account, err := s.getPrimaryNostroAccount(ctx, sponsorID, currency)
	if err != nil {
		return nil, fmt.Errorf("get primary nostro account: %w", err)
	}
	return account, nil
}

// ListNostroAccounts lists nostro accounts for a sponsor.
func (s *Service) ListNostroAccounts(ctx context.Context, sponsorID int64) ([]NostroAccount, error) {
	accounts, err := s.listNostroAccounts(ctx, sponsorID)
	if err != nil {
		return nil, fmt.Errorf("list nostro accounts: %w", err)
	}
	return accounts, nil
}

// UpdateNostroAccount updates a nostro account.
func (s *Service) UpdateNostroAccount(ctx context.Context, id int64, params UpdateNostroAccountParams) (*NostroAccount, error) {
	// Verify account exists
	_, err := s.getNostroAccount(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("update nostro account: %w", err)
	}

	account, err := s.updateNostroAccount(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update nostro account: %w", err)
	}

	s.logger.Info("nostro account updated", zap.Int64("id", account.ID))

	return account, nil
}

// SetPrimaryNostroAccount sets a nostro account as the primary for its sponsor and currency.
func (s *Service) SetPrimaryNostroAccount(ctx context.Context, id int64) error {
	account, err := s.getNostroAccount(ctx, id)
	if err != nil {
		return fmt.Errorf("set primary nostro account: %w", err)
	}

	if err := s.setPrimaryNostroAccount(ctx, account.SponsorID, account.Currency, id); err != nil {
		return fmt.Errorf("set primary nostro account: %w", err)
	}

	s.logger.Info("nostro account set as primary",
		zap.Int64("id", id),
		zap.Int64("sponsor_id", account.SponsorID),
		zap.String("currency", account.Currency),
	)

	return nil
}

// ActivateNostroAccount activates a nostro account.
func (s *Service) ActivateNostroAccount(ctx context.Context, id int64) error {
	_, err := s.getNostroAccount(ctx, id)
	if err != nil {
		return fmt.Errorf("activate nostro account: %w", err)
	}

	if err := s.setNostroAccountActive(ctx, id, true); err != nil {
		return fmt.Errorf("activate nostro account: %w", err)
	}

	s.logger.Info("nostro account activated", zap.Int64("id", id))

	return nil
}

// DeactivateNostroAccount deactivates a nostro account.
func (s *Service) DeactivateNostroAccount(ctx context.Context, id int64) error {
	_, err := s.getNostroAccount(ctx, id)
	if err != nil {
		return fmt.Errorf("deactivate nostro account: %w", err)
	}

	if err := s.setNostroAccountActive(ctx, id, false); err != nil {
		return fmt.Errorf("deactivate nostro account: %w", err)
	}

	s.logger.Info("nostro account deactivated", zap.Int64("id", id))

	return nil
}

// --- Instruction Methods ---

// CreateInstruction creates a new payment instruction.
func (s *Service) CreateInstruction(ctx context.Context, params CreateInstructionParams) (*Instruction, error) {
	// Verify sponsor exists and is active
	sponsor, err := s.getSponsor(ctx, params.SponsorID)
	if err != nil {
		return nil, fmt.Errorf("create instruction: %w", err)
	}
	if !sponsor.IsActive {
		return nil, ErrSponsorInactive
	}

	// Verify nostro account if specified
	if params.SponsorNostroAccountID != nil {
		account, err := s.getNostroAccount(ctx, *params.SponsorNostroAccountID)
		if err != nil {
			return nil, fmt.Errorf("create instruction: %w", err)
		}
		if !account.IsActive {
			return nil, ErrNostroAccountInactive
		}
	}

	// Set default max attempts
	if params.MaxAttempts <= 0 {
		params.MaxAttempts = 3
	}

	instruction, err := s.createInstruction(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create instruction: %w", err)
	}

	s.logger.Info("instruction created",
		zap.Int64("id", instruction.ID),
		zap.String("instruction_id", instruction.InstructionID),
		zap.String("transaction_id", instruction.TransactionID),
	)

	return instruction, nil
}

// GetInstruction retrieves an instruction by ID.
func (s *Service) GetInstruction(ctx context.Context, id int64) (*Instruction, error) {
	instruction, err := s.getInstruction(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get instruction: %w", err)
	}
	return instruction, nil
}

// GetInstructionByReference retrieves an instruction by reference.
func (s *Service) GetInstructionByReference(ctx context.Context, ref string) (*Instruction, error) {
	instruction, err := s.getInstructionByReference(ctx, ref)
	if err != nil {
		return nil, fmt.Errorf("get instruction by reference: %w", err)
	}
	return instruction, nil
}

// UpdateInstructionStatus updates the status of an instruction.
func (s *Service) UpdateInstructionStatus(ctx context.Context, id int64, params UpdateInstructionStatusParams) error {
	instruction, err := s.getInstruction(ctx, id)
	if err != nil {
		return fmt.Errorf("update instruction status: %w", err)
	}

	// Validate status transition
	if instruction.Status == InstructionStatusCompleted {
		return ErrInstructionAlreadyCompleted
	}
	if instruction.Status == InstructionStatusFailed {
		return ErrInstructionAlreadyFailed
	}

	if err := s.updateInstructionStatus(ctx, id, params); err != nil {
		if errors.Is(err, ErrInstructionTerminal) {
			instruction, _ := s.getInstruction(ctx, id)
			if instruction != nil && instruction.Status == InstructionStatusCompleted {
				return ErrInstructionAlreadyCompleted
			}
			return ErrInstructionAlreadyFailed
		}
		return fmt.Errorf("update instruction status: %w", err)
	}

	s.logger.Info("instruction status updated",
		zap.Int64("id", id),
		zap.String("status", params.Status),
	)

	return nil
}

// ListPendingInstructions lists instructions pending processing.
func (s *Service) ListPendingInstructions(ctx context.Context) ([]Instruction, error) {
	instructions, err := s.listPendingInstructions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list pending instructions: %w", err)
	}
	return instructions, nil
}

// ListInstructions lists instructions with optional filtering.
func (s *Service) ListInstructions(ctx context.Context, filter InstructionFilter) ([]Instruction, int64, error) {
	instructions, total, err := s.listInstructions(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list instructions: %w", err)
	}
	return instructions, total, nil
}

// IncrementInstructionAttempt increments the attempt count for an instruction.
func (s *Service) IncrementInstructionAttempt(ctx context.Context, id int64) error {
	if err := s.incrementInstructionAttempt(ctx, id); err != nil {
		return fmt.Errorf("increment instruction attempt: %w", err)
	}
	return nil
}
