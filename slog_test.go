package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"
)

func setupSlogStdout(t *testing.T) {
	t.Helper()
	if err := SetupFromConfig(Config{Output: OutputStd, AsyncSync: true}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Close() })
}

func TestSlogFromContextAndContextWithLogger(t *testing.T) {
	base := DefaultSlog()
	var nilCtx context.Context
	if SlogFromContext(nilCtx) != base {
		t.Fatal("nil ctx should return DefaultSlog")
	}
	if SlogFromContext(context.Background()) != base {
		t.Fatal("empty ctx should return DefaultSlog")
	}

	custom := slog.New(NewSlogHandler())
	ctx := ContextWithLogger(context.Background(), custom)
	if got := SlogFromContext(ctx); got != custom {
		t.Fatal("ContextWithLogger roundtrip failed")
	}
	if ContextWithLogger(context.Background(), nil) == nil {
		t.Fatal("nil logger should keep parent ctx")
	}
}

func TestSlogCtxAttributeInjection(t *testing.T) {
	setupSlogStdout(t)

	ctx := SetRequestID(context.Background(), "rid-slog")
	ctx = SetTraceID(ctx, "trace-1")
	ctx = SetSpanID(ctx, "span-1")
	// Also ensure legacy FromContext still reads request id.
	if got := FromContext(ctx).RequestID; got != "rid-slog" {
		t.Fatalf("FromContext RequestID = %q", got)
	}

	out := captureStdout(func() {
		SlogFromContext(ctx).InfoContext(ctx, "ctx-inject")
	})

	var item LogItem
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &item); err != nil {
		t.Fatalf("unmarshal: %v\nout=%s", err, out)
	}
	if item.RequestID != "rid-slog" {
		t.Fatalf("request_id = %q", item.RequestID)
	}
	if item.TraceID != "trace-1" || item.SpanID != "span-1" {
		t.Fatalf("trace/span = %q/%q", item.TraceID, item.SpanID)
	}
	req, ok := item.Request.(map[string]any)
	if !ok {
		t.Fatalf("request attrs type = %T", item.Request)
	}
	if req["request_id"] != "rid-slog" || req["trace_id"] != "trace-1" || req["span_id"] != "span-1" {
		t.Fatalf("attrs = %#v", req)
	}
}

func TestSlogCtxFromLegacyLoggerDimensions(t *testing.T) {
	setupSlogStdout(t)

	ctx := NewContext("legacy-rid", "lv1", "lv2", "lv3")
	out := captureStdout(func() {
		SlogFromContext(ctx).InfoContext(ctx, "legacy-dims")
	})
	var item LogItem
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &item); err != nil {
		t.Fatalf("unmarshal: %v\nout=%s", err, out)
	}
	if item.RequestID != "legacy-rid" || item.V1 != "lv1" || item.V2 != "lv2" || item.V3 != "lv3" {
		t.Fatalf("item = %+v", item)
	}
}

func TestSlogDefaultRedaction(t *testing.T) {
	setupSlogStdout(t)

	out := captureStdout(func() {
		DefaultSlog().Info("redact-slog",
			"password", "secret-pass",
			"email", "a@b.com",
			"safe", "ok",
			"nested", map[string]any{"token": "tok-1", "n": 1},
		)
	})
	if strings.Contains(out, "secret-pass") || strings.Contains(out, "a@b.com") || strings.Contains(out, "tok-1") {
		t.Fatalf("sensitive values leaked: %s", out)
	}
	var item LogItem
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &item); err != nil {
		t.Fatal(err)
	}
	req, _ := item.Request.(map[string]any)
	if req["safe"] != "ok" {
		t.Fatalf("safe field redacted unexpectedly: %#v", req)
	}
	if req["password"] != "***" || req["email"] != "***" {
		t.Fatalf("expected *** for sensitive keys: %#v", req)
	}
	nested, _ := req["nested"].(map[string]any)
	if nested["token"] != "***" {
		t.Fatalf("nested token not redacted: %#v", nested)
	}
}

func TestSlogUTCTime(t *testing.T) {
	setupSlogStdout(t)

	fixed := time.Date(2024, 6, 15, 12, 30, 45, 123456000, time.FixedZone("CST", 8*3600))
	handler := NewSlogHandler()
	rec := slog.NewRecord(fixed, slog.LevelInfo, "utc-time", 0)

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	if err := handler.Handle(context.Background(), rec); err != nil {
		os.Stdout = old
		_ = w.Close()
		t.Fatal(err)
	}
	_ = w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	out := strings.TrimSpace(buf.String())

	var item LogItem
	if err := json.Unmarshal([]byte(out), &item); err != nil {
		t.Fatalf("unmarshal: %v\nout=%s", err, out)
	}
	want := fixed.UTC().Format(timeFormat)
	if item.CreateTime != want {
		t.Fatalf("CreateTime = %q, want %q (UTC)", item.CreateTime, want)
	}
	// Must not equal the local (CST) wall clock formatting of the same instant.
	localWall := fixed.Format(timeFormat)
	if item.CreateTime == localWall {
		t.Fatalf("CreateTime unexpectedly matches non-UTC wall clock %q", localWall)
	}
}

func TestSetRequestIDEmptyNoop(t *testing.T) {
	parent := context.Background()
	if got := SetRequestID(parent, ""); got != parent {
		t.Fatal("empty request id should return parent")
	}
	var nilCtx context.Context
	if RequestIDFromContext(nilCtx) != "" || TraceIDFromContext(nilCtx) != "" || SpanIDFromContext(nilCtx) != "" {
		t.Fatal("nil ctx helpers should return empty")
	}
}

func TestExistingFromContextUnchanged(t *testing.T) {
	ctx := NewContext("rid", "v1", "v2", "v3")
	l := FromContext(ctx)
	if l.RequestID != "rid" || l.V1 != "v1" {
		t.Fatalf("legacy FromContext broken: %+v", l)
	}
}
