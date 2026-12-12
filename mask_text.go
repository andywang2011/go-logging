package logging

import (
	"regexp"
	"strings"

	"github.com/andywang2011/go-logging/redact"
)

// Free-text fields (Message, V1-V3) are scanned for "sensitiveKey=value" and
// "sensitiveKey: value". Only credential-like keys are listed: the broader JSON
// field list ("pin", "card", "address", ...) would rewrite ordinary prose.
var (
	textKeyFragments = []string{
		"password", "passwd", "secret", "token", "access_key", "private_key",
		"api_key", "apikey", "recovery_code", "cvv",
	}
	// textPairRe: key, optional closing quote, separator, optional quote, value.
	textPairRe = regexp.MustCompile(`([A-Za-z0-9_\-]+)(["']?\s*[=:]\s*["']?)([^\s&,;"'{}\[\]]+)`)
	// textQueryCodeRe: an OAuth authorization code in a query string. A bare
	// "code=40001" in prose is a status code and is kept.
	textQueryCodeRe = regexp.MustCompile(`(?i)([?&]code=)[^\s&"']+`)
	textBearerRe    = regexp.MustCompile(`(?i)(\bbearer\s+)[A-Za-z0-9._~+/=\-]{8,}`)
)

func textKeySensitive(key string) bool {
	kl := strings.ToLower(key)
	for _, f := range redact.DefaultSensitiveExactFields {
		if kl == strings.ToLower(f) {
			return true
		}
	}
	for _, f := range textKeyFragments {
		if strings.Contains(kl, f) {
			return true
		}
	}
	return false
}

func maskText(s string) string {
	if s == "" {
		return s
	}
	s = textBearerRe.ReplaceAllString(s, "${1}"+redact.Placeholder)
	s = textQueryCodeRe.ReplaceAllString(s, "${1}"+redact.Placeholder)
	return textPairRe.ReplaceAllStringFunc(s, func(m string) string {
		g := textPairRe.FindStringSubmatch(m)
		if !textKeySensitive(g[1]) {
			return m
		}
		return g[1] + g[2] + redact.Placeholder
	})
}
