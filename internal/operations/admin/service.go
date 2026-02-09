package admin

import (
	"context"
	"fmt"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides admin management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
}

// NewService creates a new admin service.
func NewService(db *postgres.DB, logger *zap.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}

// Create creates a new admin.
// Password is hashed by the database trigger trg_admin_hash_password.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Admin, error) {
	id := idgen.New()

	admin, err := s.create(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("create admin: %w", err)
	}

	s.logger.Info("admin created",
		zap.String("admin_id", admin.ID),
		zap.String("email", admin.Email),
	)

	return admin, nil
}

// Get retrieves an admin by ID.
func (s *Service) Get(ctx context.Context, id string) (*Admin, error) {
	admin, err := s.getByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get admin: %w", err)
	}
	return admin, nil
}

// GetByEmail retrieves an admin by email (includes password for auth).
func (s *Service) GetByEmail(ctx context.Context, email string) (*Admin, error) {
	admin, err := s.getByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("get admin by email: %w", err)
	}
	return admin, nil
}

// List retrieves a paginated list of admins.
func (s *Service) List(ctx context.Context, filter Filter) ([]Admin, int64, error) {
	admins, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list admins: %w", err)
	}
	return admins, total, nil
}

// Update updates an admin's profile.
func (s *Service) Update(ctx context.Context, id string, params UpdateParams) (*Admin, error) {
	admin, err := s.update(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update admin: %w", err)
	}

	s.logger.Info("admin updated",
		zap.String("admin_id", admin.ID),
	)

	return admin, nil
}

// Delete removes an admin.
func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.deleteAdmin(ctx, id); err != nil {
		return fmt.Errorf("delete admin: %w", err)
	}

	s.logger.Info("admin deleted",
		zap.String("admin_id", id),
	)

	return nil
}

// VerifyPassword verifies an admin's credentials.
// Returns the admin if credentials are valid.
func (s *Service) VerifyPassword(ctx context.Context, email, password string) (*Admin, error) {
	admin, err := s.getByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Check account status
	if !admin.IsActive {
		return nil, ErrInactive
	}

	// Check lock status
	if admin.LockedUntil != nil && admin.LockedUntil.After(time.Now()) {
		return nil, ErrLocked
	}

	// Use database function to compare password
	valid, err := s.comparePassword(ctx, admin.ID, password)
	if err != nil {
		return nil, fmt.Errorf("compare password: %w", err)
	}

	if !valid {
		return nil, ErrInvalidCredentials
	}

	return admin, nil
}

// UpdateLastLogin updates the last_login_at timestamp.
func (s *Service) UpdateLastLogin(ctx context.Context, id string) error {
	return s.updateLastLogin(ctx, id)
}

// IncrementFailedLogin increments the failed login attempts counter.
func (s *Service) IncrementFailedLogin(ctx context.Context, id string) error {
	return s.incrementFailedLogin(ctx, id)
}

// ResetFailedLogin resets the failed login attempts counter.
func (s *Service) ResetFailedLogin(ctx context.Context, id string) error {
	return s.resetFailedLogin(ctx, id)
}
