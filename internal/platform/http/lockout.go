package http

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	redispkg "github.com/promeys/promeys-go/internal/platform/redis"
)

// LockoutConfig defines account lockout settings.
type LockoutConfig struct {
	MaxFailedAttempts int           // Maximum failed attempts before lockout
	LockoutDuration   time.Duration // How long the account is locked
	AttemptWindow     time.Duration // Window to track failed attempts
}

// DefaultLockoutConfig returns sensible defaults for account lockout.
func DefaultLockoutConfig() LockoutConfig {
	return LockoutConfig{
		MaxFailedAttempts: 5,
		LockoutDuration:   30 * time.Minute,
		AttemptWindow:     15 * time.Minute,
	}
}

// AccountLockout provides Redis-based account lockout functionality.
type AccountLockout struct {
	redis  redis.Cmdable
	config LockoutConfig
}

// NewAccountLockout creates a new account lockout manager.
func NewAccountLockout(redis redis.Cmdable, config LockoutConfig) *AccountLockout {
	return &AccountLockout{
		redis:  redis,
		config: config,
	}
}

// lockoutKey returns the Redis key for tracking lockout.
func (al *AccountLockout) lockoutKey(userType, identifier string) string {
	return redispkg.Key("lockout", userType, identifier)
}

// attemptsKey returns the Redis key for tracking failed attempts.
func (al *AccountLockout) attemptsKey(userType, identifier string) string {
	return redispkg.Key("failed_attempts", userType, identifier)
}

// IsLocked checks if an account is currently locked.
func (al *AccountLockout) IsLocked(ctx context.Context, userType, identifier string) (bool, time.Duration, error) {
	key := al.lockoutKey(userType, identifier)
	ttl, err := al.redis.TTL(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return false, 0, nil
		}
		return false, 0, fmt.Errorf("check lockout: %w", err)
	}

	if ttl > 0 {
		return true, ttl, nil
	}
	return false, 0, nil
}

// RecordFailedAttempt records a failed login attempt.
// Returns (isNowLocked, remainingAttempts, error).
func (al *AccountLockout) RecordFailedAttempt(ctx context.Context, userType, identifier string) (bool, int, error) {
	attemptsKey := al.attemptsKey(userType, identifier)

	// Increment failed attempts counter
	count, err := al.redis.Incr(ctx, attemptsKey).Result()
	if err != nil {
		return false, 0, fmt.Errorf("increment failed attempts: %w", err)
	}

	// Set expiry on first attempt
	if count == 1 {
		if err := al.redis.Expire(ctx, attemptsKey, al.config.AttemptWindow).Err(); err != nil {
			return false, 0, fmt.Errorf("set attempts expiry: %w", err)
		}
	}

	remaining := max(0, al.config.MaxFailedAttempts-int(count))

	// Check if we should lock the account
	if int(count) >= al.config.MaxFailedAttempts {
		lockKey := al.lockoutKey(userType, identifier)
		if err := al.redis.Set(ctx, lockKey, "locked", al.config.LockoutDuration).Err(); err != nil {
			return false, remaining, fmt.Errorf("set lockout: %w", err)
		}
		// Clear the attempts counter since we're now locked
		al.redis.Del(ctx, attemptsKey)
		return true, 0, nil
	}

	return false, remaining, nil
}

// ResetAttempts clears failed login attempts (call on successful login).
func (al *AccountLockout) ResetAttempts(ctx context.Context, userType, identifier string) error {
	attemptsKey := al.attemptsKey(userType, identifier)
	if err := al.redis.Del(ctx, attemptsKey).Err(); err != nil {
		return fmt.Errorf("reset attempts: %w", err)
	}
	return nil
}

// GetFailedAttempts returns the current number of failed attempts.
func (al *AccountLockout) GetFailedAttempts(ctx context.Context, userType, identifier string) (int, error) {
	attemptsKey := al.attemptsKey(userType, identifier)
	val, err := al.redis.Get(ctx, attemptsKey).Result()
	if err != nil {
		if err == redis.Nil {
			return 0, nil
		}
		return 0, fmt.Errorf("get failed attempts: %w", err)
	}
	count, _ := strconv.Atoi(val)
	return count, nil
}

// UnlockAccount manually unlocks an account (admin action).
func (al *AccountLockout) UnlockAccount(ctx context.Context, userType, identifier string) error {
	lockKey := al.lockoutKey(userType, identifier)
	attemptsKey := al.attemptsKey(userType, identifier)

	pipe := al.redis.Pipeline()
	pipe.Del(ctx, lockKey)
	pipe.Del(ctx, attemptsKey)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("unlock account: %w", err)
	}
	return nil
}
