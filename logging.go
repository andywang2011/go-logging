package logging

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

type level int8

const (
	_ level = iota
	// FatalLevel is the most severe level; the process is expected to exit after logging it.
	FatalLevel
	// ErrorLevel marks failed operations.
	ErrorLevel
	// WarnLevel marks recoverable anomalies.
	WarnLevel
	// InfoLevel marks normal operational events.
	InfoLevel
)

const timeFormat = "2006-01-02 15:04:05.000000"

// Logger carries request-scoped dimensions written into each log line.
type Logger struct {
	// RequestID is the correlation id (JSON request_id).
	RequestID string
	// V1 is an optional business dimension (JSON v1).
	V1 string
	// V2 is an optional business dimension (JSON v2); auto-filled with caller file:line when empty.
	V2 string
	// V3 is an optional business dimension (JSON v3).
	V3 string
}

// LogItem is the JSON payload written for each log line.
type LogItem struct {
	// Level is the numeric severity (see Level* constants).
	Level level `json:"level"`
	// RequestID is the correlation id.
	RequestID string `json:"request_id"`
	// TraceID is the distributed trace id (slog path / context helpers).
	TraceID string `json:"trace_id,omitempty"`
	// SpanID is the distributed span id (slog path / context helpers).
	SpanID string `json:"span_id,omitempty"`
	// V1 is the first optional business dimension.
	V1 string `json:"v1"`
	// V2 is the second optional business dimension.
	V2 string `json:"v2"`
	// V3 is the third optional business dimension.
	V3 string `json:"v3"`
	// Message is the human-readable log message.
	Message string `json:"message"`
	// Request is the request payload (any JSON-serializable value).
	Request any `json:"request"`
	// Response is the response payload (any JSON-serializable value).
	Response any `json:"response"`
	// CreateTime is the timestamp string (microsecond precision).
	CreateTime string `json:"create_time"`
	// ExecuteTime is elapsed milliseconds since AttrOption.StartTime when set.
	ExecuteTime int64 `json:"execute_time"`

	// masked is set once maskLogItem has replaced Request/Response with a
	// redacted copy, so the sink does not mask a second time.
	masked bool
}

// AttrOption overrides per-line logging behavior.
type AttrOption struct {
	// RequestID overrides the logger request id when non-empty.
	RequestID string `json:"request_id"`
	// StartTime enables execute_time calculation from this instant.
	StartTime *time.Time `json:"start_time"`
	// DisablePrintBody clears Response before encoding when true.
	DisablePrintBody bool `json:"disable_print_body"`
}

// New returns a Logger with empty dimensions.
func New() *Logger {
	return &Logger{}
}

// NewV returns a Logger with v1–v3 dimensions preset.
func NewV(v1, v2, v3 string) *Logger {
	return &Logger{
		V1: v1,
		V2: v2,
		V3: v3,
	}
}

// NewLogger returns a Logger with all dimensions preset.
func NewLogger(reqid, v1, v2, v3 string) *Logger {
	return &Logger{
		RequestID: reqid,
		V1:        v1,
		V2:        v2,
		V3:        v3,
	}
}

// SetRequestID sets the request correlation id.
func (l *Logger) SetRequestID(requestID string) {
	l.RequestID = requestID
}

// Setv1 sets the v1 dimension.
func (l *Logger) Setv1(v1 string) {
	l.V1 = v1
}

// Setv2 sets the v2 dimension.
func (l *Logger) Setv2(v2 string) {
	l.V2 = v2
}

// Setv3 sets the v3 dimension.
func (l *Logger) Setv3(v3 string) {
	l.V3 = v3
}

func convert(val any) any {
	switch v := val.(type) {
	case json.RawMessage:
		// Kept as JSON so the masker sees its keys (it also has a String method).
		return v
	case error:
		return v.Error()
	case fmt.Stringer:
		return v.String()
	case []byte:
		return string(v)
	default:
		return v
	}
}

// safeConvert is convert that cannot panic: a log call must never take the
// caller down, for example through String or Error on a nil pointer receiver.
func safeConvert(val any) (out any) {
	defer func() {
		if r := recover(); r != nil {
			out = fmt.Sprintf("[%T: panic while formatting: %v]", val, r)
		}
	}()
	return convert(val)
}

func (l *Logger) stash(lev level, msg string, req, resp any, opts ...AttrOption) {
	if !coreReady() {
		return // not set up (or already closed): requests must succeed, lines are dropped
	}
	logs := &LogItem{
		Level:      lev,
		RequestID:  l.RequestID,
		V1:         l.V1,
		V2:         l.V2,
		V3:         l.V3,
		Message:    msg,
		Request:    safeConvert(req),
		Response:   safeConvert(resp),
		CreateTime: time.Now().UTC().Format(timeFormat),
	}
	if logs.V2 == "" {
		if file, line, ok := getFilterCallers(); ok {
			logs.V2 = file + ":" + strconv.Itoa(line)
		}
	}

	if len(opts) > 0 {
		opt := opts[0]
		if logs.RequestID == "" {
			logs.RequestID = opt.RequestID
		}
		if opt.StartTime != nil {
			logs.ExecuteTime = time.Since(*opt.StartTime).Milliseconds()
		}

		if opt.DisablePrintBody {
			logs.Response = nil
		}
	}
	writeLog(logs)
}

// Info writes an info-level log line.
func (l *Logger) Info(message string, request, response any, opts ...AttrOption) {
	l.stash(InfoLevel, message, request, response, opts...)
}

// Warn writes a warn-level log line.
func (l *Logger) Warn(message string, request, response any, opts ...AttrOption) {
	l.stash(WarnLevel, message, request, response, opts...)
}

// ErrorL writes an error-level log line.
func (l *Logger) ErrorL(message string, request, response any, opts ...AttrOption) {
	l.stash(ErrorLevel, message, request, response, opts...)
}

// Fatal writes a fatal-level log line without calling os.Exit; the caller must exit the process.
func (l *Logger) Fatal(message string, request, response any, opts ...AttrOption) {
	l.stash(FatalLevel, message, request, response, opts...)
}

// Info writes an info-level log line with explicit dimensions.
func Info(reqID, v1, v2, v3, message string, request, response any, opts ...AttrOption) {
	NewLogger(reqID, v1, v2, v3).stash(InfoLevel, message, request, response, opts...)
}

// Warn writes a warn-level log line with explicit dimensions.
func Warn(reqID, v1, v2, v3, message string, request, response any, opts ...AttrOption) {
	NewLogger(reqID, v1, v2, v3).stash(WarnLevel, message, request, response, opts...)
}

// Error writes an error-level log line with explicit dimensions.
func Error(reqID, v1, v2, v3, message string, request, response any, opts ...AttrOption) {
	NewLogger(reqID, v1, v2, v3).stash(ErrorLevel, message, request, response, opts...)
}

// Fatal writes a fatal-level log line without calling os.Exit.
func Fatal(reqID, v1, v2, v3, message string, request, response any, opts ...AttrOption) {
	NewLogger(reqID, v1, v2, v3).stash(FatalLevel, message, request, response, opts...)
}
