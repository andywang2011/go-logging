package logging

import (
	"context"
	"sync"
	"sync/atomic"
)

// Core is the log write pipeline (async queue plus JSON encoding sink).
type Core interface {
	Write(item *LogItem) error
	Close() error
}

var (
	coreMu      sync.RWMutex
	defaultCore Core
	// DroppedLogs counts log lines dropped when the async queue is full (monitoring hook).
	DroppedLogs atomic.Uint64
	// WrittenLogs counts log lines successfully written after dequeue.
	WrittenLogs atomic.Uint64
	// FailedLogs counts log lines the async worker could not write.
	FailedLogs atomic.Uint64
)

// Close drains the async queue and shuts down workers; safe to call multiple
// times before exit. It waits as long as the sink needs; use Shutdown to bound
// the wait.
func Close() error { return Shutdown(context.Background()) }

// Shutdown is Close with a deadline: it stops accepting lines, drains the queue
// and closes the sink, returning ctx.Err() if that takes longer than ctx allows
// (a stalled sink, for example a blocked pipe, then no longer hangs process exit;
// the lines still queued are lost). It is idempotent.
func Shutdown(ctx context.Context) error {
	coreMu.Lock()
	c := defaultCore
	defaultCore = nil
	isSetup.Store(false)
	coreMu.Unlock()
	if c == nil {
		return nil
	}
	if cc, ok := c.(interface{ shutdown(context.Context) error }); ok {
		return cc.shutdown(ctx)
	}
	return c.Close()
}

// coreReady reports whether a core is installed, so callers can skip building a
// log line that would be dropped.
func coreReady() bool {
	coreMu.RLock()
	defer coreMu.RUnlock()
	return defaultCore != nil
}

// writeLog hands item to the core. It never panics: a failing Stringer,
// MarshalJSON or sink is counted in FailedLogs instead of crashing the caller.
func writeLog(item *LogItem) {
	defer func() {
		if r := recover(); r != nil {
			FailedLogs.Add(1)
		}
	}()
	coreMu.RLock()
	c := defaultCore
	coreMu.RUnlock()
	if c == nil {
		return
	}
	_ = c.Write(item)
}

func buildCore(cfg Config) (Core, error) {
	sink, err := newEncodeSink(cfg)
	if err != nil {
		return nil, err
	}
	if cfg.AsyncSync || cfg.Output == OutputFmt {
		return sink, nil
	}
	size := cfg.AsyncQueueSize
	if size <= 0 {
		size = defaultAsyncQueueSize
	}
	return newAsyncCore(sink, size, !cfg.AsyncBlockWhenFull), nil
}

// SetupFromConfig initializes the logging pipeline from cfg; call once at process startup.
// The new pipeline is built and validated first and only then replaces the old
// one, so an invalid cfg leaves the running logger untouched.
func SetupFromConfig(cfg Config) error {
	out, err := normalizeOutput(cfg.Output)
	if err != nil {
		return err
	}
	cfg.Output = out
	names, err := maskNamesFor(cfg)
	if err != nil {
		return err
	}
	core, err := buildCore(cfg)
	if err != nil {
		return err
	}
	setMaskNames(names)
	coreMu.Lock()
	old := defaultCore
	defaultCore = core
	isSetup.Store(true)
	coreMu.Unlock()
	if old != nil {
		_ = old.Close() // drained outside the lock: a slow sink must not block log calls
	}
	return nil
}

var isSetup atomic.Bool

// IsSetup reports whether SetupFromConfig succeeded and Close has not run since.
// It is safe for concurrent use.
func IsSetup() bool { return isSetup.Load() }
