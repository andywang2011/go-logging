package redact

import (
	"bytes"
	"strconv"
)

const compressedDescWordLen = 48

// SpreadMaps flattens url.Values or http.Header slice values into map[string]any,
// the shape Redactor.RedactMap expects.
func SpreadMaps(m map[string][]string) map[string]any {
	res := make(map[string]any, len(m))
	for k, v := range m {
		if len(v) == 1 {
			res[k] = v[0]
		} else {
			res[k] = v
		}
	}
	return res
}

// Compress truncates b to keepLen bytes and inserts an omission marker for the middle section.
func Compress(b []byte, keepLen int) string {
	if l := len(b); l > keepLen+compressedDescWordLen {
		buf := bytes.NewBuffer(nil)
		buf.Grow(keepLen + compressedDescWordLen)
		buf.Write(b[:keepLen/2])
		buf.WriteString("***omitted{")
		buf.WriteString(strconv.Itoa(l - keepLen))
		buf.WriteString("}chars***")
		buf.Write(b[l-keepLen/2:])
		return buf.String()
	}
	return string(b)
}
