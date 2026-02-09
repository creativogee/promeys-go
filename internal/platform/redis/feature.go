package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	featureFlagsKey = "feature_flags"
	featureFlagTTL  = 5 * time.Minute
)

// FeatureFlags provides feature flag operations.
type FeatureFlags struct {
	client *Client
}

// NewFeatureFlags creates a new feature flags service.
func NewFeatureFlags(client *Client) *FeatureFlags {
	return &FeatureFlags{client: client}
}

// FeatureFlag represents a feature flag.
type FeatureFlag struct {
	Name        string      `json:"name"`
	Enabled     bool        `json:"enabled"`
	Description string      `json:"description,omitempty"`
	Config      interface{} `json:"config,omitempty"`
}

// IsEnabled checks if a feature flag is enabled.
func (f *FeatureFlags) IsEnabled(ctx context.Context, name string) (bool, error) {
	flag, err := f.Get(ctx, name)
	if err != nil {
		if errors.Is(err, ErrCacheMiss) {
			return false, nil
		}
		return false, err
	}
	return flag.Enabled, nil
}

// Get retrieves a feature flag by name.
func (f *FeatureFlags) Get(ctx context.Context, name string) (*FeatureFlag, error) {
	data, err := f.client.HGet(ctx, featureFlagsKey, name).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrCacheMiss
		}
		return nil, fmt.Errorf("get feature flag: %w", err)
	}

	var flag FeatureFlag
	if err := json.Unmarshal([]byte(data), &flag); err != nil {
		return nil, fmt.Errorf("unmarshal feature flag: %w", err)
	}

	return &flag, nil
}

// Set creates or updates a feature flag.
func (f *FeatureFlags) Set(ctx context.Context, flag FeatureFlag) error {
	data, err := json.Marshal(flag)
	if err != nil {
		return fmt.Errorf("marshal feature flag: %w", err)
	}

	if err := f.client.HSet(ctx, featureFlagsKey, flag.Name, data).Err(); err != nil {
		return fmt.Errorf("set feature flag: %w", err)
	}

	return nil
}

// Delete removes a feature flag.
func (f *FeatureFlags) Delete(ctx context.Context, name string) error {
	return f.client.HDel(ctx, featureFlagsKey, name).Err()
}

// List returns all feature flags.
func (f *FeatureFlags) List(ctx context.Context) ([]FeatureFlag, error) {
	data, err := f.client.HGetAll(ctx, featureFlagsKey).Result()
	if err != nil {
		return nil, fmt.Errorf("list feature flags: %w", err)
	}

	flags := make([]FeatureFlag, 0, len(data))
	for _, v := range data {
		var flag FeatureFlag
		if err := json.Unmarshal([]byte(v), &flag); err != nil {
			continue
		}
		flags = append(flags, flag)
	}

	return flags, nil
}

// Enable enables a feature flag.
func (f *FeatureFlags) Enable(ctx context.Context, name string) error {
	flag, err := f.Get(ctx, name)
	if err != nil && !errors.Is(err, ErrCacheMiss) {
		return err
	}

	if flag == nil {
		flag = &FeatureFlag{Name: name}
	}

	flag.Enabled = true
	return f.Set(ctx, *flag)
}

// Disable disables a feature flag.
func (f *FeatureFlags) Disable(ctx context.Context, name string) error {
	flag, err := f.Get(ctx, name)
	if err != nil && !errors.Is(err, ErrCacheMiss) {
		return err
	}

	if flag == nil {
		flag = &FeatureFlag{Name: name}
	}

	flag.Enabled = false
	return f.Set(ctx, *flag)
}
