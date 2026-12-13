package logging

import (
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

func (a *asyncCore) Close() error {
	a.once.Do(func() {
		close(a.closeNotify) // release blocked senders first
		a.mu.Lock()
		a.closed = true
		close(a.ch) // no sender holds the read lock now
		a.mu.Unlock()
	})
	a.wg.Wait()
	if c, ok := a.next.(interface{ Close() error }); ok {
		return c.Close()
	}
	return nil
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
