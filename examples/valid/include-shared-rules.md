# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/include-shared-rules.sieve"])
  d0[["include #quot;spam-rules#quot;"]]
  s0 -->|"include"| d0
  d1[["include #quot;lists#quot;"]]
  s0 -->|"include"| d1
  d2[("INBOX")]
  s0 -->|"keep"| d2
  s0 -->|"implicit keep"| d2
```

## examples/valid/include\-shared\-rules\.sieve

- Requires: include
- Destinations: include spam\-rules, include lists, keep INBOX, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/include-shared-rules.sieve"])
  n1["include :global #quot;spam-rules#quot;"]
  n0 --> n1
  n2["include :personal #quot;lists#quot;"]
  n1 --> n2
  n3{"header :is #quot;X-Priority#quot; #quot;1#quot;"}
  n2 --> n3
  n4["keep"]
  n3 -->|"yes"| n4
  n5["stop"]
  n4 --> n5
  n6(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n5 --> n6
  n3 -->|"no"| n6
```
