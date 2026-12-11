package logging

import (
	"encoding/json"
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
	task, err := cloneLogTask(item)
	if err != nil {
		return err
	}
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
		if err := a.next.Write(task.item); err != nil {
			FailedLogs.Add(1)
			continue
		}
		WrittenLogs.Add(1)
	}
}

func cloneLogTask(item *LogItem) (*logTask, error) {
	b, err := json.Marshal(item)
	if err != nil {
		return nil, err
	}
	var copy LogItem
	if err := json.Unmarshal(b, &copy); err != nil {
		return nil, err
	}
	return &logTask{item: &copy}, nil
}
