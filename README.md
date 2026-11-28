# sieve-to-mermaid

Turns Sieve mail filtering scripts (RFC 5228) into one Markdown document of
Mermaid flowcharts, so you can see which tests lead to which actions and
where mail ends up.

The module has no dependencies outside the Go standard library.

## Install

From a checkout, with Go 1.27.4 or newer:

```sh
go build -o sieve-to-mermaid .
```

## Usage

```text
sieve-to-mermaid [-o FILE] PATH...
sieve-to-mermaid -version
```

- `PATH` is a Sieve file (any extension), or a directory whose `*.sieve`
  regular files are read: non-recursive, sorted by name.
- `-o FILE` writes the Markdown to `FILE` instead of stdout. The tool
  refuses to write over one of its inputs.
- `-version` (or `--version`) prints the version and exits. Run without
  arguments, the tool prints the version above the usage text.

Examples, from a checkout:

```sh
./sieve-to-mermaid -o rules.md testdata/basic.sieve
./sieve-to-mermaid testdata > rules.md
```

The second command exits 1, because `testdata/broken.sieve` has a syntax
error; the document is still written, with an error section for that file.

| Exit | Meaning                                                      |
| ---- | ------------------------------------------------------------ |
| 0    | success; also `-version` and `-h`                            |
| 1    | a path is missing, unreadable or fails to parse; no Sieve    |
|      | files found; `-o` names an input; writing the output failed  |
| 2    | usage error: no `PATH`, or an unknown flag                   |

Warnings and errors go to stderr, naming the file and, for syntax errors,
the `line:col` (1-based line, byte column).

## Output

The document has:

1. an **Overview** flowchart: every script that parsed, linked to each
   place it can send mail (mailboxes, addresses, programs, discard, reject,
   vacation replies, included scripts, and `INBOX` for keep);
2. one section per script, in input order, with its `Requires:` and
   `Destinations:` as a text summary and a top-down flowchart of its
   control flow.

[`testdata/golden.md`](testdata/golden.md) is a full example. Output depends
only on the input, so regenerating it gives a clean diff.

In the per-script flowcharts:

- `if` and `elsif` are decisions with `yes` and `no` edges; `else` hangs off
  the last `no`.
- Commands are boxes, drawn as written. Strings are cut to 40 characters and
  string lists to 3 items.
- A command with a block, such as `foreverypart`, loops through its block
  (`each`) or skips it (`done`).
- `stop` jumps to the end.
- There is one end node. Its label says whether the implicit keep (RFC 5228
  §2.10.2) files the message into `INBOX`: always, never, or unless `keep`,
  `fileinto`, `redirect`, `pipe`, `discard` or `reject` ran on the way.
  `:copy` stops an action from cancelling the implicit keep.

### Approximations

The diagrams are a static reading of the script, not an evaluation:

- variables (`${name}`) and encoded characters are shown as written;
- `include` targets are listed as destinations, not followed;
- actions from extensions not listed above are assumed not to cancel the
  implicit keep;
- `break` is drawn as a plain action.

### Mermaid limits

Mermaid renderers refuse diagrams over 500 edges or 50,000 characters by
default. The tool warns on stderr when a diagram passes either limit; it does
not split diagrams.

### Privacy

The output repeats addresses, mailbox names and match strings from your
scripts. Review it before publishing it.

## Parser

The parser checks syntax only. It accepts any command, test or extension
name, and does not check `require` or argument shapes, so it draws scripts
written for any server. Dovecot Pigeonhole 2.4.5 is the reference: every
script in Pigeonhole's test corpus that Dovecot compiles parses here.

It rejects only:

- text that breaks the RFC 5228 §8 grammar, including an unterminated
  `/* */` comment;
- `elsif` or `else` that does not follow `if` or `elsif`, an `if` or
  `elsif` without exactly one test (not a test list) and a block, and an
  `else` with a test (RFC 5228 §3.1);
- a UTF-8 byte-order mark at the start, as Dovecot does;
- blocks and tests nested more than 100 levels deep in total.

### Deviations

It is more tolerant than Dovecot, because a diagram needs no validation:

- no 32-level block and test nesting limits, no 1 MiB script limit, and no
  identifier length or argument count limits;
- numbers of any size, shown as written;
- CR and NUL bytes inside strings and comments are content;
- a test after any command parses (`keep redirect "x";`); Dovecot rejects it
  when validating.

Compared with the `github.com/hilli/sieve-go` parser, it also accepts a test
after commands and tests other than `if`/`elsif` and the combinators, and it
rejects misplaced `elsif`/`else`, unterminated `/*` comments (RFC 5228 §8.1;
Pigeonhole rejects them too) and nesting past 100.

## Development

```sh
go test ./...
go test -run '^$' -fuzz FuzzParse -fuzztime 60s ./internal/sieve
scripts/conformance.sh
```

`scripts/conformance.sh [PIGEONHOLE_DIR]` checks the parser against
Pigeonhole's test corpus: 228 files must parse and 3 grammar errors must be
rejected at known positions. Without an argument it shallow-clones
Pigeonhole 2.4.5 into a temporary directory.

After changing the output, regenerate and check the example:

```sh
go test -run TestGolden -update .
npx -y @zabaca/mermaid-validate testdata/golden.md
```

The technical reference in [docs/reference](docs/README.md) is generated
from the Go doc comments. After changing them, regenerate it:

```sh
mise run docs
```
