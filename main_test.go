package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

// stampVersion sets version for one test, as GoReleaser's -X flag does.
func stampVersion(t *testing.T, v string) {
	t.Helper()
	old := version
	version = v
	t.Cleanup(func() { version = old })
}

func TestRunUsage(t *testing.T) {
	stampVersion(t, "v1.2.3")
	tests := []struct {
		name string
		args []string
		want int
	}{
		{"no paths", nil, 2},
		{"unknown flag", []string{"-bogus"}, 2},
		{"help", []string{"-h"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(tt.args, &stdout, &stderr); got != tt.want {
				t.Fatalf("exit = %d, want %d; stderr:\n%s", got, tt.want, stderr.String())
			}
			// The flag error, if any, comes first; the usage text follows.
			if want := "sieve-to-mermaid version v1.2.3\n\nusage: sieve-to-mermaid"; !strings.Contains(
				stderr.String(), want) {
				t.Errorf("stderr lacks %q:\n%s", want, stderr.String())
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want empty", stdout.String())
			}
		})
	}
}

func TestRunVersion(t *testing.T) {
	stampVersion(t, "v1.2.3")
	code, stdout, stderr := runCLI(t, "--version")
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stderr:\n%s", code, stderr)
	}
	if want := "sieve-to-mermaid version v1.2.3\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
}

func TestVersionOf(t *testing.T) {
	const fallback = "dev"
	module := func(v string) *debug.BuildInfo { return &debug.BuildInfo{Main: debug.Module{Version: v}} }
	tests := []struct {
		name, stamped string
		bi            *debug.BuildInfo
		want          string
	}{
		{"stamped by GoReleaser", "1.2.3", module("v1.0.0"), "1.2.3"},
		{"go install or a tagged checkout", "", module("v1.0.0"), "v1.0.0"},
		{"untagged source build", "", module("(devel)"), fallback},
		{"no module version", "", module(""), fallback},
		{"no build info", "", nil, fallback},
	}
	for _, tt := range tests {
		if got := versionOf(tt.stamped, tt.bi); got != tt.want {
			t.Errorf("%s: versionOf(%q, ...) = %q, want %q", tt.name, tt.stamped, got, tt.want)
		}
	}
}

func runCLI(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = run(args, &out, &errOut)

	return code, out.String(), errOut.String()
}

// Warnings from collecting inputs are printed even when collecting fails.
func TestRunPrintsWarnings(t *testing.T) {
	empty := t.TempDir()
	code, stdout, stderr := runCLI(t, empty)
	if code != 1 {
		t.Fatalf("exit = %d, want 1; stderr:\n%s", code, stderr)
	}
	want := "warning: no *.sieve files in " + empty + "\nerror: no Sieve files found\n"
	if stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
}

func TestRunPartialFailure(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "good.sieve"), "keep;")
	writeFile(t, filepath.Join(dir, "broken.sieve"), "keep")
	code, stdout, stderr := runCLI(t, dir)
	if code != 1 {
		t.Fatalf("exit = %d, want 1; stderr:\n%s", code, stderr)
	}
	broken := filepath.Join(dir, "broken.sieve")
	if want := broken + ": 1:5: "; !strings.Contains(stderr, want) {
		t.Errorf("stderr lacks %q:\n%s", want, stderr)
	}
	for _, want := range []string{
		"\n## " + escapeMarkdown(broken) + "\n\nParse error: 1:5: expected",
		"\n## " + escapeMarkdown(filepath.Join(dir, "good.sieve")) +
			"\n\n- Destinations: keep INBOX\n\n```mermaid\nflowchart TD\n",
		"\n## Overview\n\n```mermaid\nflowchart LR\n",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
}

func TestRunOutputFile(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "a.sieve")
	writeFile(t, script, "keep;")

	t.Run("refuses to overwrite an input", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "-o", script, dir)
		if code != 1 || !strings.Contains(stderr, "is one of the inputs") {
			t.Fatalf("exit = %d, stderr = %q; want 1 and a refusal", code, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if got, _ := os.ReadFile(filepath.Clean(script)); string(got) != "keep;" {
			t.Errorf("input now holds %q", got)
		}
	})

	t.Run("writes the file", func(t *testing.T) {
		out := filepath.Join(dir, "out.md")
		code, stdout, stderr := runCLI(t, "-o", out, script)
		if code != 0 {
			t.Fatalf("exit = %d; stderr:\n%s", code, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		got, err := os.ReadFile(filepath.Clean(out))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(got), "# Sieve rules\n\nScripts: 1\n") {
			t.Errorf("output starts %q", got[:min(len(got), 40)])
		}
	})
}

