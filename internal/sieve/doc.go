// Package sieve parses Sieve mail filtering scripts (RFC 5228) into a syntax
// tree.
//
// The parser checks syntax only and knows no extensions: any identifier is
// accepted as a command or test name, and arguments are kept as written. It
// accepts every script Dovecot Pigeonhole parses. Beyond the RFC 5228 §8
// grammar it rejects only misplaced elsif/else (RFC 5228 §3.1) and nesting
// deeper than [MaxDepth].
//
// [Parse] returns a [Script], whose commands are [Node] values: a name, its
// [Arg] values in source order, an optional test or test-list, and an
// optional block. Positions are 1-based lines and byte columns. Every error
// Parse returns is a pointer to an [Error] carrying one.
//
// # Internals
//
// A lexer splits the source into tokens (RFC 5228 §8.1). A recursive-descent
// parser reads one token ahead and follows the RFC 5228 §8.2 grammar, with one
// function per rule. Blocks and tests share one depth counter, which bounds
// the recursion.
package sieve
