package logging

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sync"

	"github.com/andywang2011/go-logging/redact"
	"gopkg.in/natefinch/lumberjack.v2"
)

type encodeSink struct {
	output   string
	writer   io.Writer
	mu       sync.Mutex // guards fmtColor and keeps colored lines from interleaving
	fmtColor *int8
	indent   bool
	maxLine  int
}

var topicPattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func validTopic(t string) bool { return topicPattern.MatchString(t) && t != "." && t != ".." }

func newEncodeSink(cfg Config) (*encodeSink, error) {
	s := &encodeSink{output: cfg.Output, maxLine: cfg.MaxLineBytes}
	if s.maxLine == 0 {
		s.maxLine = defaultMaxLineBytes
	}
	if cfg.Writer != nil && cfg.Output != OutputStd {
		return nil, fmt.Errorf("logging: Writer can only be combined with Output %q", OutputStd)
	}
	s.writer = cfg.Writer
	switch cfg.Output {
	case OutputFile:
		topic := cfg.LogTopic
		if topic == "" {
			topic = "app"
		}
		if !validTopic(topic) {
			return nil, fmt.Errorf("logging: LogTopic %q must be a single directory name (letters, digits, . _ -)", topic)
		}
		dir := cfg.LogDir
		if dir == "" {
			dir = "log"
		}
		s.writer = &lumberjack.Logger{
			Filename:   filepath.Join(dir, topic, "app.log"),
			MaxSize:    cfg.FileMaxSize,
			MaxBackups: cfg.FileBackupCount,
			MaxAge:     cfg.FileMaxAgeDays,
			Compress:   cfg.FileCompress,
			LocalTime:  true,
		}
	case OutputFmt:
		var n int8
		s.fmtColor = &n
		s.indent = true
	default:
		// stdout reads os.Stdout at Write time so tests can redirect it.
	}
	return s, nil
}

func (s *encodeSink) Write(item *LogItem) error {
	maskLogItem(item)
	b, err := encodeLogItemSafe(item, s.indent)
	if err != nil {
		return err
	}
	if s.maxLine > 0 && len(b) > s.maxLine {
		if b, err = encodeTruncated(item, s.indent, s.maxLine); err != nil {
			return err
		}
	}
	if s.output == OutputFmt && s.fmtColor != nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		*s.fmtColor = (*s.fmtColor + 3) & 7
		_, err = fmt.Printf("\x1b[0;%dm%s\x1b[0m", *s.fmtColor+30, b)
		return err
	}
	w := s.writer
	if w == nil {
		_, err = os.Stdout.Write(b)
		return err
	}
	_, err = w.Write(b)
	return err
}

func (s *encodeSink) Close() error {
	if c, ok := s.writer.(io.Closer); ok {
		return c.Close()
	}
	return nil
}

const unserializableValue = "[unserializable value omitted]"

// encodeLogItemSafe encodes item; when Request or Response cannot be encoded
// (channel, func, NaN, ...) only that field is replaced by a placeholder, so the
// rest of the line (message, ids, timing) is not lost.
func encodeLogItemSafe(item *LogItem, indent bool) ([]byte, error) {
	b, err := encodeLogItem(item, indent)
	if err == nil {
		return b, nil
	}
	cp := *item
	if _, e := json.Marshal(cp.Request); e != nil {
		cp.Request = unserializableValue
	}
	if _, e := json.Marshal(cp.Response); e != nil {
		cp.Response = unserializableValue
	}
	return encodeLogItem(&cp, indent)
}

func encodeLogItem(item *LogItem, indent bool) ([]byte, error) {
	buf := bytes.NewBuffer(nil)
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	if indent {
		enc.SetIndent("", "\t")
	}
	if err := enc.Encode(item); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// encodeTruncated re-encodes an oversized item with its payloads replaced, so a
// single huge request body cannot flood the log or exhaust the disk.
func encodeTruncated(item *LogItem, indent bool, limit int) ([]byte, error) {
	cp := *item
	note := fmt.Sprintf("[omitted: log line exceeds %d bytes]", limit)
	cp.Request, cp.Response = note, note
	if len(cp.Message) > limit/4 {
		cp.Message = redact.Compress([]byte(cp.Message), limit/4)
	}
	return encodeLogItem(&cp, indent)
}
