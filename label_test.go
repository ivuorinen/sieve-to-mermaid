package main

import (
	"strings"
	"testing"

	"github.com/ivuorinen/sieve-to-mermaid/internal/sieve"
)

// firstTest parses `if <test> {}` and returns the test.
func firstTest(t *testing.T, test string) *sieve.Node {
	t.Helper()
	s, err := sieve.Parse("if " + test + " {}")
	if err != nil {
		t.Fatalf("parse %q: %v", test, err)
	}

	return s.Commands[0].Tests[0]
}

func TestFormatNode(t *testing.T) {
	tests := []struct {
		test, want string
	}{
		{`size :over 100K`, `size :over 100K`},
		{`header :is "X" ["a", "b", "c", "d", "e"]`,
			`header :is #quot;X#quot; [#quot;a#quot;, #quot;b#quot;, #quot;c#quot;, +2 more]`},
		{`anyof (not exists "X", true)`, `anyof(not exists #quot;X#quot;,<br>true)`},
		{`header :contains "Subject" "` + strings.Repeat("x", 41) + `"`,
			`header :contains #quot;Subject#quot; #quot;` + strings.Repeat("x", 40) + `…#quot;`},
		{`header :is "X" "a|b\"c<d>#e"`, `header :is #quot;X#quot; #quot;a#124;b#quot;c#lt;d#gt;#35;e#quot;`},
		{"header :is \"X\" \"cr\rnul\x00lf\nend\"", `header :is #quot;X#quot; #quot;cr nul lf end#quot;`},
	}
	for _, tt := range tests {
		if got := formatNode(firstTest(t, tt.test)); got != tt.want {
			t.Errorf("formatNode(%q)\n got %s\nwant %s", tt.test, got, tt.want)
		}
	}
}
