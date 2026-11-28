package sieve

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// dump renders nodes compactly: name@line:col, arguments, <trailing test> or
// (test-list), {block}.
func dump(nodes []*Node) string {
	var b strings.Builder
	for i, n := range nodes {
		if i > 0 {
			b.WriteByte(' ')
		}
		dumpNode(&b, n)
	}

	return b.String()
}

func dumpNode(b *strings.Builder, n *Node) {
	fmt.Fprintf(b, "%s@%d:%d", n.Name, n.Line, n.Col)
	for _, a := range n.Args {
		switch a.Kind {
		case ArgTag:
			fmt.Fprintf(b, " tag(%s)", a.Text)
		case ArgNumber:
			fmt.Fprintf(b, " num(%s)", a.Text)
		case ArgString:
			fmt.Fprintf(b, " str%q", a.Strings)
		case ArgStringList:
			fmt.Fprintf(b, " list%q", a.Strings)
		}
	}
	if len(n.Tests) > 0 {
		open, sep, closing := " <", "", ">"
		if n.TestList {
			open, closing = " (", ")"
		}
		b.WriteString(open)
		for _, t := range n.Tests {
			b.WriteString(sep)
			dumpNode(b, t)
			sep = ", "
		}
		b.WriteString(closing)
	}
	if n.HasBlock {
		b.WriteString(" {")
		b.WriteString(dump(n.Block))
		b.WriteString("}")
	}
}

func nested(levels int, inner string) string {
	return strings.Repeat("if true {", levels) + inner + strings.Repeat("}", levels)
}

var parseOK = []struct {
	name string
	src  string
	want string // dump of the script; "-" skips the comparison
}{
	{"empty", "", ""},
	{"comments only", "# hi\n/* x */", ""},
	{"string list", `require ["fileinto","envelope"];`,
		`require@1:1 list["fileinto" "envelope"]`},
	{"test-list and nested single test",
		`if anyof (not exists "X", header :is "a" "b") { stop; }`,
		`if@1:1 <anyof@1:4 (not@1:11 <exists@1:15 str["X"]>, header@1:27 tag(:is) str["a"] str["b"])> {stop@1:49}`},
	{
		"if elsif else",
		`if size :over 1M { discard; } elsif true { keep; } else { fileinto :copy "x"; }`,
		`if@1:1 <size@1:4 tag(:over) num(1M)> {discard@1:20} ` +
			`elsif@1:31 <true@1:37> {keep@1:44} else@1:52 {fileinto@1:59 tag(:copy) str["x"]}`,
	},
	{"trailing test on a plain command", `keep redirect "x";`,
		`keep@1:1 <redirect@1:6 str["x"]>`},
	{"block on a plain command", `foreverypart { break; }`,
		`foreverypart@1:1 {break@1:16}`},
	{"keywords are case-insensitive", "IF true {}\nELSE { discard; }",
		`IF@1:1 <true@1:4> {} ELSE@2:1 {discard@2:8}`},
	// Pigeonhole rejects more than 32 block levels; this parser does not.
	{"40 nested blocks", nested(40, "keep;"), "-"},
	// Pigeonhole's deepest accepted shape: 32 blocks, then 32 tests deep.
	{"32 blocks and 32 nested tests", nested(32, "if "+strings.Repeat("not ", 32)+"false {}"), "-"},
	{"exactly MaxDepth levels", nested(MaxDepth, ""), "-"},
}

var parseErr = []struct {
	src  string
	want string
}{
	{"elsif true {}", "1:1: elsif must follow if or elsif"},
	{"stop; else {}", "1:7: else must follow if or elsif"},
	{"if true;", "1:1: if needs a block"},
	{"if (true) {}", "1:1: if needs exactly one test"},
	{"if true {} else true {}", "1:12: else takes no test"},
	{"if anyof() {}", `1:10: expected test name, got ")"`},
	{"keep (", "1:7: expected test name, got end of script"},
	{"keep [];", `1:7: expected string, got "]"`},
	{`keep ["a" "b"];`, `1:11: expected "," or "]", got string`},
	{"x", `1:2: expected ";" or "{", got end of script`},
	{"if true { keep;", "1:16: unexpected end of script inside block"},
	{"keep; }", `1:7: unexpected "}"`},
	{"; keep;", `1:1: expected command name, got ";"`},
	{"keep [x];", `1:7: expected string, got identifier "x"`},
	{"if anyof(true;) {}", `1:14: expected "," or ")", got ";"`},
	// The 101st "if" opens its test at column 100*9+4.
	{nested(MaxDepth+1, ""), "1:904: nesting deeper than 100 levels"},
	// A block with no test before it: its "{" is the 101st level.
	{nested(MaxDepth, "x {}"), "1:903: nesting deeper than 100 levels"},
	// A lexer error is passed on from every place the parser reads a token.
	{`keep;"`, "1:6: unterminated quoted string"},
	{`keep :copy "`, "1:12: unterminated quoted string"},
	{`keep ["`, "1:7: unterminated quoted string"},
	{`keep ["a" "`, "1:11: unterminated quoted string"},
	{`if true "`, "1:9: unterminated quoted string"},
	{`if true {"`, "1:10: unterminated quoted string"},
	{`if true {}"`, "1:11: unterminated quoted string"},
	{`if anyof("`, "1:10: unterminated quoted string"},
	{`if anyof(true "`, "1:15: unterminated quoted string"},
}

func TestParse(t *testing.T) {
	for _, tt := range parseOK {
		t.Run(tt.name, func(t *testing.T) {
			s, err := Parse(tt.src)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if got := dump(s.Commands); tt.want != "-" && got != tt.want {
				t.Errorf("Parse(%q)\n got %s\nwant %s", tt.src, got, tt.want)
			}
		})
	}
	for _, tt := range parseErr {
		s, err := Parse(tt.src)
		if err == nil {
			t.Errorf("Parse(%.40q) = %s, want error %q", tt.src, dump(s.Commands), tt.want)

			continue
		}
		if _, ok := errors.AsType[*Error](err); !ok {
			t.Errorf("Parse(%.40q) error %v is %T, want *Error", tt.src, err, err)
		}
		if err.Error() != tt.want {
			t.Errorf("Parse(%.40q) error = %q, want %q", tt.src, err.Error(), tt.want)
		}
	}
}
