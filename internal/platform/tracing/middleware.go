package tracing

import (
	"net/http"

	"go.uber.org/zap"
)

// Middleware extracts or creates trace context for HTTP requests.
func Middleware(logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract trace context from incoming request
			ctx := ExtractFromHTTP(r)

			// Start a new span for this request
			ctx, span := StartSpan(ctx, r.Method+" "+r.URL.Path)
			span.SetTag("http.method", r.Method)
			span.SetTag("http.url", r.URL.Path)
			span.SetTag("http.host", r.Host)

			// Set trace ID in response header for correlation
			w.Header().Set(HeaderTraceID, span.TraceID)
			w.Header().Set(HeaderSpanID, span.SpanID)

			// Wrap response writer to capture status code
			wrapped := &statusResponseWriter{ResponseWriter: w, status: http.StatusOK}

			// Execute request
			next.ServeHTTP(wrapped, r.WithContext(ctx))

			// Complete span
			span.SetTag("http.status_code", http.StatusText(wrapped.status))
			span.End()

			// Log with trace context
			logger.Debug("request traced",
				zap.String("trace_id", span.TraceID),
				zap.String("span_id", span.SpanID),
				zap.String("parent_id", span.ParentID),
				zap.String("operation", span.Operation),
				zap.Int64("duration_ms", span.Duration),
				zap.Int("status", wrapped.status),
			)
		})
	}
}

// statusResponseWriter captures the HTTP status code.
type statusResponseWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *statusResponseWriter) WriteHeader(status int) {
	if !w.wroteHeader {
		w.status = status
		w.wroteHeader = true
		w.ResponseWriter.WriteHeader(status)
	}
}

func (w *statusResponseWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}
