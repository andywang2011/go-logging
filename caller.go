package logging

import (
	"os"
	"runtime"
	"strings"
)

// getFilterCallers returns caller file:line when v2 is unset (skips this package, /mod/, stdlib).
func getFilterCallers() (file string, line int, ok bool) {
	var pcs [16]uintptr
	n := runtime.Callers(2, pcs[:])
	if n == 0 {
		return "", 0, false
	}
	frames := runtime.CallersFrames(pcs[:n])
	const maxCallerScan = len(pcs)
	for i := 0; i < maxCallerScan; i++ {
		frame, more := frames.Next()
		if !skipCallerFrame(frame) {
			return frame.File, frame.Line, true
		}
		if !more {
			break
		}
	}
	return "", 0, false
}

// skipCallerFrame reports whether a stack frame should be skipped when resolving v2.
func skipCallerFrame(frame runtime.Frame) bool {
	if strings.Contains(frame.File, "/mod/") {
		return true
	}
	if strings.Contains(frame.File, "go-logging"+string(os.PathSeparator)) {
		return !strings.HasSuffix(frame.File, "_test.go")
	}
	fn := frame.Function
	for _, prefix := range []string{
		"runtime.", "internal/", "testing.", "reflect.",
	} {
		if strings.HasPrefix(fn, prefix) {
			return true
		}
	}
	return false
}
