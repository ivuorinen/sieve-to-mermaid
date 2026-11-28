package main

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func paths(inputs []input) []string {
	out := make([]string, len(inputs))
	for i, in := range inputs {
		out[i] = in.path
	}

	return out
}

// inputTree builds a directory for collectInputs to read and returns its
// path. b.txt has the wrong extension, sub is not descended into, d.sieve is
// a directory, and l.sieve, where symlinks work, is the same file as a.sieve.
func inputTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.sieve"), "keep;")
	writeFile(t, filepath.Join(root, "b.txt"), "keep;")
	writeFile(t, filepath.Join(root, "sub", "c.sieve"), "keep;")
	writeFile(t, filepath.Join(root, "[x]", "e.sieve"), "keep;")
	if err := os.Mkdir(filepath.Join(root, "d.sieve"), 0o750); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Symlink("a.sieve", filepath.Join(root, "l.sieve")); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

func TestCollectInputs(t *testing.T) {
	root := inputTree(t)
	a := filepath.Join(root, "a.sieve")
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"directory", []string{root}, []string{a}},
		{
			"glob metacharacter in directory name",
			[]string{filepath.Join(root, "[x]")},
			[]string{filepath.Join(root, "[x]", "e.sieve")},
		},
		{"file argument overlapping a directory", []string{root, a}, []string{a}},
		{
			"file argument with any extension",
			[]string{filepath.Join(root, "b.txt"), a},
			[]string{filepath.Join(root, "b.txt"), a},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, warnings, err := collectInputs(tt.args)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(paths(got), tt.want) {
				t.Errorf("inputs = %q, want %q", paths(got), tt.want)
			}
			if len(warnings) != 0 {
				t.Errorf("warnings = %q, want none", warnings)
			}
		})
	}
}

func TestCollectInputsEmptyDirectory(t *testing.T) {
	empty := t.TempDir()
	a := filepath.Join(t.TempDir(), "a.sieve")
	writeFile(t, a, "keep;")
	got, warnings, err := collectInputs([]string{empty, a})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(paths(got), []string{a}) {
		t.Errorf("inputs = %q, want %q", paths(got), []string{a})
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], empty) {
		t.Errorf("warnings = %q, want one naming %s", warnings, empty)
	}
}

func TestCollectInputsErrors(t *testing.T) {
	empty := t.TempDir()
	missing := filepath.Join(empty, "nope.sieve")
	tests := []struct {
		name string
		args []string
		want string // in the error
	}{
		{"missing path", []string{missing}, missing},
		{"nothing found", []string{empty}, "no Sieve files found"},
	}
	for _, tt := range tests {
		_, _, err := collectInputs(tt.args)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want one containing %q", tt.name, err, tt.want)
		}
	}
}
