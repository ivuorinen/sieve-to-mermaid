package main

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/ivuorinen/sieve-to-mermaid/internal/sieve"
)

// escapeMarkdown makes s inert in Markdown text: punctuation that could start
// markup is backslash-escaped, and control characters, line breaks included,
// become spaces so s stays on its line. "&" would start an entity reference,
// and "$" GitHub's inline math, for which GitHub documents "\$" as the escape.
func escapeMarkdown(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case strings.ContainsRune("\\`*_{}[]<>()#+-.!|~&$", r):
			b.WriteByte('\\')
			b.WriteRune(r)
		case unicode.IsControl(r):
			b.WriteByte(' ')
		default:
			b.WriteRune(r)
		}
	}

	return b.String()
}

// renderDocument assembles the Markdown document: the overview, then one
// section per script, in input order. The output depends only on the inputs,
// so regenerating it gives a clean diff.
func renderDocument(results []scriptResult, overview string) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# Sieve rules\n\nScripts: %d\n", len(results))
	if overview != "" {
		b.WriteString("\n## Overview\n\n")
		writeMermaid(&b, overview)
	}
	for _, r := range results {
		fmt.Fprintf(&b, "\n## %s\n\n", escapeMarkdown(r.path))
		if r.err != nil {
			label := "Error"
			if _, ok := errors.AsType[*sieve.Error](r.err); ok {
				label = "Parse error"
			}
			fmt.Fprintf(&b, "%s: %s\n", label, escapeMarkdown(r.err.Error()))

			continue
		}
		summary := false
		if len(r.flow.requires) > 0 {
			fmt.Fprintf(&b, "- Requires: %s\n", escapeMarkdown(strings.Join(r.flow.requires, ", ")))
			summary = true
		}
		if len(r.flow.destinations) > 0 {
			names := make([]string, len(r.flow.destinations))
			for i, d := range r.flow.destinations {
				names[i] = d.String()
			}
			fmt.Fprintf(&b, "- Destinations: %s\n", escapeMarkdown(strings.Join(names, ", ")))
			summary = true
		}
		if summary {
			b.WriteByte('\n')
		}
		writeMermaid(&b, r.flow.text)
	}

	return b.Bytes()
}

// writeMermaid writes text, a diagram ending in a newline, as a fenced
// mermaid code block.
func writeMermaid(b *bytes.Buffer, text string) {
	b.WriteString("```mermaid\n")
	b.WriteString(text)
	b.WriteString("```\n")
}
