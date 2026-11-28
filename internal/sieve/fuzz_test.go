package sieve

import (
	"errors"
	"testing"
)

// FuzzParse checks that no input makes the hand-written lexer or parser panic
// or hang, and that every rejection carries a usable position.
func FuzzParse(f *testing.F) {
	for _, tt := range lexOK {
		f.Add(tt.src)
	}
	for _, tt := range lexErr {
		f.Add(tt.src)
	}
	for _, tt := range parseOK {
		f.Add(tt.src)
	}
	for _, tt := range parseErr {
		f.Add(tt.src)
	}
	f.Fuzz(func(t *testing.T, src string) {
		_, err := Parse(src)
		if err == nil {
			return
		}
		serr, ok := errors.AsType[*Error](err)
		if !ok {
			t.Fatalf("error %v is %T, want *Error", err, err)
		}
		if serr.Line < 1 || serr.Col < 1 {
			t.Fatalf("error %q has position %d:%d", err, serr.Line, serr.Col)
		}
	})
}
