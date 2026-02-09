package joint

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/promeys/promeys-go/internal/platform/redis"
)

const (
	jointCacheKeyPrefix = "joint:"
	codeCharset         = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

// Service provides joint management functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
	redis  *redis.Client
}

// NewService creates a new joint service.
func NewService(db *postgres.DB, logger *zap.Logger, redis *redis.Client) *Service {
	return &Service{
		db:     db,
		logger: logger,
		redis:  redis,
	}
}

// Generate creates a new joint code.
func (s *Service) Generate(ctx context.Context, params GenerateJointParams) (*Joint, error) {
	// Check if active joint already exists
	existing, err := s.getActiveByParent(ctx, params.ParentID, params.ParentType)
	if err != nil {
		return nil, fmt.Errorf("check active joint: %w", err)
	}
	if existing != nil {
		return nil, ErrActiveJointExists
	}

	// Generate unique code
	code := s.generateCode()

	// Calculate expiry
	expiresIn := time.Duration(DefaultJointExpiryHours) * time.Hour
	if params.ExpiresIn != nil {
		expiresIn = *params.ExpiresIn
	}
	expiresAt := time.Now().Add(expiresIn)

	// Create joint
	createParams := CreateJointParams{
		Code:       code,
		Type:       params.Type,
		ParentID:   params.ParentID,
		ParentType: params.ParentType,
		ExpiresAt:  expiresAt,
		Metadata:   params.Metadata,
	}

	joint, err := s.create(ctx, createParams)
	if err != nil {
		return nil, fmt.Errorf("create joint: %w", err)
	}

	// Cache the joint
	s.cacheJoint(ctx, joint, expiresIn)

	s.logger.Info("joint generated",
		zap.String("joint_id", joint.ID),
		zap.String("code", joint.Code),
		zap.String("parent_id", joint.ParentID),
	)

	return joint, nil
}

// Use uses a joint code to link accounts.
func (s *Service) Use(ctx context.Context, params UseJointParams) (*Joint, error) {
	// Get joint by code
	joint, err := s.GetByCode(ctx, params.Code)
	if err != nil {
		return nil, fmt.Errorf("use joint code: %w", err)
	}

	// Validate joint status
	switch joint.Status {
	case JointStatusUsed:
		return nil, ErrJointAlreadyUsed
	case JointStatusExpired:
		return nil, ErrJointExpired
	case JointStatusRevoked:
		return nil, ErrJointRevoked
	}

	// Check if expired
	if time.Now().After(joint.ExpiresAt) {
		return nil, ErrJointExpired
	}

	// Prevent self-linking
	if joint.ParentID == params.ChildID {
		return nil, ErrSelfLinking
	}

	// Mark as used
	joint, err = s.markUsed(ctx, joint.ID, params.ChildID, params.ChildType)
	if err != nil {
		return nil, fmt.Errorf("mark joint used: %w", err)
	}

	// Invalidate cache
	s.invalidateCache(ctx, params.Code)

	s.logger.Info("joint used",
		zap.String("joint_id", joint.ID),
		zap.String("code", joint.Code),
		zap.String("child_id", params.ChildID),
	)

	return joint, nil
}

// Get retrieves a joint by ID.
func (s *Service) Get(ctx context.Context, id string) (*Joint, error) {
	joint, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get joint: %w", err)
	}
	return joint, nil
}

// GetByCode retrieves a joint by code with caching.
func (s *Service) GetByCode(ctx context.Context, code string) (*Joint, error) {
	// Try cache first
	cacheKey := jointCacheKeyPrefix + code
	cached, err := s.redis.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		var joint Joint
		if err := json.Unmarshal([]byte(cached), &joint); err == nil {
			return &joint, nil
		}
	}

	// Get from database
	joint, err := s.getByCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("get joint by code: %w", err)
	}

	// Cache if still active
	if joint.Status == JointStatusActive && time.Now().Before(joint.ExpiresAt) {
		ttl := time.Until(joint.ExpiresAt)
		s.cacheJoint(ctx, joint, ttl)
	}

	return joint, nil
}

// GetActiveByParent retrieves the active joint for a parent.
func (s *Service) GetActiveByParent(ctx context.Context, parentID, parentType string) (*Joint, error) {
	joint, err := s.getActiveByParent(ctx, parentID, parentType)
	if err != nil {
		return nil, fmt.Errorf("get active joint: %w", err)
	}
	return joint, nil
}

// List retrieves a paginated list of joints.
func (s *Service) List(ctx context.Context, filter Filter) ([]Joint, int64, error) {
	joints, total, err := s.list(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list joints: %w", err)
	}
	return joints, total, nil
}

// Revoke revokes a joint code.
func (s *Service) Revoke(ctx context.Context, id, parentID string) (*Joint, error) {
	// Get joint first to validate ownership
	joint, err := s.get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get joint for revoke: %w", err)
	}

	// Validate ownership
	if joint.ParentID != parentID {
		return nil, ErrUnauthorized
	}

	// Only active joints can be revoked
	if joint.Status != JointStatusActive {
		return nil, ErrJointAlreadyUsed
	}

	// Revoke
	joint, err = s.revoke(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("revoke joint: %w", err)
	}

	// Invalidate cache
	s.invalidateCache(ctx, joint.Code)

	s.logger.Info("joint revoked",
		zap.String("joint_id", joint.ID),
		zap.String("code", joint.Code),
	)

	return joint, nil
}

// CleanupExpired marks expired joints.
func (s *Service) CleanupExpired(ctx context.Context) (int, error) {
	count, err := s.cleanupExpired(ctx)
	if err != nil {
		return 0, fmt.Errorf("cleanup expired joints: %w", err)
	}

	if count > 0 {
		s.logger.Info("expired joints cleaned up", zap.Int("count", count))
	}

	return count, nil
}

// ValidateOwnership validates that the user can access the joint.
func (s *Service) ValidateOwnership(ctx context.Context, jointID, userID, userType string) error {
	joint, err := s.get(ctx, jointID)
	if err != nil {
		return fmt.Errorf("validate joint ownership: %w", err)
	}

	// Parent can always access
	if joint.ParentID == userID && joint.ParentType == userType {
		return nil
	}

	// Child can access if linked
	if joint.ChildID != nil && *joint.ChildID == userID {
		if joint.ChildType != nil && *joint.ChildType == userType {
			return nil
		}
	}

	return ErrUnauthorized
}

// generateCode generates a unique joint code.
func (s *Service) generateCode() string {
	code := make([]byte, JointCodeLength)
	charsetLen := big.NewInt(int64(len(codeCharset)))

	for i := 0; i < JointCodeLength; i++ {
		num, _ := rand.Int(rand.Reader, charsetLen)
		code[i] = codeCharset[num.Int64()]
	}

	return string(code)
}

// cacheJoint caches the joint in Redis.
func (s *Service) cacheJoint(ctx context.Context, joint *Joint, ttl time.Duration) {
	cacheKey := jointCacheKeyPrefix + joint.Code
	if data, err := json.Marshal(joint); err == nil {
		s.redis.Set(ctx, cacheKey, string(data), ttl)
	}
}

// invalidateCache removes the joint from cache.
func (s *Service) invalidateCache(ctx context.Context, code string) {
	cacheKey := jointCacheKeyPrefix + code
	s.redis.Del(ctx, cacheKey)
}
