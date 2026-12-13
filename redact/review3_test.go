package redact

import (
	"net/http"
	"strings"
	"testing"
)

func TestRedactJSONBody_KeepsLargeIntegersVerbatim(t *testing.T) {
	got := NewDefaultRedactor().RedactJSONBody(`{"id":1234567890123456789,"ratio":1.50,"password":"p"}`)
	if !strings.Contains(got, `"id":1234567890123456789`) || !strings.Contains(got, `"ratio":1.50`) || strings.Contains(got, `"p"`) {
		t.Fatalf("got %s", got)
	}
}

func TestRedactJSONBody_TrailingDataIsOmitted(t *testing.T) {
	if got := NewDefaultRedactor().RedactJSONBody(`{"a":1}{"password":"p"}`); got != "[non-json body omitted]" {
		t.Fatalf("got %s", got)
	}
}

func TestRedact_WeChatSessionKeyAndMoreDefaults(t *testing.T) {
	r := NewDefaultRedactor()
	got := r.RedactJSONBody(`{"openid":"o","session_key":"SK","sessionKey":"SK2","api_v3_key":"K3","aes_key":"AK","auth_code":"AC","Credentials":{"x":"y"}}`)
	for _, leak := range []string{"SK", "SK2", "K3", "AK", "AC", `"x"`} {
		if strings.Contains(got, `"`+leak+`"`) || strings.Contains(got, `:"`+leak) {
			t.Fatalf("%s leaked in %s", leak, got)
		}
	}
	h := http.Header{"X-Csrf-Token": {"c"}, "X-Amz-Security-Token": {"a"}, "X-Request-Id": {"keep"}}
	out := r.RedactHeaders(h)
	if out["X-Csrf-Token"] != Placeholder || out["X-Amz-Security-Token"] != Placeholder || out["X-Request-Id"] != "keep" {
		t.Fatalf("headers = %v", out)
	}
}
