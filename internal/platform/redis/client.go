package redis

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/platform/config"
)

// KeyPrefix is the base prefix for all Redis keys in this application.
const KeyPrefix = "promeys"

// Key returns the full Redis key with promeys prefix.
// Use this for all Redis keys, including when using the raw go-redis client.
// Example: redis.Key("lockout", userType, identifier) => "promeys:lockout:customer:email@x.com"
func Key(parts ...string) string {
	if len(parts) == 0 {
		return KeyPrefix
	}
	s := strings.Join(parts, ":")
	if strings.HasPrefix(s, KeyPrefix+":") {
		return s
	}
	return KeyPrefix + ":" + s
}

// Client wraps the Redis client.
type Client struct {
	*redis.Client
	logger *zap.Logger
}

// key returns the full key with promeys prefix.
func (c *Client) key(k string) string {
	return Key(k)
}

// Key returns the full key with promeys prefix (for use in Scan patterns, etc.).
func (c *Client) Key(k string) string {
	return Key(k)
}

// New creates a new Redis client.
func New(cfg config.RedisConfig, logger *zap.Logger) (*Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr(),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// Verify connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	logger.Info("redis connected",
		zap.String("addr", cfg.Addr()),
		zap.Int("db", cfg.DB),
	)

	return &Client{Client: client, logger: logger}, nil
}

// Close closes the Redis connection.
func (c *Client) Close() error {
	c.logger.Info("closing redis connection")
	return c.Client.Close()
}

// Set stores a value with an expiration time.
func (c *Client) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.Client.Set(ctx, c.key(key), value, expiration).Err()
}

// Get retrieves a value by key.
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.Client.Get(ctx, c.key(key)).Result()
}

// Del deletes one or more keys.
func (c *Client) Del(ctx context.Context, keys ...string) error {
	prefixed := make([]string, len(keys))
	for i, k := range keys {
		prefixed[i] = c.key(k)
	}
	return c.Client.Del(ctx, prefixed...).Err()
}

// Exists checks if keys exist.
func (c *Client) Exists(ctx context.Context, keys ...string) (int64, error) {
	prefixed := make([]string, len(keys))
	for i, k := range keys {
		prefixed[i] = c.key(k)
	}
	return c.Client.Exists(ctx, prefixed...).Result()
}

// Expire sets a timeout on a key.
func (c *Client) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return c.Client.Expire(ctx, c.key(key), expiration).Err()
}

// TTL returns the remaining time to live of a key.
func (c *Client) TTL(ctx context.Context, key string) (time.Duration, error) {
	return c.Client.TTL(ctx, c.key(key)).Result()
}

// Incr increments a key's integer value by one.
func (c *Client) Incr(ctx context.Context, key string) (int64, error) {
	return c.Client.Incr(ctx, c.key(key)).Result()
}

// IncrBy increments a key's integer value by a given amount.
func (c *Client) IncrBy(ctx context.Context, key string, value int64) (int64, error) {
	return c.Client.IncrBy(ctx, c.key(key), value).Result()
}

// SetNX sets a key only if it does not exist.
func (c *Client) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	return c.Client.SetNX(ctx, c.key(key), value, expiration).Result()
}
