package main

import (
	"fmt"
	"strconv"
	"strings"
)

// scriptResult is one input after rendering: its flow, or why it has none.
type scriptResult struct {
	path string
	flow flow
	err  error
}

// buildOverview draws every successfully parsed script with the destinations
// it can send mail to. Destinations shared between scripts are drawn once.
// A script lists each destination once, so each edge is drawn once.
// It returns "" when no script parsed.
func buildOverview(results []scriptResult) (text string, edges int) {
	type nodeKey struct{ kind, target string }
	var b strings.Builder
	ids := map[nodeKey]string{}
	scripts := 0
	b.WriteString("flowchart LR\n")
	for i, r := range results {
		if r.err != nil {
			continue
		}
		scripts++
		sid := "s" + strconv.Itoa(i)
		fmt.Fprintf(&b, "  %s([\"%s\"])\n", sid, escapeLabel(r.path))
		for _, d := range r.flow.destinations {
			key := nodeKey{d.kind, d.target}
			did, ok := ids[key]
			if !ok {
				did = "d" + strconv.Itoa(len(ids))
				ids[key] = did
				fmt.Fprintf(&b, "  %s%s\n", did, destinationShape(d))
			}
			edges++
			fmt.Fprintf(&b, "  %s -->|\"%s\"| %s\n", sid, escapeLabel(d.action), did)
		}
	}
	if scripts == 0 {
		return "", 0
	}

	return b.String(), edges
}

// destinationShape returns the Mermaid node shape and label for d.
func destinationShape(d destination) string {
	t := escapeLabel(truncateRunes(d.target, maxLabelString))
	switch d.kind {
	case kindMailbox:
		return `[("` + t + `")]`
	case kindAddress:
		return `>"` + t + `"]`
	case kindProgram:
		return `[["pipe ` + t + `"]]`
	case kindScript:
		return `[["include #quot;` + t + `#quot;"]]`
	case kindVacation:
		return `>"vacation reply"]`
	default: // kindDiscard, kindReject
		return `(["` + escapeLabel(d.kind) + `"])`
	}
}
