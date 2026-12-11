package logging

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestDefaultRedactor_Headers(t *testing.T) {
	r := NewDefaultRedactor()
	h := http.Header{}
	h.Set("Authorization", "Bearer secret")
	h.Set("Authorization-Token", "tok")
	h.Set("Content-Type", "application/json")
	out := r.RedactHeaders(h)
	if out["Authorization"] != "***" || out["Authorization-Token"] != "***" {
		t.Fatalf("%v", out)
	}
	if out["Content-Type"] != "application/json" {
		t.Fatalf("%v", out)
	}
}

func TestDefaultRedactor_JSONBody(t *testing.T) {
	r := NewDefaultRedactor()
	in := `{"username":"a","password":"p","nested":{"token":"t","ok":1}}`
	out := r.RedactJSONBody(in)
	if strings.Contains(out, `"p"`) || strings.Contains(out, `"t"`) {
		t.Fatalf("not redacted: %s", out)
	}
	if !strings.Contains(out, `"username":"a"`) || !strings.Contains(out, `"ok":1`) {
		t.Fatalf("over-redacted: %s", out)
	}
}

func TestDefaultRedactor_NonJSONOmitted(t *testing.T) {
	r := NewDefaultRedactor()
	if got := r.RedactJSONBody("not-json"); got != "[non-json body omitted]" {
		t.Fatalf("%q", got)
	}
}

func TestDefaultRedactor_NonJSONVariants(t *testing.T) {
	r := NewDefaultRedactor()
	const omitted = "[non-json body omitted]"
	for _, in := range []string{"{broken", "[1,2", "  plain text  ", "password=hunter2"} {
		if got := r.RedactJSONBody(in); got != omitted {
			t.Errorf("RedactJSONBody(%q) = %q, want %q", in, got, omitted)
		}
	}
	if got := r.RedactJSONBody(""); got != "" {
		t.Errorf("empty body: %q", got)
	}
}

func TestDefaultRedactor_VerificationCodesRedacted(t *testing.T) {
	r := NewDefaultRedactor()
	in := `{"code":"123456","password":"hunter2","otp":"654321","verify_code":"111111","sms_code":"222222","captcha":"abcd","Code":"UPPER1","nested":{"code":"999999"},"list":[{"code":"888888"}]}`
	out := r.RedactJSONBody(in)
	for _, leaked := range []string{"123456", "hunter2", "654321", "111111", "222222", "abcd", "UPPER1", "999999", "888888"} {
		if strings.Contains(out, leaked) {
			t.Errorf("value %q leaked: %s", leaked, out)
		}
	}
}

func TestDefaultRedactor_NumericStatusCodeKept(t *testing.T) {
	r := NewDefaultRedactor()
	out := r.RedactJSONBody(`{"code":40001,"msg":"bad","data":{"code":0}}`)
	if !strings.Contains(out, `"code":40001`) || !strings.Contains(out, `"code":0`) {
		t.Fatalf("numeric status code must be preserved: %s", out)
	}
	if strings.Contains(out, "***") {
		t.Fatalf("numeric code must not be masked: %s", out)
	}
}

func TestDefaultRedactor_NumericOTPRedacted(t *testing.T) {
	r := NewDefaultRedactor()
	out := r.RedactJSONBody(`{"otp":123456,"sms_code":654321}`)
	if strings.Contains(out, "123456") || strings.Contains(out, "654321") {
		t.Fatalf("numeric otp leaked: %s", out)
	}
}

func TestDefaultRedactor_APIKeyRedacted(t *testing.T) {
	r := NewDefaultRedactor()
	out := r.RedactJSONBody(`{"api_key":"AK-123","x-api_key":"AK-456","client_secret":"CS-789"}`)
	for _, leaked := range []string{"AK-123", "AK-456", "CS-789"} {
		if strings.Contains(out, leaked) {
			t.Errorf("%q leaked: %s", leaked, out)
		}
	}
}

func TestDefaultRedactor_RedactMapCode(t *testing.T) {
	r := NewDefaultRedactor()
	out := r.RedactMap(map[string]any{"code": "123456", "status": map[string]any{"code": 7}})
	if out["code"] != "***" {
		t.Fatalf("string code not redacted: %v", out)
	}
	if got := out["status"].(map[string]any)["code"]; got != 7 {
		t.Fatalf("numeric code changed: %v", got)
	}
}

func TestDefaultRedactor_RedactQuery(t *testing.T) {
	r := NewDefaultRedactor()
	q := url.Values{
		"client_secret": {"SUPERSECRET"},
		"code":          {"AUTHCODE"},
		"api_key":       {"AK"},
		"Access_Token":  {"AT"},
		"state":         {"keep-me"},
	}
	out := r.RedactQuery(q)
	for _, k := range []string{"client_secret", "code", "api_key", "Access_Token"} {
		if len(out[k]) != 1 || out[k][0] != "***" {
			t.Errorf("%s not redacted: %v", k, out[k])
		}
	}
	if out.Get("state") != "keep-me" {
		t.Errorf("state over-redacted: %v", out)
	}
	if q.Get("code") != "AUTHCODE" {
		t.Errorf("input mutated: %v", q)
	}
	if r.RedactQuery(nil) != nil {
		t.Errorf("nil query must stay nil")
	}
}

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

func TestDefaultRedactor_RedactMapMultiValueCode(t *testing.T) {
	r := NewDefaultRedactor()
	out := r.RedactMap(map[string]any{"code": []string{"a1", "b2"}})
	if v, ok := out["code"].(string); !ok || v != "***" {
		t.Fatalf("multi-value code not redacted: %#v", out["code"])
	}
}
