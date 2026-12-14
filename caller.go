package logging

import (
	"runtime"
	"strings"
)

// modulePath is this module's import path as it appears in function names.
const modulePath = "github.com/andywang2011/go-logging"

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
	fn := frame.Function
	// This package's own frames, matched by import path rather than file path so a
	// checkout directory that happens to be called go-logging is not skipped.
	if strings.HasPrefix(fn, modulePath+".") || strings.HasPrefix(fn, modulePath+"/") {
		return !strings.HasSuffix(frame.File, "_test.go")
	}
	// Other libraries from the module cache (wrappers around this package).
	if strings.Contains(frame.File, "/pkg/mod/") {
		return true
	}
	for _, prefix := range []string{
		"runtime.", "internal/", "testing.", "reflect.",
	} {
		if strings.HasPrefix(fn, prefix) {
			return true
		}
	}
	return false
}
