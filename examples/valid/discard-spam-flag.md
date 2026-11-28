# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/discard-spam-flag.sieve"])
  d0(["discard"])
  s0 -->|"discard"| d0
  d1[("INBOX")]
  s0 -->|"implicit keep"| d1
```

## examples/valid/discard\-spam\-flag\.sieve

- Destinations: discard, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/discard-spam-flag.sieve"])
  n1{"header :contains #quot;X-Spam-Flag#quot; #quot;YES#quot;"}
  n0 --> n1
  n2["discard"]
  n1 -->|"yes"| n2
  n3["stop"]
  n2 --> n3
  n4(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n3 --> n4
  n1 -->|"no"| n4
```
