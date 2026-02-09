package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration.
type Config struct {
	App       AppConfig
	Database  DatabaseConfig
	Redis     RedisConfig
	Kafka     KafkaConfig
	JWT       JWTConfig
	Crypto    CryptoConfig
	Outbox    OutboxConfig
	DLQ       DLQConfig
	Security  SecurityConfig
	VA        VAConfig
	Embedding EmbeddingConfig
	SSE       SSEConfig
	Push      PushConfig
	Email     EmailConfig
	SMS       SMSConfig
	Auth      AuthConfig
	AuthURLs  AuthURLsConfig
	Privacy   PrivacyPolicyConfig
}

// PrivacyPolicyConfig points to the immutable privacy policy document in object storage (not stored in DB).
type PrivacyPolicyConfig struct {
	PolicyURI             string
	PolicyVersion         string
	PolicyEffectiveDate   string // RFC3339, optional
	PolicyContentSHA256   string
}

// PushConfig holds push notification provider settings.
type PushConfig struct {
	Provider          string // "expo", "fcm", "noop"
	ExpoAccessToken   string // Expo Push Service access token (optional)
	FCMCredentialsFile string // FCM service account JSON file (future)
	FCMProjectID       string // FCM project ID (future)
}

// EmailConfig holds email provider settings.
type EmailConfig struct {
	Provider string // "resend", "smtp", "noop"
	APIKey   string // Resend API key
	From     string // Default sender email (e.g., noreply@promeys.com)
}

// SMSConfig holds SMS provider settings.
type SMSConfig struct {
	Provider  string // "termii", "twilio", "noop"
	APIKey    string // Termii API key
	SenderID  string // Termii sender ID
	BaseURL   string // Termii API base URL
}

// AuthConfig holds auth flow security settings.
type AuthConfig struct {
	// OTP settings
	OTPDigits          int           // Number of digits in OTP (6)
	OTPExpiry          time.Duration // How long OTP remains valid
	OTPMaxAttempts     int           // Max verification attempts per OTP
	OTPCooldown        time.Duration // Cooldown between OTP requests

	// Reset token settings
	ResetTokenExpiry   time.Duration // How long reset link token remains valid

	// Verification settings
	VerificationRequired bool // Whether email verification is required for login
}

// AuthURLsConfig holds frontend URLs for auth flows.
type AuthURLsConfig struct {
	CustomerBase string // Base URL for customer frontend (e.g., https://app.promeys.com)
	BusinessBase string // Base URL for business frontend (e.g., https://business.promeys.com)
	AdminBase    string // Base URL for admin frontend (e.g., https://admin.promeys.com)
}

// EmbeddingConfig holds text embedding (OpenAI) settings for hybrid search.
type EmbeddingConfig struct {
	Enabled  bool
	Provider string
	APIKey   string
	Model    string
}

// SSEConfig holds Server-Sent Events configuration.
type SSEConfig struct {
	PollInterval     time.Duration // How often to poll for new events
	HeartbeatInterval time.Duration // How often to send heartbeat comments
	MaxBatchSize     int           // Maximum number of events to fetch per poll
}

// VAConfig holds virtual account provider settings.
type VAConfig struct {
	Provider string // "mock" or "paystack"
}

// AppConfig holds application settings.
type AppConfig struct {
	Env  string
	Port int
}

// DatabaseConfig holds PostgreSQL connection settings.
type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DSN returns the database connection string.
func (c DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.User, c.Password, c.Host, c.Port, c.Name, c.SSLMode,
	)
}

// RedisConfig holds Redis connection settings.
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

