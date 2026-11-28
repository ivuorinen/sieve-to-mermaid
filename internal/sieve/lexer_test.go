package sieve

import (
	"reflect"
	"strings"
	"testing"
)

func lexAll(src string) ([]token, error) {
	l := newLexer(src)
	var toks []token
	for {
		t, err := l.next()
		if err != nil {
			return nil, err
		}
		if t.kind == tokEOF {
			return toks, nil
		}
		toks = append(toks, t)
	}
}

// keepAt is the identifier "keep" at line:col.
func keepAt(line, col int) token { return token{tokIdent, "keep", line, col} }

const unterminatedText = "1:1: unterminated multi-line string"

var lexOK = []struct {
	name string
	src  string
	want []token
}{
	{"command", "keep;", []token{
		keepAt(1, 1), {tokSemicolon, ";", 1, 5},
	}},
	{"white space incl. lone CR", " \t\r\nkeep", []token{
		keepAt(2, 1),
	}},
	{"hash comments, last one at EOF", "# c\nkeep # trailing", []token{
		keepAt(2, 1),
	}},
	{"bracket comment with star", "/* a * b */keep", []token{
		keepAt(1, 12),
	}},
	{"multi-line bracket comment", "/* x\n*/ :copy", []token{
		{tokTag, ":copy", 2, 4},
	}},
	{"identifiers of any length", "_a1 " + strings.Repeat("x", 40), []token{
		{tokIdent, "_a1", 1, 1}, {tokIdent, strings.Repeat("x", 40), 1, 5},
	}},
	{"numbers as written", "100k 1M 7 " + strings.Repeat("1234567890", 5), []token{
		{tokNumber, "100k", 1, 1}, {tokNumber, "1M", 1, 6}, {tokNumber, "7", 1, 9},
		{tokNumber, strings.Repeat("1234567890", 5), 1, 11},
	}},
	{"escapes", `"a\\b\"c\q"`, []token{
		{tokString, `a\b"cq`, 1, 1},
	}},
	{"CR and NUL are string content", "\"a\rb\x00c\"", []token{
		{tokString, "a\rb\x00c", 1, 1},
	}},
	{"quoted string spans lines", "\"x\ny\" keep", []token{
		{tokString, "x\ny", 1, 1}, keepAt(2, 4),
	}},
	{"multi-line with comment, CRLF and dot-stuffing",
		"text: # c\r\nline1\r\n..x\r\n.x\r\n.\r\nkeep", []token{
			{tokString, "line1\n.x\n.x\n", 1, 1}, keepAt(6, 1),
		}},
	{"multi-line with CRLF straight after text:", "text:\r\nx\r\n.\r\nkeep", []token{
		{tokString, "x\n", 1, 1}, keepAt(4, 1),
	}},
	{"empty multi-line, keyword case", "TEXT:\n.\n", []token{
		{tokString, "", 1, 1},
	}},
	// Multibyte text must advance by bytes, or the rest of the line is re-read.
	{"multi-line with multibyte text", "text:\nGrüße, äö\n.\nkeep", []token{
		{tokString, "Grüße, äö\n", 1, 1}, keepAt(4, 1),
	}},
	{"multi-line terminator at EOF", "text:\nlast\n.", []token{
		{tokString, "last\n", 1, 1},
	}},
	{"specials", "; , [ ] ( ) { }", []token{
		{tokSemicolon, ";", 1, 1}, {tokComma, ",", 1, 3}, {tokLBracket, "[", 1, 5},
		{tokRBracket, "]", 1, 7}, {tokLParen, "(", 1, 9}, {tokRParen, ")", 1, 11},
		{tokLBrace, "{", 1, 13}, {tokRBrace, "}", 1, 15},
	}},
	{"trailing CR", "keep;\r", []token{
		keepAt(1, 1), {tokSemicolon, ";", 1, 5},
	}},
}

var lexErr = []struct {
	src  string
	want string
}{
	{`"abc`, "1:1: unterminated quoted string"},
	{`"abc\`, "1:1: unterminated quoted string"},
	{"keep /* x", "1:6: unterminated bracket comment"},
	{"text:\nabc\n", unterminatedText},
	{"text:\nabc", unterminatedText},
	{"text:", unterminatedText},
	{"text: # only a comment", unterminatedText},
	{"text: x\n.\n", `1:7: unexpected character 'x' after "text:"`},
	{": x", `1:1: expected identifier after ":"`},
	{"@", "1:1: unexpected character '@'"},
	{"/", "1:1: unexpected character '/'"},
	{"keep\x00;", `1:5: unexpected character '\x00'`},
	{"\ufeffkeep;", `1:1: unexpected character '\ufeff'`},
}

func TestLex(t *testing.T) {
	for _, tt := range lexOK {
		t.Run(tt.name, func(t *testing.T) {
			got, err := lexAll(tt.src)
			if err != nil {
				t.Fatalf("lex(%q): %v", tt.src, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("lex(%q)\n got %+v\nwant %+v", tt.src, got, tt.want)
			}
		})
	}
	for _, tt := range lexErr {
		_, err := lexAll(tt.src)
		if err == nil || err.Error() != tt.want {
			t.Errorf("lex(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
}
