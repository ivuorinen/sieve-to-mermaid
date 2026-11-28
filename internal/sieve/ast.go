package sieve

import "fmt"

// MaxDepth bounds how deeply blocks and tests may nest, counted together.
// Pigeonhole allows 32 block levels plus 32 test levels, so a script it
// accepts never comes near this; the cap exists to bound recursion.
const MaxDepth = 100

// Script is a parsed Sieve script.
type Script struct {
	Commands []*Node // top-level commands in source order
}

// Node is a command or a test. Tests never carry a block.
type Node struct {
	Name     string  // as written; compare with strings.EqualFold
	Line     int     // 1-based line of the name
	Col      int     // 1-based byte column of the name
	Args     []Arg   // source order
	Tests    []*Node // a trailing test (one element) or a test-list
	TestList bool    // Tests came from "( ... )"
	Block    []*Node // commands between "{" and "}"
	HasBlock bool    // the command has a block, possibly empty
}

// ArgKind identifies the kind of an Arg.
type ArgKind int

// Argument kinds.
const (
	ArgTag ArgKind = iota
	ArgString
	ArgStringList
	ArgNumber
)

// Arg is a tagged or positional argument.
type Arg struct {
	Kind    ArgKind
	Text    string   // ArgTag: ":copy"; ArgNumber: "100K"; as written
	Strings []string // ArgString: one value; ArgStringList: one or more
}

// Error is a syntax error at a 1-based line and byte column.
type Error struct {
	Line int
	Col  int
	Msg  string
}

// Error returns the error as "line:col: message".
func (e *Error) Error() string {
	return fmt.Sprintf("%d:%d: %s", e.Line, e.Col, e.Msg)
}
