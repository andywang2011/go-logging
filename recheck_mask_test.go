package logging

import (
	"encoding/json"
	"strings"
	"testing"
)

type recheckUserReq struct {
	ID          int    `json:"id"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	NewPassword string `json:"new_password"`
	Code        string `json:"code"`
}

func recheckLog(t *testing.T, fn func()) string {
	t.Helper()
	if err := SetupFromConfig(Config{Output: OutputStd, AsyncSync: true}); err != nil {
		t.Fatal(err)
	}
	defer Close()
	return captureStdout(fn)
}

// S-044: request structs (and anything nesting them) must be masked by json tag.
func TestRecheckS044_StructPayloadsAreMasked(t *testing.T) {
	req := recheckUserReq{ID: 9007199254740993, Username: "alice", Password: "NewSecret1", NewPassword: "NewSecret2", Code: "135790"}
	cases := map[string]any{
		"struct":     req,
		"pointer":    &req,
		"slice":      []recheckUserReq{req},
		"nested map": map[string]any{"body": req},
		"raw json":   json.RawMessage(`{"password":"NewSecret1","username":"alice","id":9007199254740993}`),
	}
	for name, payload := range cases {
		out := recheckLog(t, func() { New().ErrorL("user create", payload, "boom") })
		for _, bad := range []string{"NewSecret1", "NewSecret2", "135790"} {
			if strings.Contains(out, bad) {
				t.Errorf("%s: %q reached the log: %s", name, bad, out)
			}
		}
		for _, keep := range []string{"alice", "9007199254740993"} {
			if !strings.Contains(out, keep) {
				t.Errorf("%s: %q was lost: %s", name, keep, out)
			}
		}
	}
}

func TestRecheckS044_NumericStatusCodeInStructIsKept(t *testing.T) {
	out := recheckLog(t, func() {
		New().Info("resp", nil, struct {
			Code int `json:"code"`
		}{Code: 40001})
	})
	if !strings.Contains(out, `"code":40001`) {
		t.Errorf("numeric status code was masked: %s", out)
	}
}
