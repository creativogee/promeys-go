package tracing

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"
)

// Context keys for tracing.
type contextKey string

const (
	traceIDKey  contextKey = "trace_id"
	spanIDKey   contextKey = "span_id"
	parentIDKey contextKey = "parent_span_id"
)

// HTTP header names for trace propagation.
const (
	HeaderTraceID      = "X-Trace-ID"
	HeaderSpanID       = "X-Span-ID"
	HeaderParentSpanID = "X-Parent-Span-ID"
)

// Kafka header names for trace propagation.
const (
	KafkaTraceID      = "trace_id"
	KafkaSpanID       = "span_id"
	KafkaParentSpanID = "parent_span_id"
)

// Span represents a single unit of work in a trace.
type Span struct {
	TraceID   string            `json:"trace_id"`
	SpanID    string            `json:"span_id"`
	ParentID  string            `json:"parent_id,omitempty"`
	Operation string            `json:"operation"`
	StartTime time.Time         `json:"start_time"`
	EndTime   time.Time         `json:"end_time,omitempty"`
	Duration  int64             `json:"duration_ms,omitempty"`
	Tags      map[string]string `json:"tags,omitempty"`
	Error     string            `json:"error,omitempty"`
}

// generateID generates a random 16-character hex ID.
func generateID() string {
	bytes := make([]byte, 8)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// NewTraceID generates a new trace ID.
func NewTraceID() string {
	return generateID()
}

// NewSpanID generates a new span ID.
func NewSpanID() string {
	return generateID()
}

// StartSpan creates a new span and adds it to the context.
func StartSpan(ctx context.Context, operation string) (context.Context, *Span) {
	traceID := GetTraceID(ctx)
	if traceID == "" {
		traceID = NewTraceID()
	}

	parentID := GetSpanID(ctx)
	spanID := NewSpanID()

	span := &Span{
		TraceID:   traceID,
		SpanID:    spanID,
		ParentID:  parentID,
		Operation: operation,
		StartTime: time.Now(),
		Tags:      make(map[string]string),
	}

	ctx = context.WithValue(ctx, traceIDKey, traceID)
	ctx = context.WithValue(ctx, spanIDKey, spanID)
	if parentID != "" {
		ctx = context.WithValue(ctx, parentIDKey, parentID)
	}

	return ctx, span
}

// EndSpan marks the span as complete.
func (s *Span) End() {
	s.EndTime = time.Now()
	s.Duration = s.EndTime.Sub(s.StartTime).Milliseconds()
}

// SetTag adds a tag to the span.
func (s *Span) SetTag(key, value string) {
	if s.Tags == nil {
		s.Tags = make(map[string]string)
	}
	s.Tags[key] = value
}

// SetError marks the span as failed.
func (s *Span) SetError(err error) {
	if err != nil {
		s.Error = err.Error()
	}
}

// GetTraceID returns the trace ID from context.
func GetTraceID(ctx context.Context) string {
	if v, ok := ctx.Value(traceIDKey).(string); ok {
		return v
	}
	return ""
}

// GetSpanID returns the span ID from context.
func GetSpanID(ctx context.Context) string {
	if v, ok := ctx.Value(spanIDKey).(string); ok {
		return v
	}
	return ""
}

// GetParentSpanID returns the parent span ID from context.
func GetParentSpanID(ctx context.Context) string {
	if v, ok := ctx.Value(parentIDKey).(string); ok {
		return v
	}
	return ""
}

// WithTraceID adds a trace ID to the context.
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey, traceID)
}

// WithSpanID adds a span ID to the context.
func WithSpanID(ctx context.Context, spanID string) context.Context {
	return context.WithValue(ctx, spanIDKey, spanID)
}

// ExtractFromHTTP extracts trace context from HTTP headers.
func ExtractFromHTTP(r *http.Request) context.Context {
	ctx := r.Context()

	if traceID := r.Header.Get(HeaderTraceID); traceID != "" {
		ctx = context.WithValue(ctx, traceIDKey, traceID)
	}
	if spanID := r.Header.Get(HeaderSpanID); spanID != "" {
		ctx = context.WithValue(ctx, parentIDKey, spanID) // Parent is the incoming span
	}

	return ctx
}

// InjectToHTTP injects trace context into HTTP headers.
func InjectToHTTP(ctx context.Context, req *http.Request) {
	if traceID := GetTraceID(ctx); traceID != "" {
		req.Header.Set(HeaderTraceID, traceID)
	}
	if spanID := GetSpanID(ctx); spanID != "" {
		req.Header.Set(HeaderSpanID, spanID)
	}
	if parentID := GetParentSpanID(ctx); parentID != "" {
		req.Header.Set(HeaderParentSpanID, parentID)
	}
}

// ToKafkaHeaders converts trace context to Kafka headers.
func ToKafkaHeaders(ctx context.Context) map[string]string {
	headers := make(map[string]string)

	if traceID := GetTraceID(ctx); traceID != "" {
		headers[KafkaTraceID] = traceID
	}
	if spanID := GetSpanID(ctx); spanID != "" {
		headers[KafkaSpanID] = spanID
	}
	if parentID := GetParentSpanID(ctx); parentID != "" {
		headers[KafkaParentSpanID] = parentID
	}

	return headers
}

// ExtractFromKafkaHeaders extracts trace context from Kafka headers.
func ExtractFromKafkaHeaders(headers map[string]string) context.Context {
	ctx := context.Background()

	if traceID, ok := headers[KafkaTraceID]; ok && traceID != "" {
		ctx = context.WithValue(ctx, traceIDKey, traceID)
	}
	if spanID, ok := headers[KafkaSpanID]; ok && spanID != "" {
		ctx = context.WithValue(ctx, parentIDKey, spanID)
	}

	return ctx
}

// MergeHeaders merges trace headers with existing headers.
func MergeHeaders(ctx context.Context, existing map[string]string) map[string]string {
	if existing == nil {
		existing = make(map[string]string)
	}

	traceHeaders := ToKafkaHeaders(ctx)
	for k, v := range traceHeaders {
		existing[k] = v
	}

	return existing
}
