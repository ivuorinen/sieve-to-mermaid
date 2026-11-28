# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/dovecot-pipe.sieve"])
  d0[["pipe import-ics"]]
  s0 -->|"pipe"| d0
  d1[["pipe ticket-intake"]]
  s0 -->|"pipe"| d1
  d2[("INBOX")]
  s0 -->|"implicit keep"| d2
```

## examples/valid/dovecot\-pipe\.sieve

- Requires: vnd\.dovecot\.pipe, copy
- Destinations: pipe import\-ics, pipe ticket\-intake, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/dovecot-pipe.sieve"])
  n1{"header :contains #quot;Content-Type#quot; #quot;text/calendar#quot;"}
  n0 --> n1
  n2["pipe :copy #quot;import-ics#quot; [#quot;--calendar#quot;, #quot;personal#quot;]"]
  n1 -->|"yes"| n2
  n3{"address :is #quot;to#quot; #quot;support@example.com#quot;"}
  n2 --> n3
  n1 -->|"no"| n3
  n4["pipe #quot;ticket-intake#quot;"]
  n3 -->|"yes"| n4
  n5(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n4 --> n5
  n3 -->|"no"| n5
```
