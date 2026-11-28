package main

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ivuorinen/sieve-to-mermaid/internal/sieve"
)

func mustFlow(t *testing.T, src string) flow {
	t.Helper()
	s, err := sieve.Parse(src)
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}

	return buildFlow("t.sieve", s)
}

func endNode(label string) string { return `(["` + label + `"])` }

func TestBuildFlow(t *testing.T) {
	tests := []struct {
		name string
		src  string
		end  string
		want []string // lines that must appear
	}{
		{"discard", `discard;`, endCancelled, nil},
		{"conditional fileinto", `if true { fileinto "x"; }`, endMixed, nil},
		{"fileinto :copy keeps", `fileinto :copy "x";`, endKept, nil},
		{"pipe cancels", `pipe "prog";`, endCancelled, nil},
		{"pipe :copy keeps", `pipe :copy "prog";`, endKept, nil},
		{"stop goes to the end", `stop;`, endKept, []string{"  n0 --> n1", "  n1 --> n2"}},
		// The fileinto is drawn but has no edges, and no path through it reaches the end.
		{"commands after stop are unreachable", `stop; fileinto "x";`, endKept, []string{"  n1 --> n3"}},
		// Like an unreachable if, an unreachable loop still shows its body.
		{
			"blocks after stop are drawn unconnected", `stop; foreverypart { discard; }`, endKept,
			[]string{`  n3["discard"]`, "  n1 --> n4"},
		},
		{"empty script", ``, endKept, []string{"  n0 --> n1"}},
		{
			// The empty if block passes its "yes" path through uncancelled.
			name: "elsif chain",
			src:  `if false {} elsif true { keep; } else { discard; }`,
			end:  endMixed,
			want: []string{`  n1 -->|"no"| n2`, `  n2 -->|"no"| n4`, `  n1 -->|"yes"| n5`},
		},
		{
			name: "foreverypart loops zero or more times",
			src:  `foreverypart { discard; }`,
			end:  endMixed,
			want: []string{`  n1 -->|"each"| n2`, `  n1 -->|"done"| n3`, `  n2 --> n3`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := mustFlow(t, tt.src)
			lines := strings.Split(f.text, "\n")
			var ends []string
			for _, l := range lines {
				if strings.Contains(l, `(["end`) {
					ends = append(ends, l)
				}
			}
			if len(ends) != 1 || !strings.HasSuffix(ends[0], endNode(tt.end)) {
				t.Errorf("end nodes = %q, want one %s\n%s", ends, endNode(tt.end), f.text)
			}
			for _, w := range tt.want {
				if !slices.Contains(lines, w) {
					t.Errorf("missing line %q in\n%s", w, f.text)
				}
			}
		})
	}
}

// A path that filed the message and one that did not merge into one node;
// it must not look like a branch to two different ends.
func TestBuildFlowMergedKeepStates(t *testing.T) {
	got := mustFlow(t, `if true { fileinto "x"; } addflag "y";`).text
	want := `flowchart TD
  n0(["t.sieve"])
  n1{"true"}
  n0 --> n1
  n2["fileinto #quot;x#quot;"]
  n1 -->|"yes"| n2
  n3["addflag #quot;y#quot;"]
  n2 --> n3
  n1 -->|"no"| n3
  n4(["` + endMixed + `"])
  n3 --> n4
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestBuildFlowCaseInsensitive(t *testing.T) {
	upper := mustFlow(t, `IF true { FILEINTO "x"; }`).text
	lower := mustFlow(t, `if true { fileinto "x"; }`).text
	if !strings.EqualFold(upper, lower) {
		t.Errorf("upper-case script differs:\n%s\nlower-case:\n%s", upper, lower)
	}
}

func TestBuildFlowSummary(t *testing.T) {
	f := mustFlow(t, `require ["fileinto", "envelope"]; require "fileinto";
fileinto "A"; redirect :copy "b@example.com"; fileinto "A"; vacation "away";`)
	if want := []string{"fileinto", "envelope"}; !reflect.DeepEqual(f.requires, want) {
		t.Errorf("requires = %q, want %q", f.requires, want)
	}
	want := []destination{
		{action: "fileinto", kind: "mailbox", target: "A"},
		{action: "redirect", kind: "address", target: "b@example.com"},
		{action: "vacation", kind: "vacation"},
	}
	if !reflect.DeepEqual(f.destinations, want) {
		t.Errorf("destinations = %+v, want %+v", f.destinations, want)
	}
}

func TestBuildFlowDestinations(t *testing.T) {
	const reject = "reject"
	keep := destination{action: "implicit keep", kind: "mailbox", target: "INBOX"}
	tests := []struct {
		name string
		src  string
		want []destination
	}{
		{"include", `include "common";`, []destination{
			{action: "include", kind: "script", target: "common"}, keep,
		}},
		{"reject and ereject", `reject "no"; ereject "no";`, []destination{
			{action: reject, kind: reject},
			{action: "ereject", kind: reject},
		}},
		// Nothing to draw without a mailbox, but the implicit keep is still off.
		{"fileinto without a mailbox", `fileinto :create;`, nil},
		{"unreachable fileinto", `stop; fileinto "x";`, []destination{keep}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mustFlow(t, tt.src).destinations; !reflect.DeepEqual(got, tt.want) {
				t.Errorf("destinations = %+v, want %+v", got, tt.want)
			}
		})
	}
}
