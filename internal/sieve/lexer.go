package sieve

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// tokenKind identifies the kind of a token.
type tokenKind int

// Token kinds. The zero value, tokEOF, marks the end of input.
const (
	tokEOF tokenKind = iota
	tokIdent
	tokTag
	tokNumber
	tokString // quoted or multi-line; text holds the decoded value
	tokSemicolon
	tokComma
	tokLBracket
	tokRBracket
	tokLParen
	tokRParen
	tokLBrace
	tokRBrace
)

// specials maps each single-character token to its kind.
var specials = map[byte]tokenKind{
	';': tokSemicolon,
	',': tokComma,
	'[': tokLBracket,
	']': tokRBracket,
	'(': tokLParen,
	')': tokRParen,
	'{': tokLBrace,
	'}': tokRBrace,
}

// token is one lexical token and where it starts.
type token struct {
	kind tokenKind
	text string // as written, except tokString: the decoded value
	line int    // 1-based line of the first byte
	col  int    // 1-based byte column of the first byte
}

// lexer splits a script into tokens (RFC 5228 §8.1). Inside strings and
// comments every byte is content: no line-ending or NUL rules are enforced,
// because they would reject scripts without changing what is drawn.
type lexer struct {
	src  string
	pos  int // byte offset of the next unread byte
	line int // 1-based line of src[pos]
	col  int // 1-based byte column of src[pos]
}

// newLexer returns a lexer at the start of src.
func newLexer(src string) *lexer {
	return &lexer{src: src, line: 1, col: 1}
}

// eof reports whether every byte of the source has been read.
func (l *lexer) eof() bool { return l.pos >= len(l.src) }

// peek returns the byte at offset off from the current position, or 0.
func (l *lexer) peek(off int) byte {
	if l.pos+off >= len(l.src) {
		return 0
	}

	return l.src[l.pos+off]
}

// advance consumes one byte, keeping line and column current.
func (l *lexer) advance() {
	if l.src[l.pos] == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	l.pos++
}

// errorf returns an *Error at line:col.
func (l *lexer) errorf(line, col int, format string, args ...any) *Error {
	return &Error{Line: line, Col: col, Msg: fmt.Sprintf(format, args...)}
}

// unexpected reports the character at the current position.
func (l *lexer) unexpected(context string) *Error {
	r, _ := utf8.DecodeRuneInString(l.src[l.pos:])

	return l.errorf(l.line, l.col, "unexpected character %q%s", r, context)
}

// next returns the next token, or tokEOF at the end of input.
func (l *lexer) next() (token, error) {
	if err := l.skipSpace(); err != nil {
		return token{}, err
	}
	line, col := l.line, l.col
	kind, text, err := l.scan(line, col)
	if err != nil {
		return token{}, err
	}

	return token{kind: kind, text: text, line: line, col: col}, nil
}

// scan reads the token that starts at the current position, line:col. On an
// error the kind and text mean nothing.
func (l *lexer) scan(line, col int) (tokenKind, string, error) {
	if l.eof() {
		return tokEOF, "", nil
	}
	c := l.src[l.pos]
	switch {
	case isIdentStart(c):
		return l.word(line, col)
	case c == ':':
		l.advance()
		if !isIdentStart(l.peek(0)) {
			return 0, "", l.errorf(line, col, `expected identifier after ":"`)
		}

		return tokTag, ":" + l.identifier(), nil
	case isDigit(c):
		return tokNumber, l.number(), nil
	case c == '"':
		s, err := l.quoted(line, col)

		return tokString, s, err
	}
	if kind, ok := specials[c]; ok {
		l.advance()

		return kind, string(c), nil
	}

	return 0, "", l.unexpected("")
}

// word reads an identifier, or a multi-line string when the identifier is
// "text" and a ":" follows it.
func (l *lexer) word(line, col int) (tokenKind, string, error) {
	w := l.identifier()
	if !strings.EqualFold(w, "text") || l.peek(0) != ':' {
		return tokIdent, w, nil
	}
	l.advance()
	s, err := l.multiline(line, col)

	return tokString, s, err
}

// number reads digits and an optional K, M or G quantifier, as written.
func (l *lexer) number() string {
	start := l.pos
	for isDigit(l.peek(0)) {
		l.advance()
	}
	if strings.IndexByte("kKmMgG", l.peek(0)) >= 0 {
		l.advance()
	}

	return l.src[start:l.pos]
}

