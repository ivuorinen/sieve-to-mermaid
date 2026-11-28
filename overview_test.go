package main

import (
	"errors"
	"testing"
)

func TestBuildOverview(t *testing.T) {
	results := []scriptResult{
		{path: "a.sieve", flow: mustFlow(t, `fileinto "Archive";`)},
		{path: "broken.sieve", err: errors.New("parse error")},
		{path: "b.sieve", flow: mustFlow(t,
			`if true { fileinto "Archive"; } redirect :copy "x@example.com"; pipe :copy "prog";`)},
		{path: "c.sieve", flow: mustFlow(t, `discard; include "common";`)},
	}
	got, edges := buildOverview(results)
	// Archive is shared by a and b; only b can fall through to the
	// implicit keep; c never keeps; the broken script is left out.
	want := `flowchart LR
  s0(["a.sieve"])
  d0[("Archive")]
  s0 -->|"fileinto"| d0
  s2(["b.sieve"])
  s2 -->|"fileinto"| d0
  d1>"x@example.com"]
  s2 -->|"redirect"| d1
  d2[["pipe prog"]]
  s2 -->|"pipe"| d2
  d3[("INBOX")]
  s2 -->|"implicit keep"| d3
  s3(["c.sieve"])
  d4(["discard"])
  s3 -->|"discard"| d4
  d5[["include #quot;common#quot;"]]
  s3 -->|"include"| d5
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if edges != 7 {
		t.Errorf("edges = %d, want 7", edges)
	}
}

func TestBuildOverviewNothingParsed(t *testing.T) {
	got, _ := buildOverview([]scriptResult{{path: "x.sieve", err: errors.New("bad")}})
	if got != "" {
		t.Errorf("got %q, want empty", got)
	}
}
