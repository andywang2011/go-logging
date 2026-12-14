package logging

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"sync"

	"github.com/andywang2011/go-logging/redact"
)

// maskLogItem applies field-level masking to request/response, and key=value
// masking to the free-text fields, before JSON encoding.
// Matched string values are always replaced with "***".
func maskLogItem(item *LogItem) {
	if item == nil || item.masked {
		return
	}
	maskMu.RLock()
	defer maskMu.RUnlock()
	if len(maskFieldNames) == 0 {
		return
	}
	item.masked = true
	item.Request = maskValue(item.Request)
	item.Response = maskValue(item.Response)
	item.Message = maskText(item.Message)
	item.V1 = maskText(item.V1)
	item.V2 = maskText(item.V2)
	item.V3 = maskText(item.V3)
}

// maxMaskDepth bounds the recursion of the masker: a self-referencing map or
// slice would otherwise overflow the stack, which Go cannot recover from.
const maxMaskDepth = 32

const depthExceeded = "[max depth exceeded]"

func maskValue(v any) any { return maskValueD(v, 0) }

func maskValueD(v any, depth int) any {
	if v == nil {
		return nil
	}
	if depth > maxMaskDepth {
		return depthExceeded
	}
	switch val := v.(type) {
	case map[string]any:
		return maskMapStringAny(val, depth+1)
	case map[string]string:
		out := make(map[string]string, len(val))
		for k, s := range val {
			if fieldMatches(k) || exactFieldMatches(k, s) {
				out[k] = maskString(s)
			} else {
				out[k] = s
			}
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, el := range val {
			out[i] = maskValueD(el, depth+1)
		}
		return out
	case []string:
		return append([]string(nil), val...)
	case []byte:
		return append([]byte(nil), val...)
	default:
		rv := reflect.ValueOf(v)
		// Structs, pointers, arrays and custom marshalers are masked by the
		// keys they will have in the encoded line (json tags).
		if _, ok := v.(json.Marshaler); ok {
			return maskEncoded(v, depth+1)
		}
		switch rv.Kind() {
		case reflect.Struct, reflect.Pointer, reflect.Array:
			return maskEncoded(v, depth+1)
		}
		if rv.Kind() == reflect.Map {
			return maskReflectMap(rv, depth+1)
		}
		if rv.Kind() == reflect.Slice && rv.Type().Elem().Kind() != reflect.Uint8 {
			return maskReflectSlice(rv, depth+1)
		}
		return v
	}
}

// maskEncoded encodes v to JSON, decodes it into maps and slices (numbers kept
// verbatim) and masks that tree. A value that cannot be encoded is dropped.
func maskEncoded(v any, depth int) any {
	b, err := json.Marshal(v)
	if err != nil {
		return "[unserializable value omitted]"
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var out any
	if err := dec.Decode(&out); err != nil {
		return "[unserializable value omitted]"
	}
	return maskValueD(out, depth)
}

func maskMapStringAny(m map[string]any, depth int) map[string]any {
	out := make(map[string]any, len(m))
	for k, val := range m {
		if fieldMatches(k) || exactFieldMatches(k, val) {
			out[k] = maskScalar(val)
		} else {
			out[k] = maskValueD(val, depth)
		}
	}
	return out
}

func maskReflectMap(rv reflect.Value, depth int) map[string]any {
	out := make(map[string]any)
	for _, key := range rv.MapKeys() {
		ks := key.String()
		val := rv.MapIndex(key).Interface()
		if fieldMatches(ks) || exactFieldMatches(ks, val) {
			out[ks] = maskScalar(val)
		} else {
			out[ks] = maskValue(val)
		}
	}
	return out
}

func maskReflectSlice(rv reflect.Value, depth int) []any {
	n := rv.Len()
	out := make([]any, n)
	for i := 0; i < n; i++ {
		out[i] = maskValueD(rv.Index(i).Interface(), depth)
	}
	return out
}

func maskScalar(v any) any {
	switch s := v.(type) {
	case string:
		return maskString(s)
	case []byte:
		return maskString(string(s))
	default:
		return "***"
	}
}

func maskString(s string) string {
	if s == "" {
		return ""
	}
	return "***"
}

// exactFieldMatches applies the whole-key rules (redact.DefaultSensitiveExactFields,
// redact.DefaultSensitiveStringFields) so verification codes are masked while numeric
// status codes are kept.
func exactFieldMatches(key string, value any) bool {
	return redact.ExactKeySensitive(key, value, redact.DefaultSensitiveExactFields, redact.DefaultSensitiveStringFields)
}

func fieldMatches(key string) bool {
	kl := strings.ToLower(key)
	for _, f := range maskFieldNames {
		if f == "" {
			continue
		}
		if strings.Contains(kl, f) {
			return true
		}
	}
	return false
}

var (
	validMaskFieldName = regexp.MustCompile(`^\w+$`)
	maskMu             sync.RWMutex
)

// maskFieldNames holds the lowercase field names for substring matching.
var maskFieldNames []string

// maskNamesFor returns the lowercase field names to mask for cfg. The default
// sensitive fields always apply, so an empty MaskFields still redacts PII.
func maskNamesFor(cfg Config) ([]string, error) {
	seen := make(map[string]struct{}, len(redact.DefaultSensitiveFields)+len(cfg.MaskFields))
	var names []string
	add := func(f string) {
		lf := strings.ToLower(f)
		if _, ok := seen[lf]; ok {
			return
		}
		seen[lf] = struct{}{}
		names = append(names, lf)
	}
	for _, f := range redact.DefaultSensitiveFields {
		add(f)
	}
	for _, f := range cfg.MaskFields {
		if !validMaskFieldName.MatchString(f) {
			return nil, fmt.Errorf("invalid mask field name: %s", f)
		}
		add(f)
	}
	return names, nil
}

func setMaskNames(names []string) {
	maskMu.Lock()
	defer maskMu.Unlock()
	maskFieldNames = names
}
