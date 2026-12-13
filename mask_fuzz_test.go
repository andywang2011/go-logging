package logging

import (
	"strings"
	"testing"
)

func FuzzMaskText(f *testing.F) {
	for _, s := range []string{"Bearer abc.def.ghi", "password=hunter2 user=x", "?code=123456&state=1", `{"token":"abc"}`, ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := maskText(s) // must not panic
		if s == "" && out != "" {
			t.Fatalf("empty in, got %q", out)
		}
		// Bearer credentials must not survive masking.
		if strings.Contains(s, "Bearer secrettoken123") && strings.Contains(out, "secrettoken123") {
			t.Fatalf("token leaked: %q", out)
		}
	})
}
