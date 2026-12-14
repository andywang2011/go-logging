package logging

import (
	"context"
	"fmt"
	"sync"
)

type logTask struct {
	item *LogItem
}

type asyncCore struct {
	next        Core
	ch          chan *logTask
	dropFull    bool
	wg          sync.WaitGroup
	once        sync.Once
	mu          sync.RWMutex // senders share it; Close takes it before closing ch
	closed      bool
	closeNotify chan struct{}
}

func newAsyncCore(next Core, queueSize int, dropFull bool) *asyncCore {
	a := &asyncCore{
		next:        next,
		ch:          make(chan *logTask, queueSize),
		dropFull:    dropFull,
		closeNotify: make(chan struct{}),
	}
	a.wg.Add(1)
	go a.worker()
	return a
}

func (a *asyncCore) Write(item *LogItem) error {
	// Redact on the caller's goroutine: maskLogItem builds a fresh tree, so the
	// worker never reads values the caller may still modify, and nothing is
	// round-tripped through JSON (which turned int64 ids into float64 and dropped
	// whole lines whose payload could not be encoded).
	maskLogItem(item)
	task := &logTask{item: item}
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.closed {
		return nil
	}
	if a.dropFull {
		select {
		case a.ch <- task:
		default:
			DroppedLogs.Add(1)
		}
		return nil
	}
	select {
	case a.ch <- task:
	case <-a.closeNotify:
		DroppedLogs.Add(1)
	}
	return nil
}

func (a *asyncCore) Close() error { return a.shutdown(context.Background()) }

// shutdown stops intake, waits for the worker to drain the queue until ctx ends,
// then closes the sink. On ctx expiry the sink is closed anyway so the file
// handle is released; lines still queued are lost.
func (a *asyncCore) shutdown(ctx context.Context) error {
	a.once.Do(func() {
		close(a.closeNotify) // release blocked senders first
		a.mu.Lock()
		a.closed = true
		close(a.ch) // no sender holds the read lock now
		a.mu.Unlock()
	})
	drained := make(chan struct{})
	go func() { a.wg.Wait(); close(drained) }()
	var err error
	select {
	case <-drained:
	case <-ctx.Done():
		err = fmt.Errorf("logging.Shutdown: %w", ctx.Err())
	}
	if c, ok := a.next.(interface{ Close() error }); ok {
		if cerr := c.Close(); err == nil {
			err = cerr
		}
	}
	return err
}

func (a *asyncCore) worker() {
	defer a.wg.Done()
	for task := range a.ch {
		a.writeOne(task)
	}
}

// writeOne recovers from a panicking sink: an unrecovered panic in this
// goroutine would kill the whole process.
func (a *asyncCore) writeOne(task *logTask) {
	defer func() {
		if r := recover(); r != nil {
			FailedLogs.Add(1)
		}
	}()
	if err := a.next.Write(task.item); err != nil {
		FailedLogs.Add(1)
		return
	}
	WrittenLogs.Add(1)
}
