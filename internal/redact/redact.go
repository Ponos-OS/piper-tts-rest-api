// Package redact hides secrets in values that are about to be logged.
package redact

import (
	"net/url"
	"strings"
)

// Value replaces a secret.
const Value = "[REDACTED]"

// IsSensitive reports whether a header or query parameter name holds a secret.
// The name is case-insensitive, and "_" and "-" are the same.
func IsSensitive(name string) bool {
	switch strings.ReplaceAll(strings.ToLower(name), "_", "-") {
	case "apikey", "api-key", "x-api-key",
		"authorization", "proxy-authorization",
		"access-token", "id-token", "refresh-token", "token", "jwt",
		"x-auth-token", "x-access-token", "x-csrf-token", "x-xsrf-token",
		"cookie", "set-cookie", "session", "session-id", "sessionid",
		"passwd", "password", "secret", "client-secret", "assertion",
		"signature", "sig", "awsaccesskeyid",
		"x-amz-signature", "x-amz-credential", "x-amz-security-token",
		"x-goog-signature", "x-goog-credential":
		return true
	default:
		return false
	}
}

// Query returns a raw query string with the values of secret parameters replaced.
// Everything else keeps its order and encoding.
func Query(rawQuery string) string {
	pairs := strings.Split(rawQuery, "&")
	for i, pair := range pairs {
		name, _, hasValue := strings.Cut(pair, "=")
		decoded, err := url.QueryUnescape(name)
		if err != nil {
			decoded = name
		}
		if hasValue && IsSensitive(decoded) {
			pairs[i] = name + "=" + Value
		}
	}

	return strings.Join(pairs, "&")
}
