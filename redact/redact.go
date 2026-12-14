// Package redact masks sensitive HTTP headers and JSON or map payloads before they are logged.
package redact

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Redactor redacts sensitive HTTP headers and JSON/map payloads for logs and audit trails.
type Redactor interface {
	RedactHeaders(h http.Header) map[string]any
	RedactJSONBody(body string) string
	RedactMap(m map[string]any) map[string]any
}

// DefaultSensitiveHeaders are redacted regardless of AES field config.
var DefaultSensitiveHeaders = []string{
	"Authorization",
	"Authorization-Token",
	"Authorization-AppKey",
	"Cookie",
	"Set-Cookie",
	"X-Api-Key",
	"X-Auth-Token",
	"Proxy-Authorization",
	"X-Csrf-Token",
	"X-Xsrf-Token",
	"X-Amz-Security-Token",
}

// DefaultSensitiveFields are matched case-insensitively as substrings of JSON keys.
var DefaultSensitiveFields = []string{
	"password",
	"passwd",
	"secret",
	"token",
	"access_key",
	"private_key",
	"card",
	"ssn",
	"cvv",
	"pin",
	"id_card",
	"id_number",
	"passport",
	"birthday",
	"real_name",
	"email",
	"phone",
	"mobile",
	"address",
	"totp_secret",
	"recovery_code",
	"api_key",
	"apikey",
	"session_key",
	"sessionkey",
	"credential",
	"api_v3",
	"aes_key",
	"signing_key",
	"auth_code",
	"bank_account",
}

// DefaultSensitiveExactFields are matched case-insensitively against the whole
// JSON key (not as a substring) and redacted for every value type. They carry
// one-time verification material that would let a log reader sign in.
var DefaultSensitiveExactFields = []string{
	"otp",
	"verify_code",
	"sms_code",
	"captcha",
}

// DefaultSensitiveStringFields are matched case-insensitively against the whole
// JSON key and redacted only when the value is a string. A numeric value under
// the same key (for example the envelope status code {"code":40001}) is kept.
// Do not add "code" to DefaultSensitiveFields: substring matching would also
// mask numeric status codes.
var DefaultSensitiveStringFields = []string{
	"code",
}

// Placeholder replaces every redacted value.
const Placeholder = "***"

// DefaultRedactor implements Redactor with configurable header and field name lists.
type DefaultRedactor struct {
	// Headers are header names (case-insensitive prefix match) redacted in RedactHeaders.
	Headers []string
	// Fields are JSON keys matched as case-insensitive substrings; any value type is redacted.
	Fields []string
	// ExactFields are JSON keys matched as a whole (case-insensitive); any value type is redacted.
	ExactFields []string
	// StringFields are JSON keys matched as a whole (case-insensitive); only string values are redacted.
	StringFields []string
}

// NewDefaultRedactor returns a Redactor with DefaultSensitiveHeaders and DefaultSensitiveFields.
func NewDefaultRedactor() *DefaultRedactor {
	return &DefaultRedactor{
		Headers: append([]string(nil), DefaultSensitiveHeaders...),
		Fields:  append([]string(nil), DefaultSensitiveFields...),

		ExactFields:  append([]string(nil), DefaultSensitiveExactFields...),
		StringFields: append([]string(nil), DefaultSensitiveStringFields...),
	}
}

// RedactHeaders copies headers, replacing sensitive values with ***.
func (r *DefaultRedactor) RedactHeaders(h http.Header) map[string]any {
	out := make(map[string]any, len(h))
	if h == nil {
		return out
	}
	for k, vals := range h {
		if r.headerSensitive(k) {
			out[k] = Placeholder
			continue
		}
		if len(vals) == 1 {
			out[k] = vals[0]
		} else {
			cp := make([]string, len(vals))
			copy(cp, vals)
			out[k] = cp
		}
	}
	return out
}

// RedactJSONBody parses JSON object/array payloads and redacts sensitive keys.
// Non-JSON bodies are replaced with "[non-json body omitted]" (GDPR data minimization).
func (r *DefaultRedactor) RedactJSONBody(body string) string {
	const omitted = "[non-json body omitted]"
	if body == "" {
		return body
	}
	trim := strings.TrimSpace(body)
	if len(trim) == 0 || (trim[0] != '{' && trim[0] != '[') {
		return omitted
	}
	// UseNumber keeps numbers verbatim: decoding into float64 would rewrite ids
	// above 2^53 (snowflake ids) in the logged copy.
	dec := json.NewDecoder(strings.NewReader(body))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return omitted
	}
	if _, err := dec.Token(); err != io.EOF {
		return omitted // trailing data after the JSON value
	}
	redacted := r.redactValue(v)
	b, err := json.Marshal(redacted)
	if err != nil {
		return omitted
	}
	return string(b)
}

// RedactMap returns a deep copy with sensitive keys replaced.
func (r *DefaultRedactor) RedactMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out, _ := r.redactValue(m).(map[string]any)
	return out
}

func (r *DefaultRedactor) headerSensitive(name string) bool {
	nl := strings.ToLower(name)
	for _, h := range r.Headers {
		if strings.EqualFold(h, name) || strings.HasPrefix(nl, strings.ToLower(h)) {
			return true
		}
	}
	return false
}

func (r *DefaultRedactor) fieldSensitive(key string) bool {
	kl := strings.ToLower(key)
	for _, f := range r.Fields {
		if f == "" {
			continue
		}
		if strings.Contains(kl, strings.ToLower(f)) {
			return true
		}
	}
	return false
}

// keySensitive reports whether the value stored under key must be redacted.
func (r *DefaultRedactor) keySensitive(key string, value any) bool {
	if r.fieldSensitive(key) {
		return true
	}
	return ExactKeySensitive(key, value, r.ExactFields, r.StringFields)
}

// ExactKeySensitive applies the whole-key rules: exact matches always redact,
// string-only matches redact when value is a string, []byte or []string.
func ExactKeySensitive(key string, value any, exact, stringOnly []string) bool {
	for _, f := range exact {
		if f != "" && strings.EqualFold(key, f) {
			return true
		}
	}
	if !isStringValue(value) {
		return false
	}
	for _, f := range stringOnly {
		if f != "" && strings.EqualFold(key, f) {
			return true
		}
	}
	return false
}

func isStringValue(v any) bool {
	switch v.(type) {
	case string, []byte, []string:
		return true
	default:
		return false
	}
}

// RedactQuery returns a copy of q with sensitive parameters replaced by ***.
// Query values are always strings, so string-only keys such as "code" are
// redacted too. The input is not modified; a nil query stays nil.
func (r *DefaultRedactor) RedactQuery(q url.Values) url.Values {
	if q == nil {
		return nil
	}
	out := make(url.Values, len(q))
	for k, vs := range q {
		if r.keySensitive(k, "") {
			out[k] = []string{Placeholder}
			continue
		}
		out[k] = append([]string(nil), vs...)
	}
	return out
}

// maxRedactDepth bounds recursion so a self-referencing map cannot overflow the stack.
const maxRedactDepth = 32

func (r *DefaultRedactor) redactValue(v any) any { return r.redactValueD(v, 0) }

func (r *DefaultRedactor) redactValueD(v any, depth int) any {
	if depth > maxRedactDepth {
		return "[max depth exceeded]"
	}
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, child := range val {
			if r.keySensitive(k, child) {
				out[k] = Placeholder
			} else {
				out[k] = r.redactValueD(child, depth+1)
			}
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, child := range val {
			out[i] = r.redactValueD(child, depth+1)
		}
		return out
	default:
		return v
	}
}
