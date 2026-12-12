package logging

import (
	"errors"
	"sync"
	"testing"
	"time"
)

type slowFailSink struct{}

func (slowFailSink) Write(*LogItem) error {
	time.Sleep(time.Millisecond)
	return errors.New("disk full")
}
func (slowFailSink) Close() error { return nil }

// B22: the topic is one directory name below log/.
func TestB22_LogTopicStaysUnderLogDir(t *testing.T) {
	for _, topic := range []string{"../etc", "a/b", "..", ".", `a\b`} {
		if _, err := newEncodeSink(Config{Output: OutputFile, LogTopic: topic}); err == nil {
			t.Errorf("topic %q accepted", topic)
		}
	}
	for _, topic := range []string{"", "my-app", "demo_api.v2"} {
		if _, err := newEncodeSink(Config{Output: OutputFile, LogTopic: topic}); err != nil {
			t.Errorf("topic %q: %v", topic, err)
		}
	}
}

// B107: closing while blocked writers wait must not panic, and failed writes are counted.
func TestB107_AsyncCloseWhileBlockedAndFailuresCounted(t *testing.T) {
	before := FailedLogs.Load()
	for range 30 {
		a := newAsyncCore(slowFailSink{}, 1, false)
		var wg sync.WaitGroup
		for range 20 {
			wg.Add(1)
			go func() { defer wg.Done(); _ = a.Write(&LogItem{Message: "x"}) }()
		}
		time.Sleep(time.Millisecond)
		_ = a.Close()
		wg.Wait()
	}
	if FailedLogs.Load() == before {
		t.Fatal("sink errors were not counted")
	}
}
