package sieve

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
)

// Parse parses a Sieve script. A returned error is always an *Error.
func Parse(src string) (*Script, error) {
	p := &parser{lex: newLexer(src)}
	if err := p.advance(); err != nil {
		return nil, err
	}
	cmds, err := p.commands(true)
	if err != nil {
		return nil, err
	}

	return &Script{Commands: cmds}, nil
}

// parser implements the RFC 5228 §8.2 grammar:
//
//	commands    = *command
//	command     = identifier arguments (";" / block)
//	arguments   = *argument [test / test-list]
//	argument    = string-list / number / tag
//	string-list = "[" string *("," string) "]" / string
//	test        = identifier arguments
//	test-list   = "(" test *("," test) ")"
//	block       = "{" commands "}"
//
// As in Pigeonhole's parser, any command may carry a trailing test; whether
// it makes sense is a semantic question this package does not ask.
type parser struct {
	lex   *lexer
	tok   token // current token
	depth int   // open blocks plus tests being parsed
}

// advance reads the next token into p.tok.
func (p *parser) advance() error {
	t, err := p.lex.next()
	if err != nil {
		return err
	}
	p.tok = t

	return nil
}

// errorf returns an *Error at the position of t.
func (p *parser) errorf(t token, format string, args ...any) *Error {
	return &Error{Line: t.line, Col: t.col, Msg: fmt.Sprintf(format, args...)}
}

// enter opens one nesting level, refusing to go past MaxDepth.
func (p *parser) enter(at token) error {
	p.depth++
	if p.depth > MaxDepth {
		return p.errorf(at, "nesting deeper than %d levels", MaxDepth)
	}

	return nil
}

// commands parses commands up to the end of input (top level) or up to, but
// not including, the closing brace of a block.
func (p *parser) commands(top bool) ([]*Node, error) {
	var cmds []*Node
	for p.tok.kind != tokEOF && p.tok.kind != tokRBrace {
		cmd, err := p.command()
		if err != nil {
			return nil, err
		}
		if err := checkControl(cmd, cmds); err != nil {
			return nil, err
		}
		cmds = append(cmds, cmd)
	}
	switch {
	case top && p.tok.kind == tokRBrace:
		return nil, p.errorf(p.tok, `unexpected "}"`)
	case !top && p.tok.kind == tokEOF:
		return nil, p.errorf(p.tok, "unexpected end of script inside block")
	}

	return cmds, nil
}

// command parses one command: its name and arguments, then ";" or a block.
func (p *parser) command() (*Node, error) {
	if p.tok.kind != tokIdent {
		return nil, p.errorf(p.tok, "expected command name, got %s", describe(p.tok))
	}
	n := &Node{Name: p.tok.text, Line: p.tok.line, Col: p.tok.col}
	if err := p.advance(); err != nil {
		return nil, err
	}
	if err := p.arguments(n); err != nil {
		return nil, err
	}
	switch p.tok.kind {
	case tokSemicolon:
		if err := p.advance(); err != nil {
			return nil, err
		}

		return n, nil
	case tokLBrace:
		block, err := p.block()
		if err != nil {
			return nil, err
		}
		n.Block, n.HasBlock = block, true

		return n, nil
	default:
		return nil, p.errorf(p.tok, `expected ";" or "{", got %s`, describe(p.tok))
	}
}

// block parses "{" commands "}", one nesting level.
func (p *parser) block() ([]*Node, error) {
	if err := p.enter(p.tok); err != nil {
		return nil, err
	}
	if err := p.advance(); err != nil {
		return nil, err
	}
	cmds, err := p.commands(false)
	if err != nil {
		return nil, err
	}
	p.depth--
	if err := p.advance(); err != nil { // the closing brace
		return nil, err
	}

	return cmds, nil
}

// arguments parses arguments into n, ending with an optional test or
// test-list. It stops at the first token that cannot continue them.
func (p *parser) arguments(n *Node) error {
	for {
		switch p.tok.kind {
		case tokTag:
			n.Args = append(n.Args, Arg{Kind: ArgTag, Text: p.tok.text})
		case tokNumber:
			n.Args = append(n.Args, Arg{Kind: ArgNumber, Text: p.tok.text})
		case tokString:
			n.Args = append(n.Args, Arg{Kind: ArgString, Strings: []string{p.tok.text}})
		case tokLBracket:
			list, err := p.stringList()
			if err != nil {
				return err
			}
			n.Args = append(n.Args, Arg{Kind: ArgStringList, Strings: list})

			continue // stringList already moved past "]"
		case tokIdent, tokLParen:
			return p.trailingTest(n)
		default:
			return nil
		}
		if err := p.advance(); err != nil {
			return err
		}
	}
}

