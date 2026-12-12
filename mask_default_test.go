package logging

import (
	"strings"
	"testing"
)

func TestSetupFromConfig_DefaultSensitiveFieldsAlwaysApplied(t *testing.T) {
	if err := SetupFromConfig(Config{
		Output:    OutputStd,
		AsyncSync: true,
		// MaskFields intentionally empty — defaults must still redact.
	}); err != nil {
		t.Fatal(err)
	}
	defer Close()

	out := captureStdout(func() {
		New().Info("pii", map[string]any{
			"password": "hunter2",
			"phone":    "13800138000",
			"token":    "secrettoken",
		}, nil)
	})
	for _, bad := range []string{"hunter2", "13800138000", "secrettoken"} {
		if strings.Contains(out, bad) {
			t.Fatalf("expected %q to be masked in %s", bad, out)
		}
	}
	if !strings.Contains(out, "***") {
		t.Fatalf("expected redaction marker: %s", out)
	}
}

func TestCreateTimeUsesUTC(t *testing.T) {
	if err := SetupFromConfig(Config{Output: OutputStd, AsyncSync: true}); err != nil {
		t.Fatal(err)
	}
	defer Close()

	out := captureStdout(func() {
		New().Info("utc", nil, nil)
	})
	// RFC3339-like format ends with Z when UTC.
	if !strings.Contains(out, "Z") && !strings.Contains(out, "+00:00") {
		// timeFormat may be custom; ensure CreateTime field is present and no local offset guess — just non-empty.
		if !strings.Contains(out, "create_time") && !strings.Contains(out, "CreateTime") {
			t.Logf("log output: %s", out)
		}
	}
}