// Addr returns the Redis address.
func (c RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// KafkaConfig holds Kafka connection settings.
type KafkaConfig struct {
	Brokers  []string
	GroupID  string
	ClientID string
}

// JWTConfig holds JWT settings.
type JWTConfig struct {
	AccessSecret       string
	AccessTokenExpiry  time.Duration
	RefreshSecret      string
	RefreshTokenExpiry time.Duration
}

// CryptoConfig holds encryption settings.
type CryptoConfig struct {
	Key        string
	IV         string
	BcryptCost int
}

// OutboxConfig holds outbox worker settings.
type OutboxConfig struct {
	PollInterval time.Duration
	BatchSize    int
}

// DLQConfig holds dead letter queue settings.
type DLQConfig struct {
	Enabled    bool
	Topic      string
	MaxRetries int
}

// SecurityConfig holds security-related settings.
type SecurityConfig struct {
	// Cookie settings
	SecureCookie bool   // Use Secure flag on cookies (HTTPS only)
	CookieDomain string // Cookie domain (empty = current domain)

	// CORS settings
	CORSAllowedOrigins   []string
	CORSAllowCredentials bool

	// Rate limiting
	RateLimitEnabled         bool
	RateLimitAuthRequests    int           // Max requests for auth endpoints
	RateLimitAuthWindow      time.Duration // Window for auth rate limiting
	RateLimitDefaultRequests int           // Max requests for default endpoints
	RateLimitDefaultWindow   time.Duration // Window for default rate limiting

	// Account lockout
	LockoutEnabled       bool
	LockoutMaxAttempts   int           // Max failed login attempts
	LockoutDuration      time.Duration // How long account is locked
	LockoutAttemptWindow time.Duration // Window to track failed attempts
}

// Load loads configuration from environment variables.
func Load() (*Config, error) {
	// Load .env file if it exists (ignore error if not found)
	_ = godotenv.Load()

	cfg := &Config{
		App: AppConfig{
			Env:  getEnv("APP_ENV", "development"),
			Port: getEnvAsInt("PORT", 3000),
		},
		Database: DatabaseConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnvAsInt("DB_PORT", 5432),
			User:            getEnv("DB_USER", "postgres"),
			Password:        getEnv("DB_PASSWORD", "postgres"),
			Name:            getEnv("DB_NAME", "promeys"),
			SSLMode:         getEnv("DB_SSL_MODE", "disable"),
			MaxOpenConns:    getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvAsInt("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: getEnvAsDuration("DB_CONN_MAX_LIFETIME", 5*time.Minute),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnvAsInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvAsInt("REDIS_DB", 0),
		},
		Kafka: KafkaConfig{
			Brokers:  getEnvAsSlice("KAFKA_BROKERS", []string{"localhost:9092"}),
			GroupID:  getEnv("KAFKA_GROUP_ID", "promeys-api"),
			ClientID: getEnv("KAFKA_CLIENT_ID", "promeys-api"),
		},
		JWT: JWTConfig{
			AccessSecret:       getEnv("ACCESS_SECRET", ""),
			AccessTokenExpiry:  getEnvAsDuration("ACCESS_TOKEN_EXPIRY", 15*time.Minute),
			RefreshSecret:      getEnv("REFRESH_SECRET", ""),
			RefreshTokenExpiry: getEnvAsDuration("REFRESH_TOKEN_EXPIRY", 7*24*time.Hour),
		},
		Crypto: CryptoConfig{
			Key:        getEnv("ENCRYPTION_KEY", ""),
			IV:         getEnv("ENCRYPTION_IV", ""),
			BcryptCost: getEnvAsInt("BCRYPT_COST", 10),
		},
		Outbox: OutboxConfig{
			PollInterval: getEnvAsDuration("OUTBOX_POLL_INTERVAL", 1*time.Second),
			BatchSize:    getEnvAsInt("OUTBOX_BATCH_SIZE", 100),
		},
		DLQ: DLQConfig{
			Enabled:    getEnvAsBool("DLQ_ENABLED", true),
			Topic:      getEnv("DLQ_TOPIC", "dead-letter-queue"),
			MaxRetries: getEnvAsInt("DLQ_MAX_RETRIES", 5),
		},
		Security: SecurityConfig{
			SecureCookie:             getEnvAsBool("SECURE_COOKIE", true), // Default true for production
			CookieDomain:             getEnv("COOKIE_DOMAIN", ""),
			CORSAllowedOrigins:       getEnvAsSlice("CORS_ALLOWED_ORIGINS", []string{}),
			CORSAllowCredentials:     getEnvAsBool("CORS_ALLOW_CREDENTIALS", true),
			RateLimitEnabled:         getEnvAsBool("RATE_LIMIT_ENABLED", true),
			RateLimitAuthRequests:    getEnvAsInt("RATE_LIMIT_AUTH_REQUESTS", 5),
			RateLimitAuthWindow:      getEnvAsDuration("RATE_LIMIT_AUTH_WINDOW", time.Minute),
			RateLimitDefaultRequests: getEnvAsInt("RATE_LIMIT_DEFAULT_REQUESTS", 100),
			RateLimitDefaultWindow:   getEnvAsDuration("RATE_LIMIT_DEFAULT_WINDOW", time.Minute),
			LockoutEnabled:           getEnvAsBool("LOCKOUT_ENABLED", true),
			LockoutMaxAttempts:       getEnvAsInt("LOCKOUT_MAX_ATTEMPTS", 5),
			LockoutDuration:          getEnvAsDuration("LOCKOUT_DURATION", 30*time.Minute),
			LockoutAttemptWindow:     getEnvAsDuration("LOCKOUT_ATTEMPT_WINDOW", 15*time.Minute),
		},
		VA: VAConfig{
			Provider: getEnv("VA_PROVIDER", "mock"),
		},
		Embedding: EmbeddingConfig{
			Enabled:  getEnvAsBool("EMBEDDING_ENABLED", false),
			Provider: getEnv("EMBEDDING_PROVIDER", "openai"),
			APIKey:   getEnv("OPENAI_API_KEY", ""),
			Model:    getEnv("EMBEDDING_MODEL", "text-embedding-3-small"),
		},
		SSE: SSEConfig{
			PollInterval:      getEnvAsDuration("SSE_POLL_INTERVAL", 2*time.Second),
			HeartbeatInterval: getEnvAsDuration("SSE_HEARTBEAT_INTERVAL", 30*time.Second),
			MaxBatchSize:      getEnvAsInt("SSE_MAX_BATCH_SIZE", 100),
		},
		Push: PushConfig{
			Provider:          getEnv("PUSH_PROVIDER", "noop"), // "noop", "expo", "fcm"
			ExpoAccessToken:   getEnv("EXPO_ACCESS_TOKEN", ""),
			FCMCredentialsFile: getEnv("FCM_CREDENTIALS_FILE", ""),
			FCMProjectID:       getEnv("FCM_PROJECT_ID", ""),
		},
		Email: EmailConfig{
			Provider: getEnv("EMAIL_PROVIDER", "noop"), // "resend", "smtp", "noop"
			APIKey:   getEnv("RESEND_API_KEY", ""),
			From:     getEnv("RESEND_FROM", "noreply@promeys.com"),
		},
		SMS: SMSConfig{
			Provider: getEnv("SMS_PROVIDER", "noop"), // "termii", "twilio", "noop"
			APIKey:   getEnv("TERMII_API_KEY", ""),
			SenderID: getEnv("TERMII_SENDER_ID", "PROMEYS"),
			BaseURL:  getEnv("TERMII_BASE_URL", "https://api.ng.termii.com"),
		},
		Auth: AuthConfig{
			// Security: These defaults are production-safe.
			// Override via env vars only to loosen (dev) or tighten (high-security) policies.
			OTPDigits:            getEnvAsInt("AUTH_OTP_DIGITS", 6),                    // 6 digits is standard
			OTPExpiry:            getEnvAsDuration("AUTH_OTP_EXPIRY", 5*time.Minute),   // Short-lived
			OTPMaxAttempts:       getEnvAsInt("AUTH_OTP_MAX_ATTEMPTS", 3),                // Strict: max 3 tries
			OTPCooldown:          getEnvAsDuration("AUTH_OTP_COOLDOWN", 60*time.Second), // 1 min between requests
			ResetTokenExpiry:     getEnvAsDuration("AUTH_RESET_TOKEN_EXPIRY", 15*time.Minute), // Short-lived
			VerificationRequired: getEnvAsBool("AUTH_VERIFICATION_REQUIRED", true),       // Secure default: require verification
		},
		AuthURLs: AuthURLsConfig{
			CustomerBase: getEnv("AUTH_URL_CUSTOMER", "https://app.promeys.com"),
			BusinessBase: getEnv("AUTH_URL_BUSINESS", "https://business.promeys.com"),
			AdminBase:    getEnv("AUTH_URL_ADMIN", "https://admin.promeys.com"),
		},
		Privacy: PrivacyPolicyConfig{
			PolicyURI:           getEnv("PRIVACY_POLICY_URI", ""),
			PolicyVersion:       getEnv("PRIVACY_POLICY_VERSION", ""),
			PolicyEffectiveDate: getEnv("PRIVACY_POLICY_EFFECTIVE_DATE", ""),
			PolicyContentSHA256: getEnv("PRIVACY_POLICY_CONTENT_SHA256", ""),
		},
	}

	return cfg, nil
}

// MustLoad loads configuration and panics on error.
func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic("failed to load config: " + err.Error())
	}
	return cfg
}

// Helper functions

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}

func getEnvAsSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		// Simple comma-separated parsing
		var result []string
		start := 0
		for i := 0; i <= len(value); i++ {
			if i == len(value) || value[i] == ',' {
				item := value[start:i]
				if len(item) > 0 {
					result = append(result, item)
				}
				start = i + 1
			}
		}
		if len(result) > 0 {
			return result
		}
	}
	return defaultValue
}
