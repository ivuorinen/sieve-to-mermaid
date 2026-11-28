package main

import (
	"flag"
	"os"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/golden.md")

// golden is the expected document for the fixtures in testdata.
const golden = "testdata/golden.md"

// TestGolden renders every fixture in testdata and compares the document
// with testdata/golden.md. Run with -update to accept a deliberate change.
func TestGolden(t *testing.T) {
	code, got, stderr := runCLI(t, "testdata")
	// broken.sieve makes the run fail while still producing the document.
	if code != 1 {
		t.Fatalf("exit = %d, want 1; stderr:\n%s", code, stderr)
	}
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("output differs from %s; rerun with -update if intended\n%s", golden, got)
	}
}
