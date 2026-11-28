# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/redirect-with-copy.sieve"])
  d0>"accounting@example.com"]
  s0 -->|"redirect"| d0
  d1>"me@example.com"]
  s0 -->|"redirect"| d1
  d2[("INBOX")]
  s0 -->|"implicit keep"| d2
```

## examples/valid/redirect\-with\-copy\.sieve

- Requires: copy, envelope
- Destinations: redirect accounting@example\.com, redirect me@example\.com, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/redirect-with-copy.sieve"])
  n1{"envelope :all :is #quot;to#quot; #quot;invoices@example.com#quot;"}
  n0 --> n1
  n2["redirect :copy #quot;accounting@example.com#quot;"]
  n1 -->|"yes"| n2
  n3{"address :is #quot;to#quot; #quot;old-me@example.org#quot;"}
  n2 --> n3
  n1 -->|"no"| n3
  n4["redirect #quot;me@example.com#quot;"]
  n3 -->|"yes"| n4
  n5["stop"]
  n4 --> n5
  n6(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n5 --> n6
  n3 -->|"no"| n6
```
