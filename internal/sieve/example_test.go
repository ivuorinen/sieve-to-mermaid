package sieve_test

import (
	"errors"
	"fmt"

	"github.com/ivuorinen/sieve-to-mermaid/internal/sieve"
)

func ExampleParse() {
	script, err := sieve.Parse(`require "fileinto";
if header :contains "Subject" "invoice" {
    fileinto "Finance";
}`)
	if err != nil {
		fmt.Println(err)

		return
	}
	for _, cmd := range script.Commands {
		fmt.Printf("%s at %d:%d, %d args, %d tests, block of %d\n",
			cmd.Name, cmd.Line, cmd.Col, len(cmd.Args), len(cmd.Tests), len(cmd.Block))
	}
	// Output:
	// require at 1:1, 1 args, 0 tests, block of 0
	// if at 2:1, 0 args, 1 tests, block of 1
}

// A syntax error is an *Error with the position of the token that broke the
// grammar.
func ExampleParse_error() {
	_, err := sieve.Parse("if true {\n    keep\n}")
	if serr, ok := errors.AsType[*sieve.Error](err); ok {
		fmt.Printf("line %d, column %d: %s\n", serr.Line, serr.Col, serr.Msg)
	}
	// Output:
	// line 3, column 1: expected ";" or "{", got "}"
}
