package main

import (
	"strings"
	"unicode"
)

// Mermaid's default renderer limits (mermaid 11 config: maxEdges, maxTextSize).
// A diagram past either is refused by the renderer, so the CLI warns.
const (
	mermaidMaxEdges    = 500
	mermaidMaxTextSize = 50000
)

// escapeLabel makes s safe inside a double-quoted Mermaid label. Characters
// that could close the label or be read as markup become Mermaid entity
// codes; control characters, line breaks included, become spaces, so input
// can never start a new diagram statement. "%" is escaped because Mermaid
// extracts %%{...}%% directives from the whole diagram text before parsing,
// labels included, and would apply one found in a script string.
func escapeLabel(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if entity, ok := labelEntities[r]; ok {
			b.WriteString(entity)
		} else if unicode.IsControl(r) {
			b.WriteByte(' ')
		} else {
			b.WriteRune(r)
		}
	}

	return b.String()
}

// labelEntities maps the characters escapeLabel replaces to Mermaid entity
// codes.
var labelEntities = map[rune]string{
	'#': "#35;", '%': "#37;", '"': "#quot;", '<': "#lt;",
	'>': "#gt;", '&': "#amp;", '|': "#124;", '`': "#96;",
}

// truncateRunes shortens s to at most n runes, marking a cut with "…".
func truncateRunes(s string, n int) string {
	count := 0
	for i := range s {
		if count == n {
			return s[:i] + "…"
		}
		count++
	}

	return s
}
