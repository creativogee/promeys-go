package http

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"go.uber.org/zap"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/redis"
	"github.com/promeys/promeys-go/internal/platform/tracing"
)

// Middleware is a function that wraps an http.Handler.
type Middleware func(http.Handler) http.Handler

// Chain chains multiple middlewares together.
func Chain(middlewares ...Middleware) Middleware {
	return func(next http.Handler) http.Handler {
		for i := len(middlewares) - 1; i >= 0; i-- {
			next = middlewares[i](next)
		}
		return next
	}
}

// ContextKey is a type for context keys.
type ContextKey string

const (
	// RequestIDKey is the context key for request ID.
	RequestIDKey ContextKey = "request_id"
	// UserIDKey is the context key for user ID.
	UserIDKey ContextKey = "user_id"
	// UserTypeKey is the context key for user type.
	UserTypeKey ContextKey = "user_type"
)

// RequestID adds a request ID and trace context to each request.
func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Handle request ID
			requestID := r.Header.Get("X-Request-ID")
			if requestID == "" {
				requestID = idgen.New()
			}

			// Extract or create trace context first (ExtractFromHTTP replaces ctx)
			ctx := tracing.ExtractFromHTTP(r)
			if tracing.GetTraceID(ctx) == "" {
				ctx = tracing.WithTraceID(ctx, requestID) // Use request ID as trace ID
			}
			ctx, _ = tracing.StartSpan(ctx, r.Method+" "+r.URL.Path)
			// Attach request ID to context after tracing so it is not lost
			ctx = context.WithValue(ctx, RequestIDKey, requestID)

			// Set response headers
			w.Header().Set("X-Request-ID", requestID)
			w.Header().Set(tracing.HeaderTraceID, tracing.GetTraceID(ctx))
			w.Header().Set(tracing.HeaderSpanID, tracing.GetSpanID(ctx))

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetRequestID gets the request ID from context.
func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(RequestIDKey).(string); ok {
		return id
	}
	return ""
}

// GetUserID gets the user ID from context.
func GetUserID(ctx context.Context) string {
	if id, ok := ctx.Value(UserIDKey).(string); ok {
		return id
	}
	return ""
}

// GetUserType gets the user type from context.
func GetUserType(ctx context.Context) string {
	if userType, ok := ctx.Value(UserTypeKey).(string); ok {
		return userType
	}
	return ""
}

// WithUserID adds a user ID to the context.
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, UserIDKey, userID)
}

// WithUserType adds a user type to the context.
func WithUserType(ctx context.Context, userType string) context.Context {
	return context.WithValue(ctx, UserTypeKey, userType)
}

const maxLoggedErrorBody = 2048

// responseWriter wraps http.ResponseWriter to capture status code and (for 4xx/5xx) a bounded JSON body for logs.
type responseWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
	errBody     bytes.Buffer
}

func (w *responseWriter) WriteHeader(status int) {
	if !w.wroteHeader {
		w.status = status
		w.wroteHeader = true
		w.ResponseWriter.WriteHeader(status)
	}
}

func (w *responseWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	if w.status >= 400 && w.errBody.Len() < maxLoggedErrorBody {
		remain := maxLoggedErrorBody - w.errBody.Len()
		if len(b) > remain {
			_, _ = w.errBody.Write(b[:remain])
		} else {
			_, _ = w.errBody.Write(b)
		}
	}
	return w.ResponseWriter.Write(b)
}

// Logger logs HTTP requests with trace context.
func Logger(logger *zap.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			wrapped := &responseWriter{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(wrapped, r)

			fields := []zap.Field{
				zap.Duration("duration", time.Since(start)),
				zap.String("request_id", GetRequestID(r.Context())),
				zap.String("trace_id", tracing.GetTraceID(r.Context())),
				zap.String("span_id", tracing.GetSpanID(r.Context())),
				zap.String("remote_addr", r.RemoteAddr),
				zap.String("user_agent", r.UserAgent()),
				zap.Int("status", wrapped.status),
			}
			if wrapped.status >= 400 && wrapped.errBody.Len() > 0 {
				fields = append(fields, zap.String("response_body", wrapped.errBody.String()))
			}
			msg := fmt.Sprintf("%s %s %d", r.Method, r.URL.Path, wrapped.status)
			if wrapped.status >= 400 {
				logger.Warn(msg, fields...)
			} else {
				logger.Info(msg, fields...)
			}
		})
	}
}

