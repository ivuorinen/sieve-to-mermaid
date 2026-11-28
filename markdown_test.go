package main

import (
	"errors"
	"testing"
)

// A script that could not be read is an "Error", not a "Parse error"; a
// script with nothing to summarize gets its diagram alone; with no overview,
// that section is left out.
func TestRenderDocument(t *testing.T) {
	results := []scriptResult{
		{path: "unread.sieve", err: errors.New("permission denied")},
		{path: "bare.sieve", flow: flow{text: "flowchart TD\n"}},
	}
	got := string(renderDocument(results, ""))
	want := "# Sieve rules\n\nScripts: 2\n" +
		"\n## unread\\.sieve\n\nError: permission denied\n" +
		"\n## bare\\.sieve\n\n```mermaid\nflowchart TD\n```\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestEscapeMarkdown(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"plain", "plain"},
		{"x`#*.sieve", "x\\`\\#\\*\\.sieve"},
		{"<script>", "\\<script\\>"},
		{"[a](b)", "\\[a\\]\\(b\\)"},
		{"a_b|c~d!e+f-g{h}", "a\\_b\\|c\\~d\\!e\\+f\\-g\\{h\\}"},
		{`back\slash`, `back\\slash`},
		{"line\nbreak\r\x00", "line break  "},
		// Unescaped, "&amp;" would render as "&", and "$a$" as math on GitHub.
		{"R&amp;D", `R\&amp;D`},
		{"Projects/$a, Projects/$b", `Projects/\$a, Projects/\$b`},
	}
	for _, tt := range tests {
		if got := escapeMarkdown(tt.in); got != tt.want {
			t.Errorf("escapeMarkdown(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
