package logging

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

type nilStringer struct{ name string }

func (n *nilStringer) String() string { return n.name }

// The async path used to round-trip the item through JSON, which rewrote int64
// ids as float64 (1234567890123456789 -> 1234567890123456800).
func TestAsync_BigIntegerSurvives(t *testing.T) {
	if err := SetupFromConfig(Config{Output: OutputStd}); err != nil {
		t.Fatal(err)
	}
	out := captureStdout(func() {
		New().Info("big", map[string]any{"id": int64(1234567890123456789)}, nil)
		_ = Close()
	})
	if !strings.Contains(out, "1234567890123456789") {
		t.Fatalf("id corrupted: %s", out)
	}
}

// A payload that cannot be encoded used to drop the whole line.
func TestUnserializablePayloadKeepsTheLine(t *testing.T) {
	for _, async := range []bool{false, true} {
		if err := SetupFromConfig(Config{Output: OutputStd, AsyncSync: !async}); err != nil {
			t.Fatal(err)
		}
		out := captureStdout(func() {
			New().Info("has-chan", map[string]any{"c": make(chan int)}, nil)
			New().Info("has-nan", nil, map[string]any{"f": nan()})
			_ = Close()
		})
		if !strings.Contains(out, "has-chan") || !strings.Contains(out, "has-nan") || !strings.Contains(out, unserializableValue) {
			t.Fatalf("async=%v line dropped or not marked: %q", async, out)
		}
	}
}

func nan() float64 { var z float64; return z / z }

func TestNilStringerDoesNotPanic(t *testing.T) {
	if err := SetupFromConfig(syncConfig(Config{Output: OutputStd})); err != nil {
		t.Fatal(err)
	}
	defer Close()
	var p *nilStringer
	out := captureStdout(func() { New().Info("nil-stringer", p, nil) })
	if !strings.Contains(out, "nil-stringer") || !strings.Contains(out, "panic while formatting") {
		t.Fatalf("out = %q", out)
	}
}

type panicCore struct{}

func (panicCore) Write(*LogItem) error { panic("sink exploded") }
func (panicCore) Close() error         { return nil }

func TestWriteLog_RecoversFromPanickingCore(t *testing.T) {
	coreMu.Lock()
	defaultCore = panicCore{}
	coreMu.Unlock()
	defer func() { _ = Close() }()
	before := FailedLogs.Load()
	New().Info("x", nil, nil) // must not panic
	if FailedLogs.Load() != before+1 {
		t.Fatalf("FailedLogs = %d, want %d", FailedLogs.Load(), before+1)
	}
}

func TestAsyncWorker_SurvivesPanickingSink(t *testing.T) {
	a := newAsyncCore(panicCore{}, 4, false)
	before := FailedLogs.Load()
	for i := 0; i < 3; i++ {
		_ = a.Write(&LogItem{Message: "m"})
	}
	_ = a.Close() // waits for the worker; a panic would have crashed the process
	if FailedLogs.Load() != before+3 {
		t.Fatalf("FailedLogs = %d, want %d", FailedLogs.Load(), before+3)
	}
}

func TestFmtSink_ConcurrentWritesAreRaceFree(t *testing.T) {
	if err := SetupFromConfig(Config{Output: OutputFmt}); err != nil {
		t.Fatal(err)
	}
	defer Close()
	var wg sync.WaitGroup
	captureStdout(func() {
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); New().Info("fmt", nil, nil) }()
		}
		wg.Wait()
	})
}

func TestFileOutput_LogDirAndRetentionOptions(t *testing.T) {
	dir := t.TempDir()
	cfg := syncConfig(Config{Output: OutputFile, LogDir: filepath.Join(dir, "logs"), LogTopic: "svc", FileMaxAgeDays: 7, FileCompress: true})
	if err := SetupFromConfig(cfg); err != nil {
		t.Fatal(err)
	}
	New().Info("to-file", nil, nil)
	_ = Close()
	b, err := os.ReadFile(filepath.Join(dir, "logs", "svc", "app.log"))
	if err != nil || !strings.Contains(string(b), "to-file") {
		t.Fatalf("log not under LogDir: %v %q", err, b)
	}
	sink, err := newEncodeSink(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if lj := sink.writer; lj == nil {
		t.Fatal("no writer")
	}
}

func TestSlogHandler_DisabledUntilSetup(t *testing.T) {
	_ = Close()
	h := NewSlogHandler()
	if h.Enabled(context.Background(), slog.LevelError) {
		t.Fatal("handler must skip record building when no core is installed")
	}
	if err := SetupFromConfig(syncConfig(Config{Output: OutputStd})); err != nil {
		t.Fatal(err)
	}
	defer Close()
	if !h.Enabled(context.Background(), slog.LevelError) {
		t.Fatal("handler must be enabled after setup")
	}
}

func TestSetupFromConfig_InvalidMaskFieldKeepsRunningLogger(t *testing.T) {
	if err := SetupFromConfig(syncConfig(Config{Output: OutputStd})); err != nil {
		t.Fatal(err)
	}
	defer Close()
	if err := SetupFromConfig(syncConfig(Config{Output: OutputStd, MaskFields: []string{"bad name!"}})); err == nil {
		t.Fatal("expected error")
	}
	out := captureStdout(func() { New().Info("alive", map[string]any{"password": "p"}, nil) })
	if !strings.Contains(out, "alive") || strings.Contains(out, `"p"`) {
		t.Fatalf("out = %q", out)
	}
}

func TestSetupFromConfig_ClosedLoggerStaysQuiet(t *testing.T) {
	_ = Close()
	out := captureStdout(func() { New().Info("nobody-listens", nil, nil) })
	if out != "" {
		t.Fatalf("out = %q", out)
	}
}