// Recovery recovers from panics.
func Recovery(logger *zap.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					logger.Error("panic recovered",
						zap.Any("error", err),
						zap.String("stack", string(debug.Stack())),
						zap.String("request_id", GetRequestID(r.Context())),
						zap.String("trace_id", tracing.GetTraceID(r.Context())),
						zap.String("span_id", tracing.GetSpanID(r.Context())),
						zap.String("path", r.URL.Path),
					)
					InternalError(w, "")
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// CORS adds CORS headers to responses.
func CORS(allowedOrigins []string, allowCredentials bool) Middleware {
	originSet := make(map[string]bool)
	for _, origin := range allowedOrigins {
		originSet[origin] = true
	}
	allowAll := originSet["*"]

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")

			if allowAll || originSet[origin] {
				w.Header().Set("Access-Control-Allow-Origin", origin)
			}

			if allowCredentials {
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}

			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-Request-ID, Idempotency-Key")
			w.Header().Set("Access-Control-Max-Age", "86400")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// Timeout adds a timeout to the request context.
func Timeout(duration time.Duration) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), duration)
			defer cancel()

			done := make(chan struct{})
			go func() {
				next.ServeHTTP(w, r.WithContext(ctx))
				close(done)
			}()

			select {
			case <-done:
				return
			case <-ctx.Done():
				Error(w, http.StatusGatewayTimeout, "TIMEOUT", "Request timeout")
			}
		})
	}
}

// ContentType sets the Content-Type header.
func ContentType(contentType string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", contentType)
			next.ServeHTTP(w, r)
		})
	}
}

// SecureHeaders adds security headers to responses.
func SecureHeaders() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("X-XSS-Protection", "1; mode=block")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

			// Swagger UI requires inline scripts, styles, and data: URIs for images.
			if strings.HasPrefix(r.URL.Path, "/swagger/") {
				w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:")
			} else {
				w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
			}

			next.ServeHTTP(w, r)
		})
	}
}

// idempotencyRecorder captures response status and body for caching.
type idempotencyRecorder struct {
	http.ResponseWriter
	status int
	body   *bytes.Buffer
}

func (r *idempotencyRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *idempotencyRecorder) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

// RequireIdempotencyKey returns 400 if Idempotency-Key header is missing for POST/PUT/PATCH.
// Use this middleware on endpoints that must enforce idempotency (e.g. transfers, funding).
func RequireIdempotencyKey() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost && r.Method != http.MethodPut && r.Method != http.MethodPatch {
				next.ServeHTTP(w, r)
				return
			}
			if r.Header.Get("Idempotency-Key") == "" {
				Error(w, http.StatusBadRequest, "IDEMPOTENCY_KEY_REQUIRED", "Idempotency-Key header is required for this endpoint")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Idempotency provides idempotency support for mutating HTTP requests.
// When a client sends an Idempotency-Key header, the middleware:
//   - Returns a cached response if the key was already processed
//   - Acquires a lock to prevent concurrent processing of the same key
//   - Caches the response after processing for future replay
func Idempotency(redisClient *redis.Client, ttl time.Duration) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Only apply to mutating methods
			if r.Method != http.MethodPost && r.Method != http.MethodPut && r.Method != http.MethodPatch {
				next.ServeHTTP(w, r)
				return
			}

			key := r.Header.Get("Idempotency-Key")
			if key == "" {
				next.ServeHTTP(w, r)
				return
			}

			cacheKey := redis.Key("idempotency", key, r.Method, r.URL.Path)
			lockKey := redis.Key("idempotency", key, r.Method, r.URL.Path, "lock")

			// Check for cached response
			cached, err := redisClient.Get(r.Context(), cacheKey)
			if err == nil && cached != "" {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Idempotent-Replayed", "true")
				w.Write([]byte(cached))
				return
			}

			// Acquire processing lock
			acquired, _ := redisClient.SetNX(r.Context(), lockKey, "1", 30*time.Second)
			if !acquired {
				Error(w, http.StatusConflict, "IDEMPOTENCY_CONFLICT",
					"A request with this idempotency key is already being processed")
				return
			}

			// Capture response
			recorder := &idempotencyRecorder{
				ResponseWriter: w,
				status:         http.StatusOK,
				body:           &bytes.Buffer{},
			}
			next.ServeHTTP(recorder, r)

			// Only cache successful responses (2xx). Failed requests (4xx, 5xx) are not cached
			// so retries get a fresh attempt instead of replaying the failure.
			if recorder.status >= 200 && recorder.status < 300 {
				_ = redisClient.Set(r.Context(), cacheKey, recorder.body.String(), ttl)
			}

			// Clean up lock
			_ = redisClient.Del(r.Context(), lockKey)
		})
	}
}
