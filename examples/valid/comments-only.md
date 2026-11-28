# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/comments-only.sieve"])
  d0[("INBOX")]
  s0 -->|"implicit keep"| d0
```

## examples/valid/comments\-only\.sieve

- Destinations: implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/comments-only.sieve"])
  n1(["end: implicit keep → INBOX"])
  n0 --> n1
```
