package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// input is one Sieve file to render. path is both where it is read from and
// how it is shown: as given on the command line, or joined onto the directory
// argument it was found in.
type input struct {
	path string
	info os.FileInfo
}

// collectInputs resolves command-line arguments into the files to render.
// A file argument is taken as is, whatever its extension. A directory
// argument contributes its *.sieve regular files, non-recursively, sorted by
// name. The same file reached twice (a symlink, a repeated or overlapping
// argument) is kept once, at its first occurrence.
func collectInputs(args []string) ([]input, []string, error) {
	var c collector
	for _, arg := range args {
		if err := c.addArg(arg); err != nil {
			return nil, c.warnings, err
		}
	}
	if len(c.inputs) == 0 {
		return nil, c.warnings, errors.New("no Sieve files found")
	}

	return c.inputs, c.warnings, nil
}

// collector gathers the inputs and warnings for collectInputs.
type collector struct {
	inputs   []input
	warnings []string
}

// addArg adds one command-line argument: a file as is, a directory through
// addDir.
func (c *collector) addArg(arg string) error {
	info, err := os.Stat(arg)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return c.addDir(arg)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s: not a regular file", arg)
	}
	c.add(arg, info)

	return nil
}

// addDir adds the *.sieve regular files in dir, warning when there are none.
// It uses os.ReadDir, not filepath.Glob: a directory name containing a glob
// metacharacter such as "[" would be misread as a pattern.
func (c *collector) addDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	found := 0
	for _, e := range entries {
		if filepath.Ext(e.Name()) != ".sieve" {
			continue
		}
		path := filepath.Join(dir, e.Name())
		info, err := os.Stat(path) // follows symlinks
		if err != nil {
			c.warnings = append(c.warnings, fmt.Sprintf("skipping %v", err))

			continue
		}
		if info.Mode().IsRegular() {
			found++
			c.add(path, info)
		}
	}
	if found == 0 {
		c.warnings = append(c.warnings, "no *.sieve files in "+dir)
	}

	return nil
}

// add keeps path unless the file it names is already an input.
func (c *collector) add(path string, info os.FileInfo) {
	for _, in := range c.inputs {
		if os.SameFile(in.info, info) {
			return
		}
	}
	c.inputs = append(c.inputs, input{path: path, info: info})
}