// skipSpace consumes white space and comments.
func (l *lexer) skipSpace() error {
	for !l.eof() {
		switch c := l.src[l.pos]; {
		case isSpace(c):
			l.advance()
		case c == '#':
			l.skipLine()
		case c == '/' && l.peek(1) == '*':
			if err := l.bracketComment(); err != nil {
				return err
			}
		default:
			return nil
		}
	}

	return nil
}

// skipLine consumes the rest of the line, up to but not including its LF.
func (l *lexer) skipLine() {
	for !l.eof() && l.src[l.pos] != '\n' {
		l.advance()
	}
}

// bracketComment consumes the "/* ... */" comment at the current position.
func (l *lexer) bracketComment() error {
	line, col := l.line, l.col
	l.advance()
	l.advance()
	for l.peek(0) != '*' || l.peek(1) != '/' {
		if l.eof() {
			return l.errorf(line, col, "unterminated bracket comment")
		}
		l.advance()
	}
	l.advance()
	l.advance()

	return nil
}

// identifier reads an identifier: a letter or underscore, then letters,
// digits and underscores.
func (l *lexer) identifier() string {
	start := l.pos
	for !l.eof() && (isIdentStart(l.src[l.pos]) || isDigit(l.src[l.pos])) {
		l.advance()
	}

	return l.src[start:l.pos]
}

// quoted reads a quoted string starting at the opening quote. A backslash
// takes the next byte literally, which covers \\, \" and RFC 5228 §2.4.2's
// rule that an undefined escape stands for the escaped character.
func (l *lexer) quoted(line, col int) (string, error) {
	l.advance() // opening quote
	var b strings.Builder
	for !l.eof() {
		switch c := l.src[l.pos]; c {
		case '"':
			l.advance()

			return b.String(), nil
		case '\\':
			l.advance()
			if l.eof() {
				return "", l.errorf(line, col, "unterminated quoted string")
			}
			b.WriteByte(l.src[l.pos])
			l.advance()
		default:
			b.WriteByte(c)
			l.advance()
		}
	}

	return "", l.errorf(line, col, "unterminated quoted string")
}

// multiline reads a "text:" string; "text:" itself is already consumed. The
// value is the lines up to a line holding only ".", each ending in LF, with
// one leading dot removed from dot-stuffed lines. A CR before an LF is
// dropped, so CRLF and LF scripts give the same value.
func (l *lexer) multiline(line, col int) (string, error) {
	if err := l.multilineStart(line, col); err != nil {
		return "", err
	}
	var b strings.Builder
	for !l.eof() {
		text := l.readLine()
		if text == "." {
			return b.String(), nil
		}
		if strings.HasPrefix(text, "..") {
			text = text[1:]
		}
		b.WriteString(text)
		b.WriteByte('\n')
	}

	return "", l.errorf(line, col, "unterminated multi-line string")
}

// multilineStart consumes the rest of the "text:" line: blanks, an optional
// hash comment, then CRLF or LF.
func (l *lexer) multilineStart(line, col int) error {
	for l.peek(0) == ' ' || l.peek(0) == '\t' {
		l.advance()
	}
	switch {
	case l.peek(0) == '#':
		l.skipLine()
	case l.peek(0) == '\r' && l.peek(1) == '\n':
		l.advance()
	case !l.eof() && l.peek(0) != '\n':
		return l.unexpected(` after "text:"`)
	}
	if l.eof() {
		return l.errorf(line, col, "unterminated multi-line string")
	}
	l.advance() // the LF ending the "text:" line

	return nil
}

// readLine consumes the rest of the line, its LF included, and returns it
// without the LF or CRLF.
func (l *lexer) readLine() string {
	raw := l.src[l.pos:]
	if end := strings.IndexByte(raw, '\n'); end >= 0 {
		raw = raw[:end+1]
	}
	for range len(raw) {
		l.advance()
	}

	return strings.TrimSuffix(strings.TrimSuffix(raw, "\n"), "\r")
}

// isSpace reports whether c is white space: space, tab, CR or LF.
func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' }

// isIdentStart reports whether c can start an identifier: an ASCII letter or
// an underscore.
func isIdentStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_'
}

// isDigit reports whether c is an ASCII digit.
func isDigit(c byte) bool { return c >= '0' && c <= '9' }
