package logging

import (
	"fmt"
	"io"
)

// Log level values written to the JSON level field.
const (
	// LevelFatal is the fatal log level (JSON level value 1).
	LevelFatal = 1
	// LevelError is the error log level (JSON level value 2).
	LevelError = 2
	// LevelWarn is the warn log level (JSON level value 3).
	LevelWarn = 3
	// LevelInfo is the info log level (JSON level value 4).
	LevelInfo = 4
)

// Config holds logging module settings for injection and unit tests.
type Config struct {
	// Output selects the sink: file, fmt, or std ("stdout" is accepted as an alias
	// of std; an empty value means std). Any other value is rejected by SetupFromConfig.
	Output string
	// MaskFields lists extra field names to mask with "***" (case-insensitive
	// substring match). They are added to redact.DefaultSensitiveFields, which
	// always apply.
	MaskFields []string
	// FileMaxSize is the max log file size in megabytes (file output only).
	FileMaxSize int
	// FileBackupCount is the number of rotated backups to retain (file output only).
	// Zero keeps every backup, so set a limit or FileMaxAgeDays in production.
	FileBackupCount int
	// FileMaxAgeDays deletes rotated backups older than this many days (file output only); zero keeps them.
	FileMaxAgeDays int
	// FileCompress gzips rotated backups (file output only).
	FileCompress bool
	// LogDir is the directory that holds <LogTopic>/app.log; defaults to "log" (file output only).
	LogDir string
	// LogTopic is the directory name under <LogDir>/<LogTopic>/app.log (file output only).
	LogTopic string

	// Writer, when set, receives the JSON lines instead of stdout (Output "std"
	// or empty only). Use it to ship logs to a custom destination; the writer must
	// be safe for use from the single async worker (or from many goroutines when
	// AsyncSync is set) and is closed by Close when it implements io.Closer.
	Writer io.Writer
	// MaxLineBytes caps the encoded size of one log line; Request and Response of a
	// larger line are replaced by a short notice and the Message is shortened.
	// Zero means the default (1 MiB); negative disables the cap.
	MaxLineBytes int

	// AsyncSync forces synchronous writes when true (tests/debug); default is async queue.
	AsyncSync bool
	// AsyncQueueSize is the async queue capacity (default 4096).
	AsyncQueueSize int
	// AsyncBlockWhenFull blocks the caller when the queue is full; default drops and increments DroppedLogs.
	AsyncBlockWhenFull bool
}

const (
	// OutputFile writes rotated JSON logs under log/<LogTopic>/app.log.
	OutputFile = "file"
	// OutputFmt prints colorized JSON to stdout.
	OutputFmt = "fmt"
	// OutputStd writes JSON lines to stdout.
	OutputStd = "std"

	defaultAsyncQueueSize = 4096
	defaultMaxLineBytes   = 1 << 20
)

// normalizeOutput maps the configured sink name to a canonical one and rejects
// typos instead of silently logging to stdout.
func normalizeOutput(o string) (string, error) {
	switch o {
	case "", OutputStd, "stdout":
		return OutputStd, nil
	case OutputFile, OutputFmt:
		return o, nil
	}
	return "", fmt.Errorf("logging: unsupported Output %q (want file, fmt or std)", o)
}

// ConfigDefault returns async logging defaults (Output still required for Setup).
func ConfigDefault() Config {
	return Config{
		Output:         OutputStd,
		AsyncQueueSize: defaultAsyncQueueSize,
	}
}
