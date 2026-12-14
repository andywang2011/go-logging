package logging

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/andywang2011/go-logging/redact"
)

// IsSetup used to be a plain variable written under a lock and read without one.
func TestIsSetupIsRaceFree(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				_ = SetupFromConfig(Config{Output: OutputStd, Writer: &lockedBuf{}})
				_ = IsSetup()
				_ = Close()
			}
		}()
	}
	wg.Wait()
	if IsSetup() {
		t.Fatal("IsSetup after Close")
	}
}

type lockedBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}
func (l *lockedBuf) String() string { l.mu.Lock(); defer l.mu.Unlock(); return l.b.String() }

func TestWriterReceivesTheLines(t *testing.T) {
	w := &lockedBuf{}
	if err := SetupFromConfig(Config{Output: OutputStd, Writer: w, AsyncSync: true}); err != nil {
		t.Fatal(err)
	}
	defer Close()
	New().Info("to-writer", map[string]any{"password": "p"}, nil)
	if got := w.String(); !strings.Contains(got, "to-writer") || strings.Contains(got, `"p"`) {
		t.Fatalf("writer got %q", got)
	}
	if err := SetupFromConfig(Config{Output: OutputFile, Writer: w}); err == nil {
		t.Fatal("Writer with file output must be refused")
	}
}

type blockedWriter struct{ release chan struct{} }

func (b *blockedWriter) Write(p []byte) (int, error) { <-b.release; return len(p), nil }

// A stalled sink must not hang process exit forever.
func TestShutdownHonoursItsDeadline(t *testing.T) {
	bw := &blockedWriter{release: make(chan struct{})}
	defer close(bw.release)
	if err := SetupFromConfig(Config{Output: OutputStd, Writer: bw}); err != nil {
		t.Fatal(err)
	}
	New().Info("stuck", nil, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want deadline exceeded", err)
	}
	if err := Shutdown(context.Background()); err != nil {
		t.Fatalf("second Shutdown must be a no-op: %v", err)
	}
}

// A self-referencing payload used to overflow the stack, which cannot be recovered.
func TestCyclicPayloadDoesNotOverflowTheStack(t *testing.T) {
	m := map[string]any{}
	m["self"] = m
	s := []any{nil}
	s[0] = s
	if got := maskValue(m); got == nil {
		t.Fatal("nil")
	}
	_ = maskValue(s)
	_ = redact.NewDefaultRedactor().RedactMap(m)
	w := &lockedBuf{}
	if err := SetupFromConfig(Config{Output: OutputStd, Writer: w, AsyncSync: true}); err != nil {
		t.Fatal(err)
	}
	defer Close()
	New().Info("cyclic", m, nil)
	if !strings.Contains(w.String(), "cyclic") || !strings.Contains(w.String(), depthExceeded) {
		t.Fatalf("line = %q", w.String())
	}
}

func TestOversizedLineIsTruncated(t *testing.T) {
	w := &lockedBuf{}
	if err := SetupFromConfig(Config{Output: OutputStd, Writer: w, AsyncSync: true, MaxLineBytes: 1024}); err != nil {
		t.Fatal(err)
	}
	defer Close()
	New().Info("big", map[string]any{"blob": strings.Repeat("x", 100000)}, nil)
	got := w.String()
	if len(got) > 2048 || !strings.Contains(got, "big") || !strings.Contains(got, "exceeds 1024 bytes") {
		t.Fatalf("len=%d line=%q", len(got), got)
	}
}

func TestSlogNilErrorAndLevelVar(t *testing.T) {
	w := &lockedBuf{}
	if err := SetupFromConfig(Config{Output: OutputStd, Writer: w, AsyncSync: true}); err != nil {
		t.Fatal(err)
	}
	defer Close()
	lv := new(slog.LevelVar)
	lg := slog.New(NewSlogHandlerLevel(lv))
	var nilErr *panicErr
	lg.Debug("hidden")
	lg.Info("nil-error", "err", error(nilErr))
	lv.Set(slog.LevelDebug)
	lg.Debug("shown")
	got := w.String()
	if strings.Contains(got, "hidden") || !strings.Contains(got, "nil-error") || !strings.Contains(got, "shown") {
		t.Fatalf("lines = %q", got)
	}
}

type panicErr struct{ msg string }

func (p *panicErr) Error() string { return p.msg }

func TestCallerSkipUsesImportPathNotDirectoryName(t *testing.T) {
	file, _, ok := getFilterCallers()
	if !ok || !strings.HasSuffix(file, "hardening_test.go") {
		t.Fatalf("caller = %q ok=%v", file, ok)
	}
}
