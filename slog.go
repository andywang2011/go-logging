package logging

import (
	"context"
	"log/slog"
)

// defaultSlog bridges slog into the SetupFromConfig pipeline.
// Prefer DefaultSlog / SlogFromContext for new code; Logger remains supported.
var defaultSlog = slog.New(NewSlogHandler())

// DefaultSlog returns the package-level *slog.Logger that writes through the
// existing async / encodeSink pipeline controlled by SetupFromConfig.
// Prefer this over the legacy Logger facade for new code.
func DefaultSlog() *slog.Logger {
	return defaultSlog
}

// SlogFromContext returns the *slog.Logger stored by ContextWithLogger, or
// DefaultSlog when none is present. Prefer this for new context-aware logging;
// the existing FromContext(*Logger) API is unchanged.
func SlogFromContext(ctx context.Context) *slog.Logger {
	if ctx == nil {
		return defaultSlog
	}
	if lg, ok := ctx.Value(ctxKeySlogLogger).(*slog.Logger); ok && lg != nil {
		return lg
	}
	return defaultSlog
}

// ContextWithLogger stores lg on ctx for SlogFromContext.
func ContextWithLogger(ctx context.Context, lg *slog.Logger) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if lg == nil {
		return ctx
	}
	return context.WithValue(ctx, ctxKeySlogLogger, lg)
}