func TestRunReplacesOutputFile(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "a.sieve")
	writeFile(t, script, "keep;")
	out := filepath.Join(dir, "old.md")
	writeFile(t, out, "old")
	code, _, stderr := runCLI(t, "-o", out, script)
	if code != 0 {
		t.Fatalf("exit = %d; stderr:\n%s", code, stderr)
	}
	if got, _ := os.ReadFile(filepath.Clean(out)); !strings.HasPrefix(string(got), "# Sieve rules\n") {
		t.Errorf("output file holds %q", got)
	}
}

func TestRunErrors(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "a.sieve")
	writeFile(t, script, "keep;")
	missing := filepath.Join(dir, "nope.sieve")
	unwritable := filepath.Join(dir, "no-such-dir", "out.md")
	underFile := filepath.Join(script, "out.md")
	tests := []struct {
		name string
		args []string
		want string // in stderr
	}{
		{"missing input", []string{missing}, "error: stat " + missing},
		// Only "does not exist" lets the output check pass; os.WriteFile
		// then reports the missing directory.
		{"unwritable output", []string{"-o", unwritable, script}, "error: open " + unwritable},
		{"output path under a file", []string{"-o", underFile, script}, "error: stat " + underFile},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(t, tt.args...)
			if code != 1 || !strings.Contains(stderr, tt.want) {
				t.Fatalf("exit = %d, stderr = %q; want 1 and %q", code, stderr, tt.want)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
		})
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("broken pipe") }

func TestRunStdoutWriteError(t *testing.T) {
	script := filepath.Join(t.TempDir(), "a.sieve")
	writeFile(t, script, "keep;")
	for _, args := range [][]string{{script}, {"-version"}} {
		var stderr bytes.Buffer
		if code := run(args, failingWriter{}, &stderr); code != 1 {
			t.Fatalf("%q: exit = %d, want 1; stderr:\n%s", args, code, stderr.String())
		}
		if want := "error: writing output: broken pipe"; !strings.Contains(stderr.String(), want) {
			t.Errorf("%q: stderr lacks %q:\n%s", args, want, stderr.String())
		}
	}
}

// A file can vanish between collectInputs and renderScript.
func TestRenderScriptReadError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gone.sieve")
	if r := renderScript(path); !errors.Is(r.err, fs.ErrNotExist) {
		t.Errorf("err = %v, want fs.ErrNotExist", r.err)
	}
}

func TestRunEscapesFileNames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x`#*.sieve")
	writeFile(t, path, "keep;")
	code, stdout, stderr := runCLI(t, path)
	if code != 0 {
		t.Fatalf("exit = %d; stderr:\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "\n## "+escapeMarkdown(path)+"\n") {
		t.Errorf("heading not escaped:\n%s", stdout)
	}
	if strings.Contains(stdout, "x`#*") {
		t.Errorf("raw file name leaked:\n%s", stdout)
	}
}

func TestRunWarnsPastMermaidLimits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.sieve")
	writeFile(t, path, strings.Repeat("addflag \"x\";\n", mermaidMaxEdges))
	code, _, stderr := runCLI(t, path)
	if code != 0 {
		t.Fatalf("exit = %d; stderr:\n%s", code, stderr)
	}
	if !strings.Contains(stderr, "warning: "+path+": diagram has 501 edges") {
		t.Errorf("no limit warning:\n%s", stderr)
	}
}

// CR, NUL and line breaks are legal inside Sieve strings; none may reach the
// output, where they would split a Mermaid statement or a Markdown line.
func TestRunStripsControlBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "control.sieve")
	writeFile(t, path, "if header :is \"X\" \"cr\rnul\x00lf\nend\" {\n  fileinto \"a\rb\";\n}\n")
	code, stdout, stderr := runCLI(t, path)
	if code != 0 {
		t.Fatalf("exit = %d; stderr:\n%s", code, stderr)
	}
	if strings.ContainsAny(stdout, "\r\x00") {
		t.Errorf("output holds CR or NUL: %q", stdout)
	}
	for _, want := range []string{
		`{"header :is #quot;X#quot; #quot;cr nul lf end#quot;"}`,
		`d0[("a b")]`,
		`- Destinations: fileinto a b, implicit keep INBOX`,
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("output lacks %q:\n%s", want, stdout)
		}
	}
}