// trailingTest parses the test or test-list that ends n's arguments.
func (p *parser) trailingTest(n *Node) error {
	if p.tok.kind == tokLParen {
		tests, err := p.testList()
		if err != nil {
			return err
		}
		n.Tests, n.TestList = tests, true

		return nil
	}
	t, err := p.test()
	if err != nil {
		return err
	}
	n.Tests = []*Node{t}

	return nil
}

// stringList parses a string list from its "[" to just past its "]".
func (p *parser) stringList() ([]string, error) {
	var list []string
	for {
		if err := p.advance(); err != nil { // past "[" or ","
			return nil, err
		}
		if p.tok.kind != tokString {
			return nil, p.errorf(p.tok, "expected string, got %s", describe(p.tok))
		}
		list = append(list, p.tok.text)
		if err := p.advance(); err != nil {
			return nil, err
		}
		switch p.tok.kind {
		case tokComma:
		case tokRBracket:
			return list, p.advance()
		default:
			return nil, p.errorf(p.tok, `expected "," or "]", got %s`, describe(p.tok))
		}
	}
}

// test parses one test: its name and arguments, which may end in a nested
// test or test-list. It counts as one nesting level.
func (p *parser) test() (*Node, error) {
	if err := p.enter(p.tok); err != nil {
		return nil, err
	}
	n := &Node{Name: p.tok.text, Line: p.tok.line, Col: p.tok.col}
	if err := p.advance(); err != nil {
		return nil, err
	}
	if err := p.arguments(n); err != nil {
		return nil, err
	}
	p.depth--

	return n, nil
}

// testList parses a test-list from its "(" to just past its ")".
func (p *parser) testList() ([]*Node, error) {
	var tests []*Node
	for {
		if err := p.advance(); err != nil { // past "(" or ","
			return nil, err
		}
		if p.tok.kind != tokIdent {
			return nil, p.errorf(p.tok, "expected test name, got %s", describe(p.tok))
		}
		t, err := p.test()
		if err != nil {
			return nil, err
		}
		tests = append(tests, t)
		switch p.tok.kind {
		case tokComma:
		case tokRParen:
			return tests, p.advance()
		default:
			return nil, p.errorf(p.tok, `expected "," or ")", got %s`, describe(p.tok))
		}
	}
}

// checkControl enforces RFC 5228 §3.1 on n, given the commands before it in
// the same list: elsif and else follow an if or elsif, if and elsif carry one
// test and a block, else carries a block and no test.
func checkControl(n *Node, before []*Node) error {
	var msg string
	switch strings.ToLower(n.Name) {
	case "if":
		msg = controlShape(n, true)
	case "elsif":
		msg = cmp.Or(afterIf(before), controlShape(n, true))
	case "else":
		msg = cmp.Or(afterIf(before), controlShape(n, false))
	}
	if msg == "" {
		return nil
	}

	return &Error{Line: n.Line, Col: n.Col, Msg: n.Name + " " + msg}
}

// afterIf returns why an elsif or else cannot follow the commands before it,
// or "" when the last of them is an if or elsif.
func afterIf(before []*Node) string {
	if len(before) > 0 {
		switch strings.ToLower(before[len(before)-1].Name) {
		case "if", "elsif":
			return ""
		}
	}

	return "must follow if or elsif"
}

// controlShape returns what an if, elsif (test true) or else (test false)
// lacks or has too much of, or "" when it has the right shape.
func controlShape(n *Node, test bool) string {
	switch {
	case !test && len(n.Tests) > 0:
		return "takes no test"
	case test && (len(n.Tests) != 1 || n.TestList):
		return "needs exactly one test"
	case !n.HasBlock:
		return "needs a block"
	}

	return ""
}

// describe names t for an error message: its kind, with its text where that
// helps.
func describe(t token) string {
	switch t.kind {
	case tokEOF:
		return "end of script"
	case tokString:
		return "string"
	case tokIdent:
		return "identifier " + strconv.Quote(t.text)
	case tokTag:
		return "tag " + strconv.Quote(t.text)
	case tokNumber:
		return "number " + t.text
	default:
		return strconv.Quote(t.text)
	}
}
