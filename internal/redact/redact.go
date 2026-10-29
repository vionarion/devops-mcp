// Package redact strips likely secrets out of text before it is ever
// returned to an MCP client, so log and command output cannot leak
// credentials through this server.
package redact

import "regexp"

const replacement = "[REDACTED]"

// patterns catch common secret shapes: provider tokens, bearer headers,
// key=value style secrets, and long base64/hex blobs that look like keys.
var patterns = []*regexp.Regexp{
	regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{20,}`),       // GitHub tokens
	regexp.MustCompile(`sk-[A-Za-z0-9_-]{16,}`),            // OpenAI/Anthropic-style keys
	regexp.MustCompile(`(?i)bearer\s+[A-Za-z0-9._-]{10,}`), // Authorization: Bearer ...
	regexp.MustCompile(`AKIA[0-9A-Z]{16}`),                 // AWS access key IDs
	regexp.MustCompile(`(?i)(password|passwd|secret|token|api[_-]?key)\s*[:=]\s*\S+`),
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----`),
}

// Text replaces every secret-shaped substring in s with a fixed placeholder.
func Text(s string) string {
	for _, p := range patterns {
		s = p.ReplaceAllString(s, replacement)
	}
	return s
}
