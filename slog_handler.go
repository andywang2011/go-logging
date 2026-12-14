package logging

import (
	"context"
	"log/slog"
	"time"

	"github.com/andywang2011/go-logging/redact"
)

// bridgeHandler is a slog.Handler that converts records into LogItem and writes
// through the existing SetupFromConfig pipeline (async queue / encodeSink).
//
// A handler is immutable after construction (WithAttrs/WithGroup return copies),
// so it needs no lock.
type bridgeHandler struct {
	level  slog.Leveler
	attrs  []slog.Attr
	groups []string
}

// NewSlogHandler returns a slog.Handler that bridges into the package Core.
// Prefer slog APIs built on this handler for new code; the Logger facade remains supported.
func NewSlogHandler() slog.Handler {
	return newBridgeHandler(slog.LevelInfo)
}

// NewSlogHandlerLevel is NewSlogHandler with a minimum level, which may be a
// *slog.LevelVar to change it at run time (for example to enable Debug).
func NewSlogHandlerLevel(lvl slog.Leveler) slog.Handler {
	if lvl == nil {
		lvl = slog.LevelInfo
	}
	return newBridgeHandler(lvl)
}

func newBridgeHandler(minLevel slog.Leveler) *bridgeHandler {
	return &bridgeHandler{level: minLevel}
}

// Enabled reports whether a record at the given level should be handled.
func (h *bridgeHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level.Level() && coreReady()
}

// slogRedactor is shared by every record: DefaultRedactor is read-only after
// construction, and building one allocates four slices.
var slogRedactor = redact.NewDefaultRedactor()

// Handle converts the record into a LogItem and writes via the configured Core.
func (h *bridgeHandler) Handle(ctx context.Context, r slog.Record) error {
	groups := h.groups
	attrs := make(map[string]any, len(h.attrs)+r.NumAttrs()+3)
	for _, a := range h.attrs {
		appendAttr(attrs, groups, a)
	}
	r.Attrs(func(a slog.Attr) bool {
		appendAttr(attrs, groups, a)
		return true
	})

	requestID := RequestIDFromContext(ctx)
	traceID := TraceIDFromContext(ctx)
	spanID := SpanIDFromContext(ctx)

	// Fall back to legacy Logger dimensions stored via NewContext / Attach / GetContext.
	legacy := FromContext(ctx)
	if requestID == "" {
		requestID = legacy.RequestID
	}

	if requestID != "" {
		if _, ok := attrs["request_id"]; !ok {
			attrs["request_id"] = requestID
		}
	}
	if traceID != "" {
		if _, ok := attrs["trace_id"]; !ok {
			attrs["trace_id"] = traceID
		}
	}
	if spanID != "" {
		if _, ok := attrs["span_id"]; !ok {
			attrs["span_id"] = spanID
		}
	}

	attrs = slogRedactor.RedactMap(attrs)

	ts := r.Time
	if ts.IsZero() {
		ts = time.Now()
	}
	ts = ts.UTC()

	item := &LogItem{
		Level:      slogLevelToLevel(r.Level),
		RequestID:  requestID,
		TraceID:    traceID,
		SpanID:     spanID,
		V1:         legacy.V1,
		V2:         legacy.V2,
		V3:         legacy.V3,
		Message:    r.Message,
		Request:    attrs,
		CreateTime: ts.Format(timeFormat),
	}

	writeLog(item)
	return nil
}

// WithAttrs returns a handler that includes the given attributes on every record.
func (h *bridgeHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	cp := &bridgeHandler{
		level:  h.level,
		attrs:  append(append([]slog.Attr(nil), h.attrs...), attrs...),
		groups: append([]string(nil), h.groups...),
	}
	return cp
}

// WithGroup returns a handler that nests subsequent attributes under name.
func (h *bridgeHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	return &bridgeHandler{
		level:  h.level,
		attrs:  append([]slog.Attr(nil), h.attrs...),
		groups: append(append([]string(nil), h.groups...), name),
	}
}

func appendAttr(dst map[string]any, groups []string, a slog.Attr) {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return
	}
	key := a.Key
	if len(groups) > 0 {
		prefix := ""
		for _, g := range groups {
			if prefix == "" {
				prefix = g
			} else {
				prefix = prefix + "." + g
			}
		}
		key = prefix + "." + key
	}
	if a.Value.Kind() == slog.KindGroup {
		subgroup := a.Value.Group()
		nextGroups := groups
		if a.Key != "" {
			nextGroups = append(append([]string(nil), groups...), a.Key)
		}
		for _, ga := range subgroup {
			appendAttr(dst, nextGroups, ga)
		}
		return
	}
	dst[key] = slogValueToAny(a.Value)
}

func slogValueToAny(v slog.Value) any {
	switch v.Kind() {
	case slog.KindString:
		return v.String()
	case slog.KindInt64:
		return v.Int64()
	case slog.KindUint64:
		return v.Uint64()
	case slog.KindFloat64:
		return v.Float64()
	case slog.KindBool:
		return v.Bool()
	case slog.KindDuration:
		return v.Duration().String()
	case slog.KindTime:
		return v.Time().UTC().Format(time.RFC3339Nano)
	case slog.KindGroup:
		m := make(map[string]any, len(v.Group()))
		for _, a := range v.Group() {
			m[a.Key] = slogValueToAny(a.Value.Resolve())
		}
		return m
	case slog.KindAny:
		anyVal := v.Any()
		switch t := anyVal.(type) {
		case error:
			return safeConvert(t) // a typed-nil error must not panic the caller
		default:
			return t
		}
	default:
		return v.String()
	}
}

func slogLevelToLevel(l slog.Level) level {
	switch {
	case l >= slog.LevelError+4:
		return FatalLevel
	case l >= slog.LevelError:
		return ErrorLevel
	case l >= slog.LevelWarn:
		return WarnLevel
	default:
		return InfoLevel
	}
}
