package main

import (
	"fmt"
	"strings"

	"github.com/ivuorinen/sieve-to-mermaid/internal/sieve"
)

const (
	maxLabelString = 40 // runes kept from each string argument
	maxLabelList   = 3  // items kept from each string list
)

// formatNode renders a command or test as Sieve-like text for a Mermaid
// label, already escaped. Long strings and lists are shortened so a label
// stays readable; test-list items go on separate lines.
func formatNode(n *sieve.Node) string {
	var b strings.Builder
	writeNode(&b, n)

	return b.String()
}

// writeNode writes n's name, its arguments and its test or test-list to b.
func writeNode(b *strings.Builder, n *sieve.Node) {
	b.WriteString(escapeLabel(n.Name))
	for _, a := range n.Args {
		b.WriteByte(' ')
		writeArg(b, a)
	}
	switch {
	case n.TestList:
		b.WriteByte('(')
		for i, t := range n.Tests {
			if i > 0 {
				b.WriteString(",<br>")
			}
			writeNode(b, t)
		}
		b.WriteByte(')')
	case len(n.Tests) == 1:
		b.WriteByte(' ')
		writeNode(b, n.Tests[0])
	}
}

// writeArg writes one argument to b: a string quoted and shortened, a string
// list cut after maxLabelList items, a tag or number as written.
func writeArg(b *strings.Builder, a sieve.Arg) {
	switch a.Kind {
	case sieve.ArgString:
		writeQuoted(b, a.Strings[0])
	case sieve.ArgStringList:
		b.WriteByte('[')
		for i, s := range a.Strings {
			if i == maxLabelList {
				fmt.Fprintf(b, ", +%d more", len(a.Strings)-maxLabelList)

				break
			}
			if i > 0 {
				b.WriteString(", ")
			}
			writeQuoted(b, s)
		}
		b.WriteByte(']')
	default: // tags and numbers, as written
		b.WriteString(escapeLabel(a.Text))
	}
}

// writeQuoted writes s to b between escaped double quotes, shortened to
// maxLabelString runes.
func writeQuoted(b *strings.Builder, s string) {
	b.WriteString("#quot;")
	b.WriteString(escapeLabel(truncateRunes(s, maxLabelString)))
	b.WriteString("#quot;")
}
