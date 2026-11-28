package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestEscapeLabel(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{`plain text`, `plain text`},
		{`#`, `#35;`},
		{`"`, `#quot;`},
		{`<script>`, `#lt;script#gt;`},
		{`a&b`, `a#amp;b`},
		{`a|b`, `a#124;b`},
		{"a`b", `a#96;b`},
		// "#" is escaped on its own, so an entity in the input stays literal.
		{`#quot;`, `#35;quot;`},
		{"a\nb\rc\td\x00e", `a b c d e`},
		{`%%{init: {'theme':'forest'}}%% -->`, `#37;#37;{init: {'theme':'forest'}}#37;#37; --#gt;`},
		{`grüße`, `grüße`},
	}
	for _, tt := range tests {
		if got := escapeLabel(tt.in); got != tt.want {
			t.Errorf("escapeLabel(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestTruncateRunes(t *testing.T) {
	tests := []struct {
		in   string
		n    int
		want string
	}{
		{"short", 40, "short"},
		{strings.Repeat("a", 40), 40, strings.Repeat("a", 40)},
		{strings.Repeat("a", 41), 40, strings.Repeat("a", 40) + "…"},
		{strings.Repeat("ä", 41), 40, strings.Repeat("ä", 40) + "…"},
		{"", 3, ""},
	}
	for _, tt := range tests {
		got := truncateRunes(tt.in, tt.n)
		if got != tt.want {
			t.Errorf("truncateRunes(%q, %d) = %q, want %q", tt.in, tt.n, got, tt.want)
		}
		if !utf8.ValidString(got) {
			t.Errorf("truncateRunes(%q, %d) = %q is not valid UTF-8", tt.in, tt.n, got)
		}
	}
}
