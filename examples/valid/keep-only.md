# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/keep-only.sieve"])
  d0[("INBOX")]
  s0 -->|"keep"| d0
```

## examples/valid/keep\-only\.sieve

- Destinations: keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/keep-only.sieve"])
  n1["keep"]
  n0 --> n1
  n2(["end"])
  n1 --> n2
```
