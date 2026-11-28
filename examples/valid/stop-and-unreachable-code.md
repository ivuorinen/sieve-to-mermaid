# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/stop-and-unreachable-code.sieve"])
  d0(["discard"])
  s0 -->|"discard"| d0
  d1[("Processed")]
  s0 -->|"fileinto"| d1
```

## examples/valid/stop\-and\-unreachable\-code\.sieve

- Requires: fileinto
- Destinations: discard, fileinto Processed

```mermaid
flowchart TD
  n0(["examples/valid/stop-and-unreachable-code.sieve"])
  n1{"header :is #quot;X-Loop#quot; #quot;me@example.com#quot;"}
  n0 --> n1
  n2["discard"]
  n1 -->|"yes"| n2
  n3["stop"]
  n2 --> n3
  n4["fileinto #quot;Processed#quot;"]
  n1 -->|"no"| n4
  n5["stop"]
  n4 --> n5
  n6["fileinto #quot;Never#quot;"]
  n7{"true"}
  n8["discard"]
  n9(["end"])
  n3 --> n9
  n5 --> n9
```
