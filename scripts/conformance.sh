#!/usr/bin/env bash
# Checks the parser against Dovecot Pigeonhole's test corpus.
#
# Every script Pigeonhole compiles must parse; the few corpus files that break
# the RFC 5228 grammar itself must be rejected at the expected position. Most
# of Pigeonhole's errors/ fixtures fail Dovecot's semantic checks or its
# limits, not the grammar, so they are not expectations here.
#
# Usage: scripts/conformance.sh [PIGEONHOLE_DIR]
# Without PIGEONHOLE_DIR, tag 2.4.5 is shallow-cloned into a temporary directory.
set -euo pipefail

PIGEONHOLE_TAG=2.4.5

for tool in git go; do
	command -v "$tool" >/dev/null || {
		echo "conformance: $tool not found" >&2
		exit 2
	}
done

repo=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

if [[ $# -gt 0 ]]; then
	ph=$(cd "$1" && pwd)
else
	ph="$work/pigeonhole"
	git -c advice.detachedHead=false clone --quiet --depth 1 --branch "$PIGEONHOLE_TAG" \
		https://github.com/dovecot/pigeonhole "$ph"
fi

(cd "$repo" && go build -o "$work/sieve-to-mermaid" .)
bin="$work/sieve-to-mermaid"

# Syntax errors, each with the position of the first one ("path line:col").
reject=(
	"tests/compile/errors/parser.sieve 15:7"
	"tests/compile/recover/commands-endblock.sieve 5:2"
	"tests/compile/recover/tests-endcomma.sieve 4:27"
)

# Dovecot rejects these, but the grammar allows them: lexer.sieve breaks only
# Pigeonhole's number and identifier limits, commands-semicolon.sieve has a
# command followed by a test, which only Dovecot's validator forbids.
accept_extra=(
	tests/compile/errors/lexer.sieve
	tests/compile/recover/commands-semicolon.sieve
)

accepted=0
rejected=0
failed=0

check_accept() {
	local f=$1 err
	if err=$("$bin" "$ph/$f" 2>&1 >/dev/null); then
		accepted=$((accepted + 1))
	else
		echo "FAIL accept $f: $err"
		failed=$((failed + 1))
	fi
}

while IFS= read -r -d '' path; do
	check_accept "${path#"$ph"/}"
done < <(find "$ph/tests" -type f \( -name '*.sieve' -o -name '*.svtest' \) \
	-not -path '*/errors/*' -not -path '*/recover/*' -not -path '*/failures/*' -print0)

for f in "${accept_extra[@]}"; do
	check_accept "$f"
done

for entry in "${reject[@]}"; do
	f=${entry% *}
	pos=${entry##* }
	if err=$("$bin" "$ph/$f" 2>&1 >/dev/null); then
		echo "FAIL reject $f: parsed"
		failed=$((failed + 1))
	elif [[ $err == *": $pos: "* ]]; then
		rejected=$((rejected + 1))
	else
		echo "FAIL reject $f: want position $pos, got: $err"
		failed=$((failed + 1))
	fi
done

echo "accepted $accepted, rejected $rejected (want 228 and ${#reject[@]}), failures $failed"
[[ $failed -eq 0 && $accepted -eq 228 && $rejected -eq ${#reject[@]} ]]
