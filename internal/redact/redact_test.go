package redact

import (
	"strings"
	"testing"
)

func TestText(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string // substring that must remain redacted/absent
		gone  string // the secret itself, must not appear in output
	}{
		{"github token", "token is ghp_abcdefghijklmnopqrstuvwxyz1234 ok", "[REDACTED]", "ghp_abcdefghijklmnopqrstuvwxyz1234"},
		{"anthropic-style key", "key=sk-ant-1234567890abcdef please", "[REDACTED]", "sk-ant-1234567890abcdef"},
		{"bearer header", "Authorization: Bearer abc123.def456-token", "[REDACTED]", "abc123.def456-token"},
		{"aws access key", "AKIAABCDEFGHIJKLMNOP leaked", "[REDACTED]", "AKIAABCDEFGHIJKLMNOP"},
		{"password assignment", "password=SuperSecret123", "[REDACTED]", "SuperSecret123"},
		{"private key block", "-----BEGIN RSA PRIVATE KEY-----\nMIIBogIBAAJBAK\n-----END RSA PRIVATE KEY-----", "[REDACTED]", "MIIBogIBAAJBAK"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Text(c.input)
			if !strings.Contains(got, c.want) {
				t.Errorf("Text(%q) = %q, want it to contain %q", c.input, got, c.want)
			}
			if strings.Contains(got, c.gone) {
				t.Errorf("Text(%q) = %q, leaked secret %q", c.input, got, c.gone)
			}
		})
	}
}

func TestTextLeavesPlainLogsAlone(t *testing.T) {
	input := "Oct 29 10:00:00 host app[123]: started listening on :8080"
	if got := Text(input); got != input {
		t.Errorf("Text(%q) = %q, want unchanged", input, got)
	}
}
