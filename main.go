package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"runtime/debug"

	"github.com/ivuorinen/sieve-to-mermaid/internal/sieve"
)

// usage is the help text, printed after the version line and before the list
// of flags.
const usage = `usage: sieve-to-mermaid [-o FILE] PATH...
       sieve-to-mermaid -version

Renders Sieve scripts as Mermaid flowcharts in one Markdown document.
PATH is a Sieve file, or a directory whose *.sieve files are read
(non-recursive, sorted by name).

`

// version is stamped by GoReleaser (-ldflags "-X main.version=..."). Builds
// from source leave it empty and fall back to the module version.
var version string

// main runs the command and exits with the status run returns.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main without the process exit, so tests can drive it. It returns the
// exit code: 0 success, 1 runtime error, 2 usage error.
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sieve-to-mermaid", flag.ContinueOnError)
	flags.SetOutput(stderr)
	out := flags.String("o", "", "write the Markdown to `FILE` instead of stdout")
	showVersion := flags.Bool("version", false, "print the version and exit")
	flags.Usage = func() {
		logf(flags.Output(), "%s\n%s", versionLine(), usage)
		flags.PrintDefaults()
	}
	switch err := flags.Parse(args); {
	case errors.Is(err, flag.ErrHelp):
		return 0
	case err != nil:
		return 2
	case *showVersion:
		if err := writeOutput("", []byte(versionLine()), stdout); err != nil {
			logf(stderr, "error: %v\n", err)

			return 1
		}

		return 0
	case flags.NArg() == 0:
		flags.Usage()

		return 2
	}

	return convert(flags.Args(), *out, stdout, stderr)
}

// versionLine is what -version prints and the usage text starts with.
func versionLine() string {
	bi, _ := debug.ReadBuildInfo()

	return "sieve-to-mermaid version " + versionOf(version, bi) + "\n"
}

// versionOf picks the version GoReleaser stamped, else the main module's
// version in bi, which go install module@version and go build in a tagged
// checkout record, else "dev".
func versionOf(stamped string, bi *debug.BuildInfo) string {
	switch {
	case stamped != "":
		return stamped
	case bi != nil && bi.Main.Version != "" && bi.Main.Version != "(devel)":
		return bi.Main.Version
	}

	return "dev"
}

// convert renders the scripts found at paths into one document and writes it
// to the file out, or to stdout when out is "". It returns the exit code.
func convert(paths []string, out string, stdout, stderr io.Writer) int {
	inputs, warnings, err := collectInputs(paths)
	for _, w := range warnings {
		logf(stderr, "warning: %s\n", w)
	}
	if err == nil && out != "" {
		err = checkNotInput(out, inputs)
	}
	if err != nil {
		logf(stderr, "error: %v\n", err)

		return 1
	}

	results, status := renderAll(inputs, stderr)
	overview, edges := buildOverview(results)
	warnLimits(stderr, "overview", overview, edges)
	if err := writeOutput(out, renderDocument(results, overview), stdout); err != nil {
		logf(stderr, "error: %v\n", err)

		return 1
	}

	return status
}

// renderAll renders every input, reporting failures and oversized diagrams to
// stderr. The status is 1 when any input failed, else 0.
func renderAll(inputs []input, stderr io.Writer) ([]scriptResult, int) {
	status := 0
	results := make([]scriptResult, len(inputs))
	for i, in := range inputs {
		r := renderScript(in.path)
		if r.err != nil {
			logf(stderr, "error: %s: %v\n", in.path, r.err)
			status = 1
		} else {
			warnLimits(stderr, in.path, r.flow.text, r.flow.edges)
		}
		results[i] = r
	}

	return results, status
}

// writeOutput writes doc to the file out, or to stdout when out is "".
func writeOutput(out string, doc []byte, stdout io.Writer) error {
	if out != "" {
		// G306: the document is meant to be read and shared, so it gets the
		// usual 0644, less the umask.
		return os.WriteFile(out, doc, 0o644) //nolint:gosec // G306: see above
	}
	if _, err := stdout.Write(doc); err != nil {
		return fmt.Errorf("writing output: %w", err)
	}

	return nil
}

// renderScript reads, parses and draws one script.
func renderScript(path string) scriptResult {
	src, err := os.ReadFile(path) //nolint:gosec // G304: reading the files named on the command line is the job
	if err != nil {
		return scriptResult{path: path, err: err}
	}
	s, err := sieve.Parse(string(src))
	if err != nil {
		return scriptResult{path: path, err: err}
	}

	return scriptResult{path: path, flow: buildFlow(path, s)}
}

// checkNotInput refuses an output path that is one of the inputs, so a typo
// cannot overwrite a Sieve script with Markdown.
func checkNotInput(out string, inputs []input) error {
	info, err := os.Stat(out)
	if errors.Is(err, fs.ErrNotExist) {
		return nil // nothing there yet; os.WriteFile reports any real problem
	}
	if err != nil {
		return err
	}
	for _, in := range inputs {
		if os.SameFile(info, in.info) {
			return fmt.Errorf("-o %s is one of the inputs", out)
		}
	}

	return nil
}

// warnLimits warns when a diagram exceeds Mermaid's default limits, which
// renderers enforce by refusing to draw it.
func warnLimits(w io.Writer, name, text string, edges int) {
	if edges > mermaidMaxEdges || len(text) > mermaidMaxTextSize {
		logf(
			w,
			"warning: %s: diagram has %d edges and %d bytes; Mermaid draws at most %d edges and %d characters by default\n",
			name,
			edges,
			len(text),
			mermaidMaxEdges,
			mermaidMaxTextSize,
		)
	}
}

// logf writes a diagnostic. A failing stderr has nowhere left to report to.
func logf(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}
