package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ivuorinen/sieve-to-mermaid/internal/sieve"
)

// End-node labels, chosen by the implicit-keep state of the paths reaching
// the end of the script (RFC 5228 §2.10.2).
const (
	endCancelled = "end"
	endKept      = "end: implicit keep → INBOX"
	endMixed     = "end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"
)

// cancelsKeep lists the actions that cancel the implicit keep unless they
// carry :copy (RFC 3894). pipe is vnd.dovecot.pipe, which Pigeonhole treats
// like redirect.
var cancelsKeep = map[string]bool{
	"keep": true, "fileinto": true, "redirect": true, "pipe": true,
	"discard": true, "reject": true, "ereject": true,
}

// Destination kinds. The overview draws each kind with its own node shape.
const (
	kindMailbox  = "mailbox"
	kindAddress  = "address"
	kindProgram  = "program"
	kindScript   = "script"
	kindDiscard  = "discard"
	kindVacation = "vacation"
	kindReject   = "reject"
)

// targetKinds maps the actions whose last string argument names their
// destination to the kind of that destination.
var targetKinds = map[string]string{
	"fileinto": kindMailbox, "redirect": kindAddress, "pipe": kindProgram, "include": kindScript,
}

// destination is where a script can send a message, for the overview.
type destination struct {
	action string // edge label: "fileinto", "implicit keep", ...
	kind   string // node kind: "mailbox", "address", "program", ...
	target string // mailbox, address, program or script name; "" when none
}

// String is the plain-text form used in the Markdown summary.
func (d destination) String() string {
	if d.target == "" {
		return d.action
	}

	return d.action + " " + d.target
}

// flow is one script's control-flow diagram and what it reveals.
type flow struct {
	text         string // Mermaid source, without fences
	requires     []string
	destinations []destination // first-seen order, no duplicates
	edges        int
}

// exit is a dangling path waiting for the next node: the node it leaves,
// the label its edge will carry, and whether an action on the path has
// canceled the implicit keep. Every exit leaves a node drawn by the call that
// returns it and is passed along one path only, so exit lists never repeat one.
type exit struct {
	from     string
	label    string
	canceled bool
}

// flowBuilder holds one diagram while buildFlow walks a script.
type flowBuilder struct {
	b        strings.Builder      // Mermaid source so far
	nodes    int                  // nodes declared; the next node is "n" + nodes
	edges    int                  // edges drawn
	drawn    map[[3]string]bool   // edges already drawn: from, to, label
	stopped  []exit               // paths ended by stop
	requires []string             // extensions named by require, first-seen order
	dests    []destination        // destinations, first-seen order
	seen     map[destination]bool // destinations already in dests
}

// buildFlow draws the control flow of one parsed script.
func buildFlow(name string, s *sieve.Script) flow {
	fb := &flowBuilder{drawn: map[[3]string]bool{}, seen: map[destination]bool{}}
	fb.b.WriteString("flowchart TD\n")
	start := fb.node(`(["`, escapeLabel(name), `"])`)
	fb.finish(fb.walk(s.Commands, []exit{{from: start}}))

	return flow{text: fb.b.String(), requires: fb.requires, destinations: fb.dests, edges: fb.edges}
}

// walk draws cmds in order, starting from the pending exits in, and returns
// the exits left at the end.
func (fb *flowBuilder) walk(cmds []*sieve.Node, in []exit) []exit {
	for i := 0; i < len(cmds); i++ {
		c := cmds[i]
		switch strings.ToLower(c.Name) {
		case "require":
			fb.addRequires(c)
		case "if":
			// The parser guarantees elsif/else only ever follow an if or elsif.
			j := i + 1
			for j < len(cmds) && strings.EqualFold(cmds[j].Name, "elsif") {
				j++
			}
			if j < len(cmds) && strings.EqualFold(cmds[j].Name, "else") {
				j++
			}
			in = fb.ifChain(cmds[i:j], in)
			i = j - 1
		case "stop":
			id := fb.node(`["`, escapeLabel(c.Name), `"]`)
			kept, canceled := fb.link(in, id)
			fb.stopped = append(fb.stopped, exits(id, "", kept, canceled)...)
			in = nil
		default:
			in = fb.command(c, in)
		}
	}

	return in
}

// ifChain draws an if with its elsif and else branches as a chain of
// decisions, each "no" edge leading to the next one.
func (fb *flowBuilder) ifChain(chain []*sieve.Node, in []exit) []exit {
	var out []exit
	for _, c := range chain {
		if strings.EqualFold(c.Name, "else") {
			return append(out, fb.walk(c.Block, in)...)
		}
		id := fb.node(`{"`, formatNode(c.Tests[0]), `"}`)
		kept, canceled := fb.link(in, id)
		out = append(out, fb.walk(c.Block, exits(id, "yes", kept, canceled))...)
		in = exits(id, "no", kept, canceled)
	}

	return append(out, in...)
}

