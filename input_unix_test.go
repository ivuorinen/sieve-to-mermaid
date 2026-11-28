//go:build unix

package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCollectInputsRejectsDevice(t *testing.T) {
	_, _, err := collectInputs([]string{"/dev/null"})
	if err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("err = %v, want not a regular file", err)
	}
}

func TestCollectInputsDanglingSymlink(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "gone.sieve")
	if err := os.Symlink("missing", link); err != nil {
		t.Fatal(err)
	}
	a := filepath.Join(t.TempDir(), "a.sieve")
	writeFile(t, a, "keep;")
	got, warnings, err := collectInputs([]string{dir, a})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(paths(got), []string{a}) {
		t.Errorf("inputs = %q, want %q", paths(got), []string{a})
	}
	// The link's warning, then the one for a directory without scripts.
	if len(warnings) != 2 || !strings.Contains(warnings[0], link) {
		t.Errorf("warnings = %q, want one naming %s and one for %s", warnings, link, dir)
	}
}

// An empty directory with mode 0 is still removed by t.TempDir's cleanup:
// removing it depends on its parent's permissions, not its own.
func TestCollectInputsUnreadableDirectory(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads any directory")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	_, _, err := collectInputs([]string{dir})
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("err = %v, want a permission error", err)
	}
}
