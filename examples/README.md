# Examples

Sieve scripts and the Markdown documents sieve-to-mermaid renders from them.
Each `NAME.sieve` has its document, `NAME.md`, next to it.

- [Valid scripts](#valid-scripts) render with exit status 0: an overview
  diagram and one control-flow diagram each.
- [Invalid scripts](#invalid-scripts) each hold one syntax error. The tool
  exits 1, prints the error with its line and column, and still writes a
  document, with the error in place of the diagram.

## Valid scripts

| Name | Description | Sieve |
| ---- | ----------- | ----- |
| [case-insensitive-keywords](valid/case-insensitive-keywords.md) | Upper- and mixed-case commands, tests and tags, which Sieve treats like lower case. | [case-insensitive-keywords.sieve](valid/case-insensitive-keywords.sieve) |
| [comments-only](valid/comments-only.md) | No commands, only comments: the implicit keep files every message into INBOX. | [comments-only.sieve](valid/comments-only.sieve) |
| [complete-personal-filter](valid/complete-personal-filter.md) | A full personal filter using 13 extensions: loop and spam checks, a notification, sorting by time of day, an away message and an archive copy. | [complete-personal-filter.sieve](valid/complete-personal-filter.sieve) |
| [crlf-line-endings](valid/crlf-line-endings.md) | A script saved with CRLF line endings, including a multi-line `text:` string. | [crlf-line-endings.sieve](valid/crlf-line-endings.sieve) |
| [deep-nesting](valid/deep-nesting.md) | Ten nested `if` blocks, each narrowing the match. | [deep-nesting.sieve](valid/deep-nesting.sieve) |
| [discard-spam-flag](valid/discard-spam-flag.md) | Discards messages flagged as spam, then stops. | [discard-spam-flag.sieve](valid/discard-spam-flag.sieve) |
| [dovecot-pipe](valid/dovecot-pipe.md) | Pipes messages to local programs with `vnd.dovecot.pipe`, with and without `:copy`. | [dovecot-pipe.sieve](valid/dovecot-pipe.sieve) |
| [file-by-sender](valid/file-by-sender.md) | An `if`/`elsif`/`else` chain that files mail by sender address, domain or local part. | [file-by-sender.sieve](valid/file-by-sender.sieve) |
| [foreverypart-attachments](valid/foreverypart-attachments.md) | Walks the MIME parts with `foreverypart` and quarantines messages that carry executables. | [foreverypart-attachments.sieve](valid/foreverypart-attachments.sieve) |
| [forty-list-rules](valid/forty-list-rules.md) | Forty mailing-list rules in one `elsif` chain, the size of a generated filter. | [forty-list-rules.sieve](valid/forty-list-rules.sieve) |
| [include-shared-rules](valid/include-shared-rules.md) | Runs shared global and personal scripts with `include` before its own rule. | [include-shared-rules.sieve](valid/include-shared-rules.sieve) |
| [keep-only](valid/keep-only.md) | The smallest useful script: a single `keep`. | [keep-only.sieve](valid/keep-only.sieve) |
| [mailing-lists](valid/mailing-lists.md) | Files mailing lists into folders created on first use, with an `anyof` fallback. | [mailing-lists.sieve](valid/mailing-lists.sieve) |
| [nested-conditions](valid/nested-conditions.md) | Conditions inside conditions, with `allof`, `not`, `:matches` and a flag. | [nested-conditions.sieve](valid/nested-conditions.sieve) |
| [redirect-with-copy](valid/redirect-with-copy.md) | Forwards mail with `redirect`, once keeping a copy with `:copy` and once not. | [redirect-with-copy.sieve](valid/redirect-with-copy.sieve) |
| [size-limits](valid/size-limits.md) | Rejects oversized messages with a multi-line reason and sorts the rest by size. | [size-limits.sieve](valid/size-limits.sieve) |
| [special-characters-in-strings](valid/special-characters-in-strings.md) | Quotes, markup, a `%%` directive, Unicode, line breaks and over-long values, all escaped in the output. | [special-characters-in-strings.sieve](valid/special-characters-in-strings.sieve) |
| [stop-and-unreachable-code](valid/stop-and-unreachable-code.md) | Commands after `stop`, drawn without edges because they never run. | [stop-and-unreachable-code.sieve](valid/stop-and-unreachable-code.sieve) |
| [vacation-auto-reply](valid/vacation-auto-reply.md) | An away message with a dot-stuffed multi-line text, not sent to lists or bulk mail. | [vacation-auto-reply.sieve](valid/vacation-auto-reply.sieve) |
| [variables-and-flags](valid/variables-and-flags.md) | Captures part of the subject into a variable, files by it and sets IMAP flags. | [variables-and-flags.sieve](valid/variables-and-flags.sieve) |

## Invalid scripts

| Name | Description | Sieve |
| ---- | ----------- | ----- |
| [byte-order-mark](invalid/byte-order-mark.md) | Starts with a UTF-8 byte order mark, which the grammar does not allow. Error: `1:1: unexpected character '\ufeff'` | [byte-order-mark.sieve](invalid/byte-order-mark.sieve) |
| [else-after-plain-command](invalid/else-after-plain-command.md) | An `else` after `fileinto` instead of after an `if` or `elsif`. Error: `5:1: else must follow if or elsif` | [else-after-plain-command.sieve](invalid/else-after-plain-command.sieve) |
| [else-with-test](invalid/else-with-test.md) | An `else` that carries a test. Error: `3:3: else takes no test` | [else-with-test.sieve](invalid/else-with-test.sieve) |
| [elsif-without-if](invalid/elsif-without-if.md) | An `elsif` with no `if` before it. Error: `4:1: elsif must follow if or elsif` | [elsif-without-if.sieve](invalid/elsif-without-if.sieve) |
| [empty-string-list](invalid/empty-string-list.md) | `require []`: a string list needs at least one string. Error: `1:10: expected string, got "]"` | [empty-string-list.sieve](invalid/empty-string-list.sieve) |
| [empty-test-list](invalid/empty-test-list.md) | `anyof ()`: a test list needs at least one test. Error: `1:11: expected test name, got ")"` | [empty-test-list.sieve](invalid/empty-test-list.sieve) |
| [extra-closing-brace](invalid/extra-closing-brace.md) | One `}` more than there are blocks. Error: `4:1: unexpected "}"` | [extra-closing-brace.sieve](invalid/extra-closing-brace.sieve) |
| [if-with-bare-test-list](invalid/if-with-bare-test-list.md) | A test list without `anyof` or `allof` in front of it. Error: `2:1: if needs exactly one test` | [if-with-bare-test-list.sieve](invalid/if-with-bare-test-list.sieve) |
| [if-without-block](invalid/if-without-block.md) | An `if` ended with `;` instead of a block. Error: `2:1: if needs a block` | [if-without-block.sieve](invalid/if-without-block.sieve) |
| [missing-closing-brace](invalid/missing-closing-brace.md) | A block that is never closed. Error: `6:1: unexpected end of script inside block` | [missing-closing-brace.sieve](invalid/missing-closing-brace.sieve) |
| [missing-comma-in-string-list](invalid/missing-comma-in-string-list.md) | Two strings in a list with no comma between them. Error: `1:21: expected "," or "]", got string` | [missing-comma-in-string-list.sieve](invalid/missing-comma-in-string-list.sieve) |
| [missing-semicolon](invalid/missing-semicolon.md) | A command without `;` before the closing brace. Error: `6:1: expected ";" or "{", got "}"` | [missing-semicolon.sieve](invalid/missing-semicolon.sieve) |
| [nesting-too-deep](invalid/nesting-too-deep.md) | 101 nested blocks, one more than the parser allows. Error: `102:4: nesting deeper than 100 levels` | [nesting-too-deep.sieve](invalid/nesting-too-deep.sieve) |
| [nul-byte-in-code](invalid/nul-byte-in-code.md) | A NUL byte outside any string. Error: `2:5: unexpected character '\x00'` | [nul-byte-in-code.sieve](invalid/nul-byte-in-code.sieve) |
| [stray-closing-parenthesis](invalid/stray-closing-parenthesis.md) | One `)` too many after a test list. Error: `1:38: expected ";" or "{", got ")"` | [stray-closing-parenthesis.sieve](invalid/stray-closing-parenthesis.sieve) |
| [string-instead-of-command](invalid/string-instead-of-command.md) | A line that starts with a string instead of a command name. Error: `2:1: expected command name, got string` | [string-instead-of-command.sieve](invalid/string-instead-of-command.sieve) |
| [tag-without-name](invalid/tag-without-name.md) | A space between `:` and the tag name. Error: `4:10: expected identifier after ":"` | [tag-without-name.sieve](invalid/tag-without-name.sieve) |
| [test-list-with-semicolon](invalid/test-list-with-semicolon.md) | Tests in a list separated by `;` instead of `,`. Error: `2:24: expected "," or ")", got ";"` | [test-list-with-semicolon.sieve](invalid/test-list-with-semicolon.sieve) |
| [unexpected-character](invalid/unexpected-character.md) | A character that is not part of the grammar. Error: `3:3: unexpected character '@'` | [unexpected-character.sieve](invalid/unexpected-character.sieve) |
| [unterminated-bracket-comment](invalid/unterminated-bracket-comment.md) | A `/*` comment without its `*/`. Error: `2:1: unterminated bracket comment` | [unterminated-bracket-comment.sieve](invalid/unterminated-bracket-comment.sieve) |
| [unterminated-multiline-text](invalid/unterminated-multiline-text.md) | A `text:` string without the closing `.` line. Error: `4:10: unterminated multi-line string` | [unterminated-multiline-text.sieve](invalid/unterminated-multiline-text.sieve) |
| [unterminated-quoted-string](invalid/unterminated-quoted-string.md) | A quoted string without its closing quote. Error: `2:31: unterminated quoted string` | [unterminated-quoted-string.sieve](invalid/unterminated-quoted-string.sieve) |

## Regenerating

From the repository root, after building:

```sh
for f in examples/*/*.sieve; do ./sieve-to-mermaid -o "${f%.sieve}.md" "$f"; done
```