// command draws any other command. One with a block (foreverypart) is drawn
// as a loop that may run zero times. After a stop, nothing reaches the
// command: it is drawn without edges, and its body too.
func (fb *flowBuilder) command(c *sieve.Node, in []exit) []exit {
	id := fb.node(`["`, formatNode(c), `"]`)
	kept, canceled := fb.link(in, id)
	if c.HasBlock {
		body := fb.walk(c.Block, exits(id, "each", kept, canceled))

		return append(body, exits(id, "done", kept, canceled)...)
	}
	if !kept && !canceled {
		return nil
	}
	fb.addDestination(c)
	if cancels(c) {
		return exits(id, "", false, true)
	}

	return exits(id, "", kept, canceled)
}

// finish draws the single end node that every remaining path, and every
// path ended by stop, leads to.
func (fb *flowBuilder) finish(in []exit) {
	all := slices.Concat(fb.stopped, in)
	kept, canceled := states(all)
	label := endCancelled
	switch {
	case kept && canceled:
		label = endMixed
	case kept:
		label = endKept
	}
	if kept {
		fb.addDest(destination{action: "implicit keep", kind: kindMailbox, target: "INBOX"})
	}
	id := fb.node(`(["`, label, `"])`)
	fb.link(all, id)
}

// node declares a node and returns its generated ID. label must already be
// escaped.
func (fb *flowBuilder) node(open, label, closing string) string {
	id := "n" + strconv.Itoa(fb.nodes)
	fb.nodes++
	fmt.Fprintf(&fb.b, "  %s%s%s%s\n", id, open, label, closing)

	return id
}

// link draws an edge from every pending exit to id, once per distinct
// (from, to, label), and reports which keep states arrive.
func (fb *flowBuilder) link(in []exit, id string) (kept, canceled bool) {
	for _, e := range in {
		key := [3]string{e.from, id, e.label}
		if fb.drawn[key] {
			continue
		}
		fb.drawn[key] = true
		fb.edges++
		if e.label == "" {
			fmt.Fprintf(&fb.b, "  %s --> %s\n", e.from, id)
		} else {
			fmt.Fprintf(&fb.b, "  %s -->|\"%s\"| %s\n", e.from, e.label, id)
		}
	}

	return states(in)
}

// addRequires records the extensions a require command names, each once.
func (fb *flowBuilder) addRequires(c *sieve.Node) {
	for _, a := range c.Args { // tags and numbers have no Strings
		for _, s := range a.Strings {
			if !slices.Contains(fb.requires, s) {
				fb.requires = append(fb.requires, s)
			}
		}
	}
}

// addDestination records where the action c sends a message, if anywhere.
// fileinto, redirect, pipe or include without a string argument names no
// destination and records nothing.
func (fb *flowBuilder) addDestination(c *sieve.Node) {
	name := strings.ToLower(c.Name)
	if kind, ok := targetKinds[name]; ok {
		if target, ok := lastString(c); ok {
			fb.addDest(destination{action: name, kind: kind, target: target})
		}

		return
	}
	switch name {
	case "keep":
		fb.addDest(destination{action: name, kind: kindMailbox, target: "INBOX"})
	case kindDiscard, kindVacation: // the action names its own kind
		fb.addDest(destination{action: name, kind: name})
	case kindReject, "ereject":
		fb.addDest(destination{action: name, kind: kindReject})
	}
}

// addDest records d unless it is already recorded.
func (fb *flowBuilder) addDest(d destination) {
	if !fb.seen[d] {
		fb.seen[d] = true
		fb.dests = append(fb.dests, d)
	}
}

// cancels reports whether c cancels the implicit keep: an action in
// cancelsKeep without a :copy tag.
func cancels(c *sieve.Node) bool {
	if !cancelsKeep[strings.ToLower(c.Name)] {
		return false
	}
	for _, a := range c.Args {
		if a.Kind == sieve.ArgTag && strings.EqualFold(a.Text, ":copy") {
			return false
		}
	}

	return true
}

// lastString returns the last plain string argument: the mailbox of
// fileinto, the address of redirect, the program of pipe, the script of
// include.
func lastString(c *sieve.Node) (string, bool) {
	for _, a := range slices.Backward(c.Args) {
		if a.Kind == sieve.ArgString {
			return a.Strings[0], true
		}
	}

	return "", false
}

// exits returns the exits leaving node id with the given label, one per
// keep state present.
func exits(id, label string, kept, canceled bool) []exit {
	var out []exit
	if kept {
		out = append(out, exit{from: id, label: label})
	}
	if canceled {
		out = append(out, exit{from: id, label: label, canceled: true})
	}

	return out
}

// states reports which implicit-keep states the exits in carry.
func states(in []exit) (kept, canceled bool) {
	for _, e := range in {
		if e.canceled {
			canceled = true
		} else {
			kept = true
		}
	}

	return kept, canceled
}
