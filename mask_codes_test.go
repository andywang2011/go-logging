package logging

import (
	"strings"
	"testing"
)

func TestMaskLogItem_VerificationCodes(t *testing.T) {
	if err := SetupFromConfig(Config{Output: OutputStd, AsyncSync: true}); err != nil {
		t.Fatal(err)
	}
	defer Close()

	out := captureStdout(func() {
		New().Info("login", map[string]any{
			"code":     "123456",
			"otp":      "654321",
			"password": "hunter2",
			"resp":     map[string]any{"code": 40001},
		}, map[string]string{"code": "777777", "captcha": "xyz"})
	})
	for _, leaked := range []string{"123456", "654321", "hunter2", "777777", "xyz"} {
		if strings.Contains(out, leaked) {
			t.Errorf("%q leaked into log line: %s", leaked, out)
		}
	}
	if !strings.Contains(out, "40001") {
		t.Errorf("numeric status code should survive: %s", out)
	}
}
