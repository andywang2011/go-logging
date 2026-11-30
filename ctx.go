package logging

import "context"

// Typed context keys for correlation / tracing IDs used by the slog path.
type ctxKey int

const (
	ctxKeyRequestID ctxKey = iota + 1
	ctxKeyTraceID
	ctxKeySpanID
	ctxKeySlogLogger
)

// SetRequestID stores request_id on ctx for slog handlers and also attaches
// the legacy X-Request-Id string key so FromContext continues to work.
func SetRequestID(ctx context.Context, requestID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if requestID == "" {
		return ctx
	}
	ctx = context.WithValue(ctx, ctxKeyRequestID, requestID)
	return Attach(ctx, requestID, "", "", "")
}

// SetTraceID stores trace_id on ctx for slog attribute injection.
func SetTraceID(ctx context.Context, traceID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if traceID == "" {
		return ctx
	}
	return context.WithValue(ctx, ctxKeyTraceID, traceID)
}

// SetSpanID stores span_id on ctx for slog attribute injection.
func SetSpanID(ctx context.Context, spanID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if spanID == "" {
		return ctx
	}
	return context.WithValue(ctx, ctxKeySpanID, spanID)
}

// RequestIDFromContext returns request_id from typed key, legacy X-Request-Id,
// or an empty string when absent.
func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(ctxKeyRequestID).(string); ok && v != "" {
		return v
	}
	if v, ok := ctx.Value(XRequestID).(string); ok {
		return v
	}
	return ""
}

// TraceIDFromContext returns trace_id from ctx, or empty when absent.
func TraceIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, _ := ctx.Value(ctxKeyTraceID).(string)
	return v
}

// SpanIDFromContext returns span_id from ctx, or empty when absent.
func SpanIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, _ := ctx.Value(ctxKeySpanID).(string)
	return v
}
