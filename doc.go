// Command sieve-to-mermaid renders Sieve mail filtering scripts (RFC 5228) as
// Mermaid flowcharts in one Markdown document, so a reader can see which tests
// lead to which actions and where mail ends up.
//
// Usage:
//
//	sieve-to-mermaid [-o FILE] PATH...
//	sieve-to-mermaid -version
//
// PATH is a Sieve file, or a directory whose *.sieve files are read,
// non-recursively and sorted by name. The document goes to stdout, or to FILE
// with -o. The exit status is 0 on success and 2 for a usage error. It is 1
// when an input is missing or unreadable, no Sieve file is found, a script
// does not parse, -o names an input, or the output cannot be written. A script
// that does not parse still gets its section, holding the error, and the
// other scripts are drawn as usual.
//
// # Pipeline
//
// run parses the flags and passes the paths to convert, which works in four
// steps:
//
//  1. collectInputs turns the arguments into files: a file as given, a
//     directory as its *.sieve files. A file reached twice is kept once.
//  2. renderScript reads each file, parses it with package sieve, and draws
//     its control flow with buildFlow.
//  3. buildOverview draws one diagram of every script that parsed and the
//     destinations it can send mail to.
//  4. renderDocument writes the overview, then one section per script.
//
// # Control flow
//
// buildFlow walks the syntax tree with a flowBuilder. Each command becomes a
// node, and the paths waiting for the next node are kept as exits. An if with
// its elsif and else branches becomes a chain of decisions, a command with a
// block (foreverypart) becomes a loop that may run zero times, and stop sends
// its paths to the single end node. Commands after a stop are drawn without
// edges.
//
// Each exit records whether an action on its path has canceled the implicit
// keep (RFC 5228 §2.10.2): keep, fileinto, redirect, pipe, discard, reject
// and ereject cancel it unless they carry :copy (RFC 3894). The end node's
// label says what the arriving paths share: all kept, all canceled, or mixed.
//
// # Escaping
//
// Every label taken from a script goes through escapeLabel, which turns the
// characters that could end a Mermaid label or start a directive into entity
// codes, and line breaks into spaces. Every Markdown string goes through
// escapeMarkdown. Node IDs are generated, never taken from input.
//
// # Limits
//
// Mermaid's renderers refuse a diagram with more than 500 edges or 50000
// characters by default. warnLimits warns on stderr when a diagram is past
// either limit; the document is still written.
package main
